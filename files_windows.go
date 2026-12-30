//go:build windows

package main

import (
	"os"
	"syscall"
)

func unsafeFile(i os.FileInfo) bool {
	if i == nil || i.Mode()&os.ModeSymlink != 0 {
		return true
	}
	a, ok := i.Sys().(*syscall.Win32FileAttributeData)
	return !ok || a.FileAttributes&0x400 != 0
}
func singleLink(f *os.File) bool {
	var d syscall.ByHandleFileInformation
	return syscall.GetFileInformationByHandle(syscall.Handle(f.Fd()), &d) == nil && d.NumberOfLinks == 1 && d.FileAttributes&0x400 == 0
}
