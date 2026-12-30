package main

import (
	"os"
	"syscall"
	"unsafe"
)

func qrUTF8() bool {
	n, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetConsoleOutputCP").Call()
	return n == 65001
}

func qrConsoleAttached() bool {
	var mode uint32
	r, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetConsoleMode").Call(os.Stdout.Fd(), uintptr(unsafe.Pointer(&mode)))
	return r != 0
}
