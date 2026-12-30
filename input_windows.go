package main

import (
	"errors"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

var user32 = syscall.NewLazyDLL("user32.dll")
var sendInput = user32.NewProc("SendInput")
var openDesktop = user32.NewProc("OpenInputDesktop")
var closeDesktop = user32.NewProc("CloseDesktop")
var desktopInfo = user32.NewProc("GetUserObjectInformationW")
var lockWorkstation = user32.NewProc("LockWorkStation")
var mapVirtualKey = user32.NewProc("MapVirtualKeyW")

// Windows amd64 INPUT: 4-byte type, 4-byte alignment, 32-byte union.
type winInput struct {
	Type uint32
	Pad  uint32
	Data [32]byte
}
type mouseInput struct {
	X, Y              int32
	Data, Flags, Time uint32
	Extra             uintptr
}
type keyInput struct {
	VK, Scan    uint16
	Flags, Time uint32
	Extra       uintptr
}

func inputAvailable() bool { return unsafe.Sizeof(uintptr(0)) == 8 }
func unlocked() bool {
	d, _, _ := openDesktop.Call(0, 0, 1)
	if d == 0 {
		return false
	}
	defer closeDesktop.Call(d)
	var name [128]uint16
	var needed uint32
	ok, _, _ := desktopInfo.Call(d, 2, uintptr(unsafe.Pointer(&name[0])), uintptr(len(name)*2), uintptr(unsafe.Pointer(&needed)))
	return ok != 0 && syscall.UTF16ToString(name[:]) == "Default"
}
func mouse(x, y int32, d, f uint32) winInput {
	v := winInput{}
	*(*mouseInput)(unsafe.Pointer(&v.Data[0])) = mouseInput{X: x, Y: y, Data: d, Flags: f}
	return v
}
func key(vk, scan uint16, flags uint32) winInput {
	v := winInput{Type: 1}
	*(*keyInput)(unsafe.Pointer(&v.Data[0])) = keyInput{VK: vk, Scan: scan, Flags: flags}
	return v
}
func executeInput(c command) error {
	if !unlocked() {
		return errors.New("Windows input desktop unavailable")
	}
	if isLockShortcut(c) {
		ok, _, _ := lockWorkstation.Call()
		if ok == 0 {
			return errors.New("LockWorkStation rejected")
		}
		return nil
	}
	var a []winInput
	switch c.Kind {
	case "absolute":
		a = []winInput{mouse(int32(c.DX), int32(c.DY), 0, 0x8001)}
	case "move":
		a = []winInput{mouse(int32(c.DX), int32(c.DY), 0, 1)}
	case "scroll":
		if c.DY != 0 {
			a = append(a, mouse(0, 0, uint32(int32(c.DY*120)), 0x800))
		}
		if c.DX != 0 {
			a = append(a, mouse(0, 0, uint32(int32(c.DX*120)), 0x1000))
		}
		if len(a) == 0 {
			return nil
		}
	case "drag-start":
		a = []winInput{mouse(0, 0, 0, 2)}
	case "drag-end":
		a = []winInput{mouse(0, 0, 0, 4)}
	case "left", "double":
		a = []winInput{mouse(0, 0, 0, 2), mouse(0, 0, 0, 4)}
		if c.Kind == "double" {
			a = append(a, a...)
		}
	case "right", "double-right":
		a = []winInput{mouse(0, 0, 0, 8), mouse(0, 0, 0, 16)}
		if c.Kind == "double-right" {
			a = append(a, a...)
		}
	case "volume", "mute-set", "seek", "media-action":
		return mediaAction(c)
	case "key":
		vk := keys[c.Key]
		f := uint32(0)
		if (vk >= 0x21 && vk <= 0x28) || vk == 0x2d || vk == 0x2e || vk == 0x6f || vk == 0x90 || vk == 0x5b || vk == 0x5d || c.Key == "numenter" {
			f = 1
		}
		for _, m := range c.Mods {
			mf := uint32(0)
			if m == "win" {
				mf = 1
			}
			a = append(a, physicalKey(modifiers[m], mf))
		}
		a = append(a, physicalKey(vk, f), physicalKey(vk, f|2))
		for i := len(c.Mods) - 1; i >= 0; i-- {
			m := c.Mods[i]
			mf := uint32(2)
			if m == "win" {
				mf |= 1
			}
			a = append(a, physicalKey(modifiers[m], mf))
		}
	case "text":
		for _, u := range utf16.Encode([]rune(c.Text)) {
			a = append(a, key(0, u, 4), key(0, u, 6))
		}
	}
	if len(a) == 0 {
		return errors.New("empty input")
	}
	n, _, _ := sendInput.Call(uintptr(len(a)), uintptr(unsafe.Pointer(&a[0])), unsafe.Sizeof(a[0]))
	if n != uintptr(len(a)) { // Best-effort release of keys/buttons if injection was partial.
		for _, v := range a {
			if v.Type == 1 {
				p := (*keyInput)(unsafe.Pointer(&v.Data[0]))
				if p.Flags&2 != 0 {
					sendInput.Call(1, uintptr(unsafe.Pointer(&v)), unsafe.Sizeof(v))
				}
			} else {
				p := (*mouseInput)(unsafe.Pointer(&v.Data[0]))
				if p.Flags == 4 || p.Flags == 16 {
					sendInput.Call(1, uintptr(unsafe.Pointer(&v)), unsafe.Sizeof(v))
				}
			}
		}
		return errors.New("SendInput rejected or partial")
	}
	return nil
}

// Populate scan code without switching off virtual-key semantics. Use explicit left modifiers.
func physicalKey(vk uint16, flags uint32) winInput {
	switch vk {
	case 0x11:
		vk = 0xa2
	case 0x10:
		vk = 0xa0
	case 0x12:
		vk = 0xa4
	}
	scan, _, _ := mapVirtualKey.Call(uintptr(vk), 4)
	if scan&0xff00 == 0xe000 {
		flags |= 1
	}
	return key(vk, uint16(scan&0xff), flags)
}
