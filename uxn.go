package main

import (
	"fmt"
	"log"
	"strings"
)

const (
	instMask   = 0x1f
	shortFlag  = 0x20
	returnFlag = 0x40
	keepFlag   = 0x80

	portState    = 0x0f
	exitCodeMask = 0x7f
)

const (
	opBrk = iota
	opInc
	opPop
	opNip
	opSwp
	opRot
	opDup
	opOvr
	opEqu
	opNeq
	opGth
	opLth
	opJmp
	opJcn
	opJsr
	opSth
	opLdz
	opStz
	opLdr
	opStr
	opLda
	opSta
	opDei
	opDeo
	opAdd
	opSub
	opMul
	opDiv
	opAnd
	opOra
	opEor
	opSft
)

const (
	_ = iota << 5
	opJci
	opJmi
	opJsi
	opLit
	opLit2
	opLitr
	opLit2r
)

type stack struct {
	data [256]byte
	ptr  byte
}

func (s *stack) show(name string) string {
	var sb strings.Builder
	fmt.Fprintf(&sb, "%s ", name)
	for i := s.ptr - 8; i != s.ptr; i++ {
		fmt.Fprintf(&sb, "%02x", s.data[i])
		if i == 0xff {
			sb.WriteByte('|')
		} else {
			sb.WriteByte(' ')
		}
	}
	fmt.Fprintf(&sb, "<%02x", s.ptr)
	return sb.String()
}

func (s *stack) push(value uint16, short bool) {
	if short {
		s.push(value>>8, false)
	}
	s.data[s.ptr] = byte(value)
	s.ptr++
}

func (s *stack) push1(value byte) {
	s.push(uint16(value), false)
}

func (s *stack) pushBool(value bool) {
	if value {
		s.push(1, false)
	} else {
		s.push(0, false)
	}
}

func (s *stack) pop(short bool) (value uint16) {
	s.ptr--
	value = uint16(s.data[s.ptr])
	if short {
		value |= s.pop(false) << 8
	}
	return
}

func (s *stack) pop1() byte {
	return byte(s.pop(false))
}

type uxn struct {
	ram      []byte
	dev      [256]byte
	wst, rst stack

	deiHandlers [256]deiHandler
	deoHandlers [256]deoHandler
}

func (u *uxn) addDevice(i byte, dev device) {
	dev.register(u, i<<4)
}

func (u *uxn) load(rom []byte) {
	copy(u.ram[0x100:], rom)
}

func (u *uxn) eval(pc uint16) {
	if u.dev[portState] != 0 {
		return
	}
	for {
		op := u.ram[pc]
		pc++
		switch op {
		case opBrk:
			return
		case opJci:
			offset := uint16(u.ram[pc])<<8 | uint16(u.ram[pc+1])
			pc += 2
			cond := u.wst.pop1()
			if cond != 0 {
				pc += offset
			}
			continue
		case opJmi:
			offset := uint16(u.ram[pc])<<8 | uint16(u.ram[pc+1])
			pc += 2
			pc += offset
			continue
		case opJsi:
			offset := uint16(u.ram[pc])<<8 | uint16(u.ram[pc+1])
			pc += 2
			u.rst.push(pc, true)
			pc += offset
			continue
		case opLit2:
			u.wst.push1(u.ram[pc])
			pc++
			fallthrough
		case opLit:
			u.wst.push1(u.ram[pc])
			pc++
			continue
		case opLit2r:
			u.rst.push1(u.ram[pc])
			pc++
			fallthrough
		case opLitr:
			u.rst.push1(u.ram[pc])
			pc++
			continue
		}
		short := op&shortFlag != 0
		keep := op&keepFlag != 0
		main, aux := &u.wst, &u.rst
		if op&returnFlag != 0 {
			main, aux = aux, main
		}
		keepPtr := main.ptr
		restoreArgs := func() {
			if keep {
				main.ptr = keepPtr
			}
		}

		switch op & instMask {
		case opInc:
			value := main.pop(short)
			restoreArgs()
			main.push(value+1, short)
		case opPop:
			main.pop(short)
			restoreArgs()
		case opNip:
			value := main.pop(short)
			main.pop(short)
			restoreArgs()
			main.push(value, short)
		case opSwp:
			y, x := main.pop(short), main.pop(short)
			restoreArgs()
			main.push(y, short)
			main.push(x, short)
		case opRot:
			z, y, x := main.pop(short), main.pop(short), main.pop(short)
			restoreArgs()
			main.push(y, short)
			main.push(z, short)
			main.push(x, short)
		case opDup:
			value := main.pop(short)
			restoreArgs()
			main.push(value, short)
			main.push(value, short)
		case opOvr:
			y, x := main.pop(short), main.pop(short)
			restoreArgs()
			main.push(x, short)
			main.push(y, short)
			main.push(x, short)
		case opEqu:
			y, x := main.pop(short), main.pop(short)
			restoreArgs()
			main.pushBool(x == y)
		case opNeq:
			y, x := main.pop(short), main.pop(short)
			restoreArgs()
			main.pushBool(x != y)
		case opGth:
			y, x := main.pop(short), main.pop(short)
			restoreArgs()
			main.pushBool(x > y)
		case opLth:
			y, x := main.pop(short), main.pop(short)
			restoreArgs()
			main.pushBool(x < y)
		case opJmp:
			address := main.pop(short)
			restoreArgs()
			if short {
				pc = address
			} else {
				pc += uint16(int8(address))
			}
		case opJcn:
			address, cond := main.pop(short), main.pop1()
			restoreArgs()
			if cond == 0 {
				continue
			}
			if short {
				pc = address
			} else {
				pc += uint16(int8(address))
			}
		case opJsr:
			address := main.pop(short)
			restoreArgs()
			aux.push(pc, true)
			if short {
				pc = address
			} else {
				pc += uint16(int8(address))
			}
		case opSth:
			value := main.pop(short)
			restoreArgs()
			aux.push(value, short)
		case opLdz:
			address := main.pop1()
			restoreArgs()
			main.push1(u.ram[address])
			if short {
				main.push1(u.ram[address+1])
			}
		case opStz:
			address, value := main.pop1(), main.pop(short)
			restoreArgs()
			if short {
				u.ram[address] = byte(value >> 8)
				address++
			}
			u.ram[address] = byte(value)
		case opLdr:
			offset := uint16(int8(main.pop(false)))
			restoreArgs()
			main.push1(u.ram[pc+offset])
			if short {
				main.push1(u.ram[pc+offset+1])
			}
		case opStr:
			offset, value := uint16(int8(main.pop(false))), main.pop(short)
			restoreArgs()
			if short {
				u.ram[pc+offset] = byte(value >> 8)
				offset++
			}
			u.ram[pc+offset] = byte(value)
		case opLda:
			address := main.pop(true)
			restoreArgs()
			main.push1(u.ram[address])
			if short {
				main.push1(u.ram[address+1])
			}
		case opSta:
			address, value := main.pop(true), main.pop(short)
			restoreArgs()
			if short {
				u.ram[address] = byte(value >> 8)
				address++
			}
			u.ram[address] = byte(value)
		case opDei:
			port := main.pop1()
			restoreArgs()
			main.push1(u.dei(port))
			if short {
				main.push1(u.dev[port+1])
			}
		case opDeo:
			port, value := main.pop1(), main.pop(short)
			restoreArgs()
			if short {
				u.dev[port] = byte(value >> 8)
				port++
			}
			u.deo(port, byte(value))
		case opAdd:
			y, x := main.pop(short), main.pop(short)
			restoreArgs()
			main.push(x+y, short)
		case opSub:
			y, x := main.pop(short), main.pop(short)
			restoreArgs()
			main.push(x-y, short)
		case opMul:
			y, x := main.pop(short), main.pop(short)
			restoreArgs()
			main.push(x*y, short)
		case opDiv:
			y, x := main.pop(short), main.pop(short)
			restoreArgs()
			if y == 0 {
				main.push(0, short)
			} else {
				main.push(x/y, short)
			}
		case opAnd:
			y, x := main.pop(short), main.pop(short)
			restoreArgs()
			main.push(x&y, short)
		case opOra:
			y, x := main.pop(short), main.pop(short)
			restoreArgs()
			main.push(x|y, short)
		case opEor:
			y, x := main.pop(short), main.pop(short)
			restoreArgs()
			main.push(x^y, short)
		case opSft:
			shift, value := main.pop1(), main.pop(short)
			restoreArgs()
			main.push(value>>(shift&0xf)<<(shift>>4), short)
		default:
			log.Fatalf("ofuck %02x\n", op)
		}
	}
}

func (u *uxn) dei(port byte) byte {
	if h := u.deiHandlers[port]; h != nil {
		return h()
	}
	return u.dev[port]
}

func (u *uxn) deo(port, value byte) {
	u.dev[port] = value
	if h := u.deoHandlers[port]; h != nil {
		h()
	}
}

func (u *uxn) exitCode() byte {
	return u.dev[portState] & 0x7f
}
