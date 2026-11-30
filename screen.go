package main

const (
	scrVector = 0x0
)

type screen struct {
	uxn *uxn
	dev []byte

	width  int
	height int
	// Lower 4 bits are bg, upper 4 bits are fg
	layers []byte

	vector uint16
}

func (s *screen) register(uxn *uxn, base byte) {
	s.uxn = uxn
	s.dev = uxn.dev[base : base+0x10]

	uxn.deoHandlers[base+scrVector+1] = s.setVector
}

func (s *screen) setVector() {
	s.vector = uint16(s.dev[conVector])<<8 | uint16(s.dev[conVector+1])
}

func (s *screen) setSize(width, height int) {
	if width != s.width || height != s.height {
		s.layers = make([]byte, width*height)
		s.width = width
		s.height = height
	}
}
