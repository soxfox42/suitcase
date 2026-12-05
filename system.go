package main

import (
	"fmt"
	"os"
)

const (
	sysExpansion = 0x2
	sysWst       = 0x4
	sysRst       = 0x5
	sysRed       = 0x8
	sysGreen     = 0xa
	sysBlue      = 0xc
	sysPrint     = 0xe
)

const (
	expMemset = 0x00

	// These are specified as cpyl/cpyr, but the reference emulator doesn't do this
	expMemcpy    = 0x01
	expMemcpyAlt = 0x02
)

type system struct {
	uxn *uxn
	dev []byte
}

func (s *system) register(uxn *uxn, base byte) {
	s.uxn = uxn
	s.dev = uxn.dev[base : base+0x10]

	uxn.deiHandlers[base+sysWst] = s.readWst
	uxn.deiHandlers[base+sysRst] = s.readRst

	uxn.deoHandlers[base+sysExpansion+1] = s.expansion
	uxn.deoHandlers[base+sysWst] = s.writeWst
	uxn.deoHandlers[base+sysRst] = s.writeRst
	uxn.deoHandlers[base+sysPrint] = s.print
}

func (s *system) readWst() byte {
	return s.uxn.wst.ptr
}

func (s *system) readRst() byte {
	return s.uxn.rst.ptr
}

func (s *system) expansion() {
	address := uint16(s.dev[sysExpansion])<<8 | uint16(s.dev[sysExpansion+1])
	cmd := s.uxn.ram[address:]
	switch cmd[0] {
	case expMemset:
		length := int(cmd[1])<<8 | int(cmd[2])
		bank := int(cmd[3])<<24 | int(cmd[4])<<16
		addr := int(cmd[5])<<8 | int(cmd[6])
		byte := cmd[7]
		length = min(length, 0x10000-addr)
		buf := s.uxn.ram[bank+addr : bank+addr+length]
		for i := range buf {
			buf[i] = byte
		}
	case expMemcpy, expMemcpyAlt:
		length := int(cmd[1])<<8 | int(cmd[2])
		srcBank := int(cmd[3])<<24 | int(cmd[4])<<16
		srcAddr := int(cmd[5])<<8 | int(cmd[6])
		dstBank := int(cmd[7])<<24 | int(cmd[8])<<16
		dstAddr := int(cmd[9])<<8 | int(cmd[10])
		length = min(length, 0x10000-srcAddr, 0x10000-dstAddr)
		src := s.uxn.ram[srcBank+srcAddr : srcBank+srcAddr+length]
		dest := s.uxn.ram[dstBank+dstAddr : dstBank+dstAddr+length]
		copy(dest, src)
	default:
		fmt.Fprintf(os.Stderr, "Error: unknown expansion command %02x\n", cmd[0])
	}
}

func (s *system) writeWst() {
	s.uxn.wst.ptr = s.dev[sysWst]
}

func (s *system) writeRst() {
	s.uxn.rst.ptr = s.dev[sysRst]
}

func (s *system) print() {
	fmt.Println(s.uxn.wst.show("WST"))
	fmt.Println(s.uxn.rst.show("RST"))
}
