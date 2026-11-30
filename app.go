package main

import (
	"fmt"
	"image/color"
	"os"

	"github.com/hajimehoshi/ebiten/v2"
)

const (
	defaultWidth  = 64 * 8
	defaultHeight = 40 * 8
)

type app struct {
	uxn    *uxn
	screen *screen
}

func (a *app) Update() error {
	a.uxn.mu.Lock()
	defer a.uxn.mu.Unlock()
	if a.screen.vector == 0 {
		return nil
	}
	if a.uxn.dev[portState] != 0 {
		return ebiten.Termination
	}
	a.uxn.eval(a.screen.vector)
	return nil
}

func (a *app) Draw(screen *ebiten.Image) {
	screen.Fill(color.RGBA{255, 0, 0, 255})
}

func (a *app) Layout(width, height int) (int, int) {
	a.screen.setSize(width, height)
	return width, height
}

func (a *app) Run() {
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
