package main

type deiHandler func() byte
type deoHandler func()

type device interface {
	register(uxn *uxn, base byte)
}
