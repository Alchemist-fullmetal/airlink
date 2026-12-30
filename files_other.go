//go:build !windows

package main

import (
	"os"
	"syscall"
)

func unsafeFile(i os.FileInfo) bool { return i == nil || i.Mode()&os.ModeSymlink != 0 }
func singleLink(f *os.File) bool {
	i, e := f.Stat()
	if e != nil {
		return false
	}
	s, ok := i.Sys().(*syscall.Stat_t)
	return ok && s.Nlink == 1
}
