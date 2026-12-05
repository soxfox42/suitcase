package main

import (
	"fmt"
	"os"
)

const usage = "Usage: suitcase file.rom"

const banks = 0x10

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintln(os.Stderr, usage)
		os.Exit(1)
	}
	fileName := os.Args[1]

	rom, err := os.ReadFile(fileName)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading ROM: %v\n", err)
		os.Exit(1)
	}

	var (
		uxn        uxn
		console    console
		screen     screen
		controller controller
		mouse      mouse
	)

	uxn.ram = make([]byte, banks*0x10000)

	uxn.addDevice(0x0, &system{})
	uxn.addDevice(0x1, &console)
	uxn.addDevice(0x2, &screen)
	uxn.addDevice(0x8, &controller)
	uxn.addDevice(0x9, &mouse)
	uxn.addDevice(0xa, &file{})
	uxn.addDevice(0xb, &file{})
	uxn.addDevice(0xc, &datetime{})
	uxn.load(rom)

	console.setHasArgs(len(os.Args) > 2)
	uxn.eval(0x100)
	console.sendArgs(os.Args[2:])

	app := app{
		uxn:        &uxn,
		console:    &console,
		screen:     &screen,
		controller: &controller,
		mouse:      &mouse,
	}
	app.run()

	os.Exit(int(uxn.exitCode()))
}
