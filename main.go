package main

import (
	"errors"
	"fmt"
	"io"
	"os"
)

const usage = "Usage: womble file.rom"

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

	var uxn uxn
	uxn.ram = make([]byte, banks*0x10000)

	var console console
	uxn.addDevice(0x0, &system{})
	uxn.addDevice(0x1, &console)
	uxn.addDevice(0xa, &file{})
	uxn.addDevice(0xb, &file{})
	uxn.addDevice(0xc, &datetime{})
	uxn.load(rom)

	console.setHasArgs(len(os.Args) > 2)
	uxn.eval(0x100)
	console.sendArgs(os.Args[2:])

	consoleBuf := make([]byte, 1024)
	for console.vector != 0 && uxn.dev[portState] == 0 {
		n, err := os.Stdin.Read(consoleBuf)
		for i := range n {
			console.sendByte(consoleBuf[i], conInput)
		}
		if err != nil {
			if errors.Is(err, io.EOF) {
				break
			}
			fmt.Fprintf(os.Stderr, "Error reading stdin: %v\n", err)
			os.Exit(1)
		}
	}
	console.sendByte('\n', conEnd)

	os.Exit(int(uxn.exitCode()))
}
