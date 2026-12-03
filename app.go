package main

import (
	"fmt"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
)

type app struct {
	uxn    *uxn
	screen *screen

	width, height int
	framebuffer   []byte
	image         *ebiten.Image
}

func (a *app) Update() error {
	a.uxn.mu.Lock()
	defer a.uxn.mu.Unlock()
	if a.uxn.dev[portState] != 0 {
		return ebiten.Termination
	}
	a.screen.runFrame()
	if a.width == 0 || a.height == 0 {
		return nil
	}
	if a.width != a.screen.width || a.height != a.screen.height {
		a.width = a.screen.width
		a.height = a.screen.height
		a.framebuffer = make([]byte, a.width*a.height*4)
		a.image = ebiten.NewImage(a.width, a.height)
		ebiten.SetWindowSize(a.width, a.height)
	}
	a.screen.compositeFrame(a.framebuffer)
	a.image.WritePixels(a.framebuffer)
	return nil
}

func (a *app) Draw(screen *ebiten.Image) {
	screen.DrawImage(a.image, &ebiten.DrawImageOptions{})
}

func (a *app) Layout(width, height int) (int, int) {
	if width != a.width || height != a.height {
		a.screen.setSize(width, height)
	}
	return width, height
}

func (a *app) Run() {
	const (
		defaultWidth  = 512
		defaultHeight = 320
	)

	a.width = defaultWidth
	a.height = defaultHeight

	ebiten.SetWindowSize(defaultWidth, defaultHeight)
	ebiten.SetWindowResizingMode(ebiten.WindowResizingModeEnabled)
	ebiten.SetWindowTitle("Uxn")

	options := ebiten.RunGameOptions{
		X11ClassName: "Uxn",
	}

	if err := ebiten.RunGameWithOptions(a, &options); err != nil {
		fmt.Fprintf(os.Stderr, "Error running ebiten app: %v\n", err)
	}
}
