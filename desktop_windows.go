package main

import (
	"errors"
	"image"
	"runtime"
	"syscall"
	"unsafe"
)

var gdi = syscall.NewLazyDLL("gdi32.dll")
var getDC = user32.NewProc("GetDC")
var releaseDC = user32.NewProc("ReleaseDC")
var getMetrics = user32.NewProc("GetSystemMetrics")
var setDPI = user32.NewProc("SetProcessDPIAware")

func captureDesktop(maxWidth int) (image.Image, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if !unlocked() {
		return nil, errors.New("desktop locked")
	}
	setDPI.Call()
	sw, _, _ := getMetrics.Call(0)
	sh, _, _ := getMetrics.Call(1)
	if sw == 0 || sh == 0 || sw > 16384 || sh > 16384 {
		return nil, errors.New("invalid display")
	}
	w, h := int(sw), int(sh)
	if w > maxWidth {
		h = h * maxWidth / w
		w = maxWidth
	}
	if h > 1080 {
		w = w * 1080 / h
		h = 1080
	}
	if w < 1 || h < 1 {
		return nil, errors.New("invalid size")
	}
	dc, _, _ := getDC.Call(0)
	if dc == 0 {
		return nil, errors.New("GetDC failed")
	}
	defer releaseDC.Call(0, dc)
	mem, _, _ := gdi.NewProc("CreateCompatibleDC").Call(dc)
	if mem == 0 {
		return nil, errors.New("DC failed")
	}
	defer gdi.NewProc("DeleteDC").Call(mem)
	bm, _, _ := gdi.NewProc("CreateCompatibleBitmap").Call(dc, uintptr(w), uintptr(h))
	if bm == 0 {
		return nil, errors.New("bitmap failed")
	}
	defer gdi.NewProc("DeleteObject").Call(bm)
	sel := gdi.NewProc("SelectObject")
	old, _, _ := sel.Call(mem, bm)
	if old == 0 || old == ^uintptr(0) {
		return nil, errors.New("select failed")
	}
	gdi.NewProc("SetStretchBltMode").Call(mem, 4)
	ok, _, _ := gdi.NewProc("StretchBlt").Call(mem, 0, 0, uintptr(w), uintptr(h), dc, 0, 0, sw, sh, 0x40cc0020)
	sel.Call(mem, old)
	if ok == 0 {
		return nil, errors.New("capture failed")
	}
	type bmi struct {
		Size                   uint32
		Width, Height          int32
		Planes, Bits           uint16
		Compression, SizeImage uint32
		XP, YP                 int32
		Used, Important        uint32
	}
	info := bmi{Size: 40, Width: int32(w), Height: -int32(h), Planes: 1, Bits: 32}
	im := image.NewRGBA(image.Rect(0, 0, w, h))
	n, _, _ := gdi.NewProc("GetDIBits").Call(mem, bm, 0, uintptr(h), uintptr(unsafe.Pointer(&im.Pix[0])), uintptr(unsafe.Pointer(&info)), 0)
	if int(n) != h {
		return nil, errors.New("read pixels failed")
	}
	for i := 0; i < len(im.Pix); i += 4 {
		im.Pix[i], im.Pix[i+2], im.Pix[i+3] = im.Pix[i+2], im.Pix[i], 255
	}
	// GDI desktop pixels may omit the mouse cursor; draw a small high-contrast pointer at its actual position.
	var cursor struct {
		Size, Flags uint32
		Handle      uintptr
		X, Y        int32
	}
	cursor.Size = uint32(unsafe.Sizeof(cursor))
	if r, _, _ := user32.NewProc("GetCursorInfo").Call(uintptr(unsafe.Pointer(&cursor))); r != 0 && cursor.Flags&1 != 0 && cursor.X >= 0 && cursor.Y >= 0 && int(cursor.X) < int(sw) && int(cursor.Y) < int(sh) {
		cx, cy := int(cursor.X)*w/int(sw), int(cursor.Y)*h/int(sh)
		for y := 0; y < 17; y++ {
			for x := 0; x <= y/2 && x < 9; x++ {
				if cx+x >= w || cy+y >= h {
					continue
				}
				i := (cy+y)*im.Stride + (cx+x)*4
				v := byte(255)
				if x == 0 || x == y/2 || y == 16 {
					v = 0
				}
				im.Pix[i], im.Pix[i+1], im.Pix[i+2], im.Pix[i+3] = v, v, v, 255
			}
		}
	}
	return im, nil
}
