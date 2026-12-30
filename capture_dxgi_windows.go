//go:build windows && (amd64 || arm64)

package main

import (
	"errors"
	"image"
	"os"
	"path/filepath"
	"runtime"
	"syscall"
	"time"
	"unsafe"
)

// System directory lookup is provided by Windows; no search for DLLs beside the EXE.
var systemDirectory = syscall.NewLazyDLL("kernel32.dll").NewProc("GetSystemDirectoryW")
var iidDevice = syscall.GUID{Data1: 0x54ec77fa, Data2: 0x1377, Data3: 0x44e6, Data4: [8]byte{0x8c, 0x32, 0x88, 0xfd, 0x5f, 0x44, 0xc8, 0x4c}}
var iidOut1 = syscall.GUID{Data1: 0x00cddea8, Data2: 0x939b, Data3: 0x4b83, Data4: [8]byte{0xa3, 0x40, 0xa6, 0x85, 0x22, 0x66, 0x66, 0xcc}}
var iidTex = syscall.GUID{Data1: 0x6f15aaf2, Data2: 0xd208, Data3: 0x4e89, Data4: [8]byte{0x9a, 0xb4, 0x48, 0x95, 0x35, 0xd3, 0x4f, 0x9c}}
var errDXGI = errors.New("DXGI unavailable")

type outputDesc struct {
	Name                               [32]uint16
	Left, Top, Right, Bottom, Attached int32
	Rotation                           uint32
	Monitor                            uintptr
}
type texDesc struct{ Width, Height, Mips, Array, Format, Sample, SampleQuality, Usage, Bind, CPU, Misc uint32 }
type dupInfo struct {
	Present, Mouse           int64
	Accum, Coalesced, Masked uint32
	X, Y, Visible            int32
	Meta, Shape              uint32
}
type mapped struct {
	Data         unsafe.Pointer
	Pitch, Depth uint32
}
type duplicator struct {
	dev, ctx, dup uintptr
	stage         [2]uintptr
	ring          readbackQueue
	rgba          *image.RGBA
	cursors       [2]struct {
		visible bool
		x, y    int
	}
	w, h    int
	visible bool
	x, y    int
	lib     *syscall.DLL
}

func (d *duplicator) close() {
	for _, st := range d.stage {
		release(st)
	}
	release(d.dup)
	release(d.ctx)
	release(d.dev)
	if d.lib != nil {
		d.lib.Release()
	}
	*d = duplicator{}
}
func query(o uintptr, g *syscall.GUID) (v uintptr) {
	if !hrOK(method(o, 0, uintptr(unsafe.Pointer(g)), uintptr(unsafe.Pointer(&v)))) {
		return 0
	}
	return
}
func (d *duplicator) open() error {
	var dir [512]uint16
	n, _, _ := systemDirectory.Call(uintptr(unsafe.Pointer(&dir[0])), uintptr(len(dir)))
	if n == 0 || n >= uintptr(len(dir)) {
		return errDXGI
	}
	dll, e := syscall.LoadDLL(filepath.Join(syscall.UTF16ToString(dir[:]), "d3d11.dll"))
	if e != nil {
		return errDXGI
	}
	d.lib = dll
	proc, e := dll.FindProc("D3D11CreateDevice")
	if e != nil {
		return errDXGI
	}
	var feature uint32
	hr, _, _ := proc.Call(0, 1, 0, 0x20, 0, 0, 7, uintptr(unsafe.Pointer(&d.dev)), uintptr(unsafe.Pointer(&feature)), uintptr(unsafe.Pointer(&d.ctx)))
	if !hrOK(hr) || d.dev == 0 || d.ctx == 0 {
		return errDXGI
	}
	device := query(d.dev, &iidDevice)
	defer release(device)
	var adapter uintptr
	if !hrOK(method(device, 7, uintptr(unsafe.Pointer(&adapter)))) || adapter == 0 {
		return errDXGI
	}
	defer release(adapter)
	setDPI.Call()
	sw, _, _ := getMetrics.Call(0)
	sh, _, _ := getMetrics.Call(1)
	for i := 0; i < 32; i++ {
		var output uintptr
		if !hrOK(method(adapter, 7, uintptr(i), uintptr(unsafe.Pointer(&output)))) || output == 0 {
			break
		}
		var desc outputDesc
		valid := hrOK(method(output, 7, uintptr(unsafe.Pointer(&desc)))) && nativeOutputEligible(desc.Attached != 0, desc.Rotation, int(desc.Left), int(desc.Top), int(desc.Right), int(desc.Bottom), int(sw), int(sh))
		if !valid {
			release(output)
			continue
		}
		out := query(output, &iidOut1)
		release(output)
		if out == 0 {
			break
		}
		hr = method(out, 22, d.dev, uintptr(unsafe.Pointer(&d.dup)))
		release(out)
		if !hrOK(hr) || d.dup == 0 {
			break
		}
		d.w, d.h = int(sw), int(sh)
		return nil
	}
	return errDXGI
}
func (d *duplicator) next(width int) (*image.RGBA, error) {
	var info dupInfo
	var resource uintptr
	hr := method(d.dup, 8, 0, uintptr(unsafe.Pointer(&info)), uintptr(unsafe.Pointer(&resource)))
	if uint32(hr) == 0x887a0027 {
		if d.ring.protected {
			return nil, errProtected
		}
		if d.ring.pending {
			return d.read(d.ring.slot, width)
		}
		return nil, errNoChange
	}
	if !hrOK(hr) {
		return nil, errDXGI
	}
	defer method(d.dup, 14)
	defer release(resource)
	if info.Masked != 0 {
		d.ring.mask()
		return nil, errProtected
	}
	if resource == 0 {
		return nil, errDXGI
	}
	texture := query(resource, &iidTex)
	if texture == 0 {
		return nil, errDXGI
	}
	defer release(texture)
	var desc texDesc
	method(texture, 10, uintptr(unsafe.Pointer(&desc)))
	if desc.Format != 87 || int(desc.Width) != d.w || int(desc.Height) != d.h || desc.Width > 8192 || desc.Height > 8192 || desc.Width == 0 || desc.Height == 0 || desc.Mips != 1 || desc.Array != 1 || desc.Sample != 1 {
		return nil, errDXGI
	}
	// Cap both native staging textures together at 128 MiB.
	if int64(d.w)*int64(d.h)*8 > 128<<20 {
		return nil, errDXGI
	}
	write, previous, hasPrevious := d.ring.submit()
	if d.stage[write] == 0 {
		desc.Usage, desc.Bind, desc.CPU, desc.Misc = 3, 0, 0x20000, 0
		if !hrOK(method(d.dev, 5, uintptr(unsafe.Pointer(&desc)), 0, uintptr(unsafe.Pointer(&d.stage[write])))) || d.stage[write] == 0 {
			return nil, errDXGI
		}
	}
	if info.Mouse != 0 {
		d.visible = info.Visible != 0
		d.x, d.y = int(info.X), int(info.Y)
	}
	d.cursors[write].visible, d.cursors[write].x, d.cursors[write].y = d.visible, d.x, d.y
	method(d.ctx, 47, d.stage[write], texture)
	if hasPrevious {
		return d.read(previous, width)
	}
	return d.read(write, width)
}

// Map with DO_NOT_WAIT; a busy GPU skips a presentation rather than stalling the server.
// The latest queued copy is also drained on a timeout, so a static final frame is not lost.
func (d *duplicator) read(slot, width int) (*image.RGBA, error) {
	var m mapped
	stage := d.stage[slot]
	hr := method(d.ctx, 14, stage, 0, 1, 0x100000, uintptr(unsafe.Pointer(&m)))
	if uint32(hr) == 0x887a000a {
		return nil, errReadbackBusy
	}
	if !hrOK(hr) {
		return nil, errDXGI
	}
	defer method(d.ctx, 15, stage, 0)
	if m.Data == nil || m.Pitch < uint32(d.w*4) || m.Pitch > 65536 {
		return nil, errDXGI
	}
	im, e := scaledBGRAInto(d.rgba, unsafe.Slice((*byte)(m.Data), int(m.Pitch)*d.h), int(m.Pitch), d.w, d.h, width)
	if e != nil {
		return nil, e
	}
	d.rgba = im
	pos := d.cursors[slot]
	if pos.visible {
		marker(im, pos.x*im.Rect.Dx()/d.w, pos.y*im.Rect.Dy()/d.h)
	}
	d.ring.consume(slot)
	return im, nil
}

func newCaptureSession() *captureSession {
	if os.Getenv("AIRLINK_CAPTURE") != "dxgi" {
		return nil
	}
	s := &captureSession{requests: make(chan frameRequest), stop: make(chan struct{})}
	go s.ownDXGI()
	return s
}
func (s *captureSession) ownDXGI() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	var d duplicator
	defer d.close()
	var retry time.Time
	idle := time.NewTimer(3 * time.Second)
	defer idle.Stop()
	for {
		select {
		case <-s.stop:
			return
		case <-idle.C:
			d.close()
		case q := <-s.requests:
			if !idle.Stop() {
				select {
				case <-idle.C:
				default:
				}
			}
			idle.Reset(3 * time.Second)
			var im image.Image
			var e error
			engine := "dxgi"
			if !unlocked() {
				d.close()
				q.out <- frameResult{nil, engine, errCaptureClosed}
				continue
			}
			if d.dup == 0 && !time.Now().Before(retry) {
				if e = d.open(); e != nil {
					d.close()
					retry = time.Now().Add(5 * time.Second)
				}
			}
			if d.dup != 0 {
				var frame *image.RGBA
				frame, e = d.next(q.width)
				if e == nil {
					im = frame
				}
				if e != nil && e != errReadbackBusy && e != errNoChange && e != errProtected {
					d.close()
					retry = time.Now().Add(5 * time.Second)
				}
			}
			if im == nil && e != errReadbackBusy && e != errProtected && !(e == errNoChange && q.unchanged) {
				engine = "gdi"
				im, e = captureDesktop(q.width)
			}
			q.out <- frameResult{im, engine, e}
		}
	}
}
