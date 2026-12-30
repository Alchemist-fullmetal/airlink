package main

import (
	"errors"
	"syscall"
	"unsafe"
)

type dataBlob struct {
	size uint32
	data *byte
}

var crypt32 = syscall.NewLazyDLL("crypt32.dll")
var dpProtect = crypt32.NewProc("CryptProtectData")
var dpUnprotect = crypt32.NewProc("CryptUnprotectData")
var localFree = syscall.NewLazyDLL("kernel32.dll").NewProc("LocalFree")

func protectAuthority(b []byte, decrypt bool) ([]byte, error) {
	if len(b) == 0 || len(b) > 1<<20 {
		return nil, errors.New("invalid authority blob")
	}
	in := dataBlob{uint32(len(b)), &b[0]}
	var out dataBlob
	fn := dpProtect
	if decrypt {
		fn = dpUnprotect
	}
	ok, _, e := fn.Call(uintptr(unsafe.Pointer(&in)), 0, 0, 0, 0, 1, uintptr(unsafe.Pointer(&out))) // CRYPTPROTECT_UI_FORBIDDEN; current user only
	if ok == 0 {
		return nil, e
	}
	defer localFree.Call(uintptr(unsafe.Pointer(out.data)))
	if out.size == 0 || out.size > 1<<20 {
		return nil, errors.New("invalid DPAPI output")
	}
	return append([]byte(nil), unsafe.Slice(out.data, int(out.size))...), nil
}
