//go:build windows && (amd64 || arm64)

package main

import (
	"testing"
	"unsafe"
)

func TestDXGIABIStructures(t *testing.T) {
	if unsafe.Sizeof(outputDesc{}) != 96 || unsafe.Sizeof(texDesc{}) != 44 || unsafe.Sizeof(dupInfo{}) != 48 || unsafe.Sizeof(mapped{}) != 16 {
		t.Fatal("Windows SDK ABI size mismatch")
	}
}
