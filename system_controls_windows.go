package main

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"syscall"
	"unsafe"
)

var kernel32sys = syscall.NewLazyDLL("kernel32.dll")
var metricMu sync.Mutex
var prevIdle, prevKernel, prevUser uint64

func hostMetrics() map[string]string {
	out := map[string]string{}
	metricMu.Lock()
	defer metricMu.Unlock()
	var idle, kernel, user uint64
	if r, _, _ := kernel32sys.NewProc("GetSystemTimes").Call(uintptr(unsafe.Pointer(&idle)), uintptr(unsafe.Pointer(&kernel)), uintptr(unsafe.Pointer(&user))); r != 0 {
		if prevKernel > 0 && kernel >= prevKernel && user >= prevUser && idle >= prevIdle {
			total := kernel - prevKernel + user - prevUser
			id := idle - prevIdle
			if total > 0 && id <= total {
				out["CPU"] = fmt.Sprintf("%.0f%%", 100*float64(total-id)/float64(total))
			}
		}
		prevIdle, prevKernel, prevUser = idle, kernel, user
	}
	type memory struct {
		Length, Load                                                   uint32
		Total, Avail, Page, PageAvail, Virtual, VirtualAvail, Extended uint64
	}
	m := memory{Length: 64}
	if r, _, _ := kernel32sys.NewProc("GlobalMemoryStatusEx").Call(uintptr(unsafe.Pointer(&m))); r != 0 && m.Total > 0 {
		out["RAM"] = fmt.Sprintf("%d%% · %.1f/%.1f GiB", m.Load, float64(m.Total-m.Avail)/(1<<30), float64(m.Total)/(1<<30))
	}
	type power struct {
		AC, Flag, Percent, Reserved uint8
		Life, Full                  uint32
	}
	p := power{}
	if r, _, _ := kernel32sys.NewProc("GetSystemPowerStatus").Call(uintptr(unsafe.Pointer(&p))); r != 0 && p.Percent <= 100 && p.Flag&128 == 0 {
		out["Battery"] = fmt.Sprintf("%d%%", p.Percent)
		if p.AC == 1 {
			out["Battery"] += " · AC"
		}
	}
	drive := filepath.VolumeName(os.Getenv("SystemRoot"))
	if drive != "" {
		ptr, e := syscall.UTF16PtrFromString(drive + `\`)
		if e == nil {
			var available, total, free uint64
			if r, _, _ := kernel32sys.NewProc("GetDiskFreeSpaceExW").Call(uintptr(unsafe.Pointer(ptr)), uintptr(unsafe.Pointer(&available)), uintptr(unsafe.Pointer(&total)), uintptr(unsafe.Pointer(&free))); r != 0 {
				out["Storage"] = fmt.Sprintf("%.1f GiB free", float64(available)/(1<<30))
			}
		}
	}
	return out
}
func hostSystemAction(action, app string) error {
	if !unlocked() {
		return errors.New("desktop locked")
	}
	root := os.Getenv("SystemRoot")
	if root == "" {
		return errors.New("SystemRoot unavailable")
	}
	system := filepath.Join(root, "System32")
	switch action {
	case "lock":
		r, _, _ := user32.NewProc("LockWorkStation").Call()
		if r == 0 {
			return errors.New("Windows did not accept lock")
		}
		return nil
	case "display-off":
		r, _, _ := user32.NewProc("PostMessageW").Call(0xffff, 0x112, 0xf170, 2)
		if r == 0 {
			return errors.New("display command rejected")
		}
		return nil
	case "sleep":
		r, _, _ := syscall.NewLazyDLL("powrprof.dll").NewProc("SetSuspendState").Call(0, 0, 0)
		if r == 0 {
			return errors.New("sleep rejected")
		}
		return nil
	case "shutdown", "restart":
		flag := "/s"
		if action == "restart" {
			flag = "/r"
		}
		return exec.Command(filepath.Join(system, "shutdown.exe"), flag, "/t", "0").Run()
	case "launch":
		var path string
		switch app {
		case "explorer":
			path = filepath.Join(root, "explorer.exe")
		case "notepad":
			path = filepath.Join(system, "notepad.exe")
		case "calculator":
			path = filepath.Join(system, "calc.exe")
		default:
			return errors.New("not approved")
		}
		cmd := exec.Command(path)
		if e := cmd.Start(); e != nil {
			return e
		}
		go cmd.Wait()
		return nil
	}
	return errors.New("unsupported action")
}
