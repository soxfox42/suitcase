package main

import (
	"unsafe"
)

const (
	scrVector = 0x0
	scrWidth  = 0x2
	scrHeight = 0x4
	scrAuto   = 0x6
	scrX      = 0x8
	scrY      = 0xa
	scrAddr   = 0xc
	scrPixel  = 0xe
	scrSprite = 0xf
)

const (
	modePixelColor  = 0x03
	modeSpriteColor = 0x0f
	modeFlipX       = 0x10
	modeFlipY       = 0x20
	modeLayer       = 0x40
	modeFill        = 0x80
	mode2Bpp        = 0x80

	autoX      = 0x01
	autoY      = 0x02
	autoAddr   = 0x04
	autoLength = 0xf0
)

type screen struct {
	uxn *uxn
	dev []byte

	vector uint16
	x, y   int
	addr   uint16

	width, height int
	// 0000FGBG
	layers []byte
	active bool

	colorTable [16][2][4]byte
}

func (s *screen) register(uxn *uxn, base byte) {
	s.uxn = uxn
	s.dev = uxn.dev[base : base+0x10]

	s.setSize(512, 320)

	uxn.deoHandlers[base+scrVector+1] = s.setVector
	uxn.deoHandlers[base+scrWidth+1] = s.setWidth
	uxn.deoHandlers[base+scrHeight+1] = s.setHeight
	uxn.deoHandlers[base+scrX+1] = s.setX
	uxn.deoHandlers[base+scrY+1] = s.setY
	uxn.deoHandlers[base+scrAddr+1] = s.setAddr
	uxn.deoHandlers[base+scrPixel] = s.pixel
	uxn.deoHandlers[base+scrSprite] = s.sprite

	uxn.deiHandlers[base+scrX] = s.saveX
	uxn.deiHandlers[base+scrY] = s.saveY
	uxn.deiHandlers[base+scrAddr] = s.saveAddr

	for scheme := range 16 {
		base := &s.colorTable[scheme][0]
		upper := &s.colorTable[scheme][1]
		base[0] = byte(scheme >> 2)
		for i := range 3 {
			base[i+1] = byte(i + scheme&3)
			if base[i+1] > 3 {
				// Not 4, because Varvara color tables wrap back to 1
				base[i+1] -= 3
			}
		}
		for i, c := range base {
			upper[i] = c << 2
		}
	}
}

func (s *screen) setVector() {
	s.vector = uint16(s.dev[conVector])<<8 | uint16(s.dev[conVector+1])
}

func (s *screen) updateLayers(width, height int) {
	oldLayers := s.layers
	s.layers = make([]byte, width*height)
	copyWidth := min(width, s.width)
	copyHeight := min(height, s.height)
	for y := range copyHeight {
		copy(s.layers[y*width:y*width+copyWidth], oldLayers[y*s.width:y*s.width+copyWidth])
	}
}

func (s *screen) setSize(width, height int) {
	if width != s.width || height != s.height {
		s.updateLayers(width, height)
		s.width = width
		s.height = height
		s.dev[scrWidth] = byte(width >> 8)
		s.dev[scrWidth+1] = byte(width)
		s.dev[scrHeight] = byte(height >> 8)
		s.dev[scrHeight+1] = byte(height)
	}
}

func (s *screen) setWidth() {
	s.setSize(int(s.dev[scrWidth])<<8|int(s.dev[scrWidth+1]), s.height)
}

func (s *screen) setHeight() {
	s.setSize(s.width, int(s.dev[scrHeight])<<8|int(s.dev[scrHeight+1]))
}

func (s *screen) setX() {
	s.x = int(s.dev[scrX])<<8 | int(s.dev[scrX+1])
}

func (s *screen) setY() {
	s.y = int(s.dev[scrY])<<8 | int(s.dev[scrY+1])
}

func (s *screen) setAddr() {
	s.addr = uint16(s.dev[scrAddr])<<8 | uint16(s.dev[scrAddr+1])
}

func (s *screen) saveX() byte {
	s.dev[scrX+1] = byte(s.x)
	return byte(s.x >> 8)
}

func (s *screen) saveY() byte {
	s.dev[scrY+1] = byte(s.y)
	return byte(s.y >> 8)
}

func (s *screen) saveAddr() byte {
	s.dev[scrAddr+1] = byte(s.addr)
	return byte(s.addr >> 8)
}

func (s *screen) pixel() {
	s.active = true
	if s.x >= s.width || s.y >= s.height {
		return
	}
	mode := s.dev[scrPixel]
	var mask byte = 0x3
	var color byte = mode & modePixelColor
	if mode&modeLayer != 0 {
		mask <<= 2
		color <<= 2
	}
	if mode&modeFill == 0 {
		index := s.y*s.width + s.x
		s.layers[index] &^= mask
		s.layers[index] |= color

		auto := s.dev[scrAuto]
		if auto&autoX != 0 {
			if mode&modeFlipX == 0 {
				s.x++
			} else {
				s.x--
			}
		}
		if auto&autoY != 0 {
			if mode&modeFlipY == 0 {
				s.y++
			} else {
				s.y--
			}
		}
	} else {
		var x1, y1, x2, y2 int
		if mode&modeFlipX == 0 {
			x1, x2 = s.x, s.width
		} else {
			x1, x2 = 0, s.x
		}
		if mode&modeFlipY == 0 {
			y1, y2 = s.y, s.height
		} else {
			y1, y2 = 0, s.y
		}
		layers := s.layers
		for y := y1; y < y2; y++ {
			line := layers[y*s.width+x1 : y*s.width+x2]
			for i := range line {
				line[i] &^= mask
				line[i] |= color
			}
		}
	}
}

func (s *screen) sprite() {
	s.active = true
	mode := s.dev[scrSprite]
	auto := s.dev[scrAuto]
	var stepX, stepY int
	if auto&autoY != 0 {
		if mode&modeFlipX == 0 {
			stepX = 8
		} else {
			stepX = -8
		}
	}
	if auto&autoX != 0 {
		if mode&modeFlipY == 0 {
			stepY = 8
		} else {
			stepY = -8
		}
	}

	colorNibble := mode & modeSpriteColor
	var (
		colorMap *[4]byte
		mask     byte
	)
	if mode&modeLayer == 0 {
		mask = 0x3
		colorMap = &s.colorTable[colorNibble][0]
	} else {
		mask = 0xc
		colorMap = &s.colorTable[colorNibble][1]
	}
	transparent := colorNibble%5 == 0

	count := (auto >> 4) + 1
	tileX, tileY := s.x, s.y

	for _ = range count {
		for j := 0; j < 8; j++ {
			var row byte
			var row2 byte
			if mode&modeFlipY == 0 {
				row = s.uxn.ram[s.addr+uint16(j)]
				row2 = s.uxn.ram[s.addr+8+uint16(j)]
			} else {
				row = s.uxn.ram[s.addr+7-uint16(j)]
				row2 = s.uxn.ram[s.addr+15-uint16(j)]
			}
			for i := 0; i < 8; i++ {
				x := (tileX + i) & 0xffff
				y := (tileY + j) & 0xffff
				if x < 0 || x >= s.width || y < 0 || y >= s.height {
					continue
				}
				index := y*s.width + x
				var color byte
				if mode&modeFlipX == 0 {
					color = (row >> (7 - i)) & 1
					if mode&mode2Bpp != 0 {
						color |= ((row2 >> (7 - i)) & 1) << 1
					}
				} else {
					color = (row >> i) & 1
					if mode&mode2Bpp != 0 {
						color |= ((row2 >> i) & 1) << 1
					}
				}
				if transparent && color == 0 {
					continue
				}
				s.layers[index] &^= mask
				s.layers[index] |= colorMap[color]
			}
		}
		tileX += stepX
		tileY += stepY
		if auto&autoAddr != 0 {
			s.addr += 8
			if mode&mode2Bpp != 0 {
				s.addr += 8
			}
		}
	}

	if auto&autoX != 0 {
		if mode&modeFlipX == 0 {
			s.x += 8
		} else {
			s.x -= 8
		}
	}
	if auto&autoY != 0 {
		if mode&modeFlipY == 0 {
			s.y += 8
		} else {
			s.y -= 8
		}
	}
}

func (s *screen) runFrame() {
	if s.vector == 0 {
		return
	}
	s.uxn.eval(s.vector)
}

// Writes into an RGBA32 framebuffer
func (s *screen) compositeFrame(framebuffer []byte) {
	var palette [4]uint32
	for ch := 0; ch < 3; ch++ {
		hi, lo := s.uxn.dev[sysRed+ch*2], s.uxn.dev[sysRed+ch*2+1]
		palette[0] |= uint32((hi&0xf0)|(hi>>4)) << (ch * 8)
		palette[1] |= uint32((hi&0x0f)|(hi<<4)) << (ch * 8)
		palette[2] |= uint32((lo&0xf0)|(lo>>4)) << (ch * 8)
		palette[3] |= uint32((lo&0x0f)|(lo<<4)) << (ch * 8)
	}
	for i := range palette {
		palette[i] |= 0xff000000
	}

	var lut [16]uint32
	for i := range lut {
		if i&0xc != 0 {
			lut[i] = palette[i>>2]
		} else {
			lut[i] = palette[i]
		}
	}

	layers := s.layers
	length := len(layers)
	pixels := unsafe.Slice((*uint32)(unsafe.Pointer(&framebuffer[0])), length)
	for i := 0; i < length; i++ {
		pixels[i] = lut[layers[i]&0x0f]
	}
}
