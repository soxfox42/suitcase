package main

import (
	"fmt"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
	"github.com/hajimehoshi/ebiten/v2/inpututil"
)

const scrollStep = 1.0

type app struct {
	uxn        *uxn
	console    *console
	screen     *screen
	controller *controller
	mouse      *mouse

	width, height int
	scale         int
	framebuffer   []byte
	image         *ebiten.Image

	scrollAccX, scrollAccY float64
}

func (a *app) handleHotkeys() {
	if inpututil.IsKeyJustPressed(ebiten.KeyF1) {
		monitorWidth, monitorHeight := ebiten.Monitor().Size()
		a.scale++
		if a.width*a.scale > monitorWidth || a.height*a.scale > monitorHeight {
			a.scale = 1
		}
		ebiten.SetWindowSize(a.width*a.scale, a.height*a.scale)
	}
}

func (a *app) handleMouse() {
	cursorX, cursorY := ebiten.CursorPosition()
	var buttons byte
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonLeft) {
		buttons |= 0x1
	}
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonMiddle) {
		buttons |= 0x2
	}
	if ebiten.IsMouseButtonPressed(ebiten.MouseButtonRight) {
		buttons |= 0x4
	}
	a.mouse.update(uint16(cursorX), uint16(cursorY), buttons)

	wheelX, wheelY := ebiten.Wheel()
	a.scrollAccX += wheelX
	a.scrollAccY += wheelY
	for a.scrollAccX > scrollStep {
		a.scrollAccX -= scrollStep
		a.mouse.scroll(0xffff, 0)
	}
	for a.scrollAccX < -scrollStep {
		a.scrollAccX += scrollStep
		a.mouse.scroll(1, 0)
	}
	for a.scrollAccY > scrollStep {
		a.scrollAccY -= scrollStep
		a.mouse.scroll(0, 0xffff)
	}
	for a.scrollAccY < -scrollStep {
		a.scrollAccY += scrollStep
		a.mouse.scroll(0, 1)
	}
}

func (a *app) handleKeyboard() {
	var buttonMap = []ebiten.Key{
		ebiten.KeyControl,
		ebiten.KeyAlt,
		ebiten.KeyShift,
		ebiten.KeyHome,
		ebiten.KeyUp,
		ebiten.KeyDown,
		ebiten.KeyLeft,
		ebiten.KeyRight,
	}
	var buttons byte
	for i, key := range buttonMap {
		if ebiten.IsKeyPressed(key) {
			buttons |= (1 << i)
		}
	}
	a.controller.updateButtons(buttons)

	inputText := ebiten.AppendInputChars(nil)
	// this conversion means UTF-8 chars will go through as multiple bytes
	// this might not be the best :/ we'll see
	for _, c := range []byte(string(inputText)) {
		a.controller.sendKey(c)
	}

	keysPressed := inpututil.AppendJustPressedKeys(nil)
	modified := buttons&0x03 != 0
	shifted := buttons&0x04 != 0
	for _, key := range keysPressed {
		switch key {
		case ebiten.KeyBackspace:
			a.controller.sendKey(8)
		case ebiten.KeyTab:
			a.controller.sendKey(9)
		case ebiten.KeyEnter:
			a.controller.sendKey(13)
		case ebiten.KeyEscape:
			a.controller.sendKey(27)
		case ebiten.KeyDelete:
			a.controller.sendKey(127)
		default:
			if !modified {
				continue
			}
			name := ebiten.KeyName(key)
			if name == "" {
				continue
			}
			for _, c := range []byte(name) {
				if shifted && 'a' <= c && c <= 'z' {
					a.controller.sendKey(c - 'a' + 'A')
				} else {
					a.controller.sendKey(c)
				}
			}
		}
	}
}

func (a *app) Update() error {
	if a.screen.active && !ebiten.IsWindowVisible() {
		ebiten.SetWindowVisible(true)
	}

	a.console.sendStdin()
	a.handleHotkeys()
	a.handleMouse()
	a.handleKeyboard()

	if a.uxn.dev[portState] != 0 {
		return ebiten.Termination
	}
	a.screen.runFrame()
	if a.width != a.screen.width || a.height != a.screen.height {
		a.width = a.screen.width
		a.height = a.screen.height
		a.framebuffer = make([]byte, a.width*a.height*4)
		a.image = ebiten.NewImage(a.width, a.height)
		ebiten.SetWindowSize(a.width*a.scale, a.height*a.scale)
	}
	a.screen.compositeFrame(a.framebuffer)
	a.image.WritePixels(a.framebuffer)
	return nil
}

func (a *app) Draw(screen *ebiten.Image) {
	screen.DrawImage(a.image, &ebiten.DrawImageOptions{})
}

func (a *app) Layout(width, height int) (int, int) {
	width /= a.scale
	height /= a.scale
	if width != a.width || height != a.height {
		a.screen.setSize(width, height)
	}
	return width, height
}

func (a *app) run() {
	a.scale = 1
	// Set the size here to prevent a layout jump, but the final resize happens in Update
	ebiten.SetWindowSize(a.screen.width, a.screen.height)
	ebiten.SetWindowVisible(false)
	ebiten.SetCursorMode(ebiten.CursorModeHidden)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowTitle("Uxn")

	options := ebiten.RunGameOptions{
		X11ClassName: "Uxn",
	}

	if err := ebiten.RunGameWithOptions(a, &options); err != nil {
		fmt.Fprintf(os.Stderr, "Error running ebiten app: %v\n", err)
	}
}
