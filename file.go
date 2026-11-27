package main

import (
	"bytes"
	"fmt"
	"os"
	"slices"
	"strings"
)

const (
	fileSuccess = 0x2
	fileStat    = 0x4
	fileDelete  = 0x6
	fileAppend  = 0x7
	fileName    = 0x8
	fileLength  = 0xa
	fileRead    = 0xc
	fileWrite   = 0xe
)

const (
	fsNone = iota
	fsReadFile
	fsReadDir
	fsWriteFile
)

type file struct {
	uxn *uxn
	dev []byte

	state byte
	name  string
	file  *os.File
	root  *os.Root
}

func (f *file) register(uxn *uxn, base byte) {
	f.uxn = uxn
	f.dev = uxn.dev[base : base+0x10]

	uxn.deoHandlers[base+fileStat+1] = f.stat
	uxn.deoHandlers[base+fileDelete] = f.delete
	uxn.deoHandlers[base+fileName+1] = f.setName
	uxn.deoHandlers[base+fileRead+1] = f.read
	uxn.deoHandlers[base+fileWrite+1] = f.write

	root, err := os.OpenRoot(".")
	f.root = root
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error opening file root: %v\n", err)
		os.Exit(1)
	}
}

func (f *file) setName() {
	f.close()
	address := uint16(f.dev[fileName])<<8 | uint16(f.dev[fileName+1])
	name, _, _ := bytes.Cut(f.uxn.ram[address:], []byte{0})
	f.name = string(name)
}

func (f *file) length() int {
	return int(f.dev[fileLength])<<8 | int(f.dev[fileLength+1])
}

func (f *file) setSuccess(success int) {
	f.dev[fileSuccess] = byte(success >> 8)
	f.dev[fileSuccess+1] = byte(success)
}

func (f *file) stat() {
	address := int(f.dev[fileStat])<<8 | int(f.dev[fileStat+1])
	length := min(f.length(), 0x10000-address)
	buf := f.uxn.ram[address : address+length]

	info, err := f.root.Stat(f.name)

	if err != nil {
		for i := range buf {
			buf[i] = '!'
		}
	} else if info.IsDir() {
		for i := range buf {
			buf[i] = '-'
		}
	} else {
		statStr := fmt.Sprintf("%0*x", length, info.Size())
		if len(statStr) > length {
			for i := range buf {
				buf[i] = '?'
			}
		} else {
			for i := range buf {
				buf[i] = statStr[i]
			}
		}
	}

	f.setSuccess(length)
}

func (f *file) delete() {
	err := f.root.Remove(f.name)
	if err == nil {
		f.setSuccess(1)
	} else {
		f.setSuccess(0)
	}
}

func formatDir(entries []os.DirEntry) string {
	var sb strings.Builder
	for _, entry := range entries {
		if entry.IsDir() {
			fmt.Fprintf(&sb, "----\t%s/\n", entry.Name())
			continue
		}
		stat, _ := entry.Info()
		if stat.Size() > 0xffff {
			fmt.Fprintf(&sb, "????t%s\n", entry.Name())
		} else {
			fmt.Fprintf(&sb, "%04x\t%s\n", stat.Size(), entry.Name())
		}
	}
	return sb.String()
}

func (f *file) read() {
	address := int(f.dev[fileRead])<<8 | int(f.dev[fileRead+1])
	length := min(f.length(), 0x10000-address)
	buf := f.uxn.ram[address : address+length]

	f.open(false)

	switch f.state {
	case fsReadFile:
		n, _ := f.file.Read(buf)
		f.setSuccess(n)
	case fsReadDir:
		entries, _ := f.file.ReadDir(0)
		// not part of the spec, but not prohibited. I like it sorted :)
		slices.SortFunc(entries, func(a, b os.DirEntry) int {
			if a.IsDir() && !b.IsDir() {
				return -1
			}
			if !a.IsDir() && b.IsDir() {
				return 1
			}
			return strings.Compare(a.Name(), b.Name())
		})
		formatted := formatDir(entries)
		length = min(length, len(formatted))
		for i := range length - 1 {
			buf[i] = formatted[i]
		}
		buf[length-1] = 0
		f.setSuccess(length)
	}
}

func (f *file) write() {
	address := int(f.dev[fileWrite])<<8 | int(f.dev[fileWrite+1])
	length := min(f.length(), 0x10000-address)

	f.open(true)

	n, _ := f.file.Write(f.uxn.ram[address : address+length])
	f.setSuccess(n)
}

func (f *file) open(write bool) {
	if write {
		if f.state == fsWriteFile {
			return
		}
		flags := os.O_WRONLY | os.O_CREATE
		if f.dev[fileAppend] == 0 {
			flags |= os.O_TRUNC
		} else {
			flags |= os.O_APPEND
		}
		file, err := f.root.OpenFile(f.name, flags, 0o777)
		if err != nil {
			return
		}
		f.file = file
		f.state = fsWriteFile
	} else {
		if f.state == fsReadFile || f.state == fsReadDir {
			return
		}
		file, err := f.root.Open(f.name)
		if err != nil {
			return
		}
		stat, _ := file.Stat()

		f.file = file
		if stat.IsDir() {
			f.state = fsReadDir
		} else {
			f.state = fsReadFile
		}
	}
}

func (f *file) close() {
	if f.file != nil {
		f.file.Close()
		f.file = nil
	}
	f.state = fsNone
}
