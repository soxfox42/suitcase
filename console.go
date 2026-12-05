package main

import (
	"errors"
	"fmt"
	"io"
	"os"
)

const (
	conVector = 0x0
	conRead   = 0x2
	conType   = 0x7
	conWrite  = 0x8
	conError  = 0x9
)

const (
	conNone = iota
	conInput
	conArg
	conArgEnd
	conEnd
)

type console struct {
	uxn    *uxn
	dev    []byte
	lines  chan []byte
	vector uint16
}

func (c *console) register(uxn *uxn, base byte) {
	c.uxn = uxn
	c.dev = uxn.dev[base : base+0x10]
	c.lines = make(chan []byte)

	uxn.deoHandlers[base+conVector+1] = c.setVector
	uxn.deoHandlers[base+conWrite] = c.write
	uxn.deoHandlers[base+conError] = c.error

	go func() {
		consoleBuf := make([]byte, 1024)
		for {
			n, err := os.Stdin.Read(consoleBuf)
			c.lines <- consoleBuf[:n]
			if err != nil {
				if errors.Is(err, io.EOF) {
					close(c.lines)
					break
				}
				fmt.Fprintf(os.Stderr, "Error reading stdin: %v\n", err)
				os.Exit(1)
			}
		}
	}()
}

func (c *console) setVector() {
	c.vector = uint16(c.dev[conVector])<<8 | uint16(c.dev[conVector+1])
}

func (c *console) write() {
	os.Stdout.Write([]byte{c.dev[conWrite]})
}

func (c *console) error() {
	os.Stderr.Write([]byte{c.dev[conWrite]})
}

func (c *console) sendByte(val, typ byte) {
	if c.vector == 0 {
		return
	}
	c.dev[conRead] = val
	c.dev[conType] = typ
	c.uxn.eval(c.vector)
}

func (c *console) setHasArgs(hasArgs bool) {
	if hasArgs {
		c.dev[conType] = 1
	} else {
		c.dev[conType] = 0
	}
}

func (c *console) sendArgs(args []string) {
	for i, arg := range args {
		for _, b := range []byte(arg) {
			c.sendByte(b, conArg)
		}
		if i == len(args)-1 {
			c.sendByte('\n', conEnd)
		} else {
			c.sendByte('\n', conArgEnd)
		}
	}
}

func (c *console) sendStdin() {
	select {
	case line, ok := <-c.lines:
		for _, b := range line {
			c.sendByte(b, conInput)
		}
		if !ok {
			c.sendByte('\n', conEnd)
			c.lines = nil
			return
		}
	default:
	}
}
