package main

import (
	"syscall"
	"unsafe"
)

var foregroundWindow = user32.NewProc("GetForegroundWindow")
var foregroundPID = user32.NewProc("GetWindowThreadProcessId")
var processPath = kernel32sys.NewProc("QueryFullProcessImageNameW")

func foregroundCategory() (string, error) {
	if !unlocked() {
		return "other", nil
	}
	hwnd, _, _ := foregroundWindow.Call()
	if hwnd == 0 {
		return "other", nil
	}
	var pid uint32
	tid, _, _ := foregroundPID.Call(hwnd, uintptr(unsafe.Pointer(&pid)))
	if tid == 0 || pid == 0 {
		return "other", nil
	}
	proc, err := syscall.OpenProcess(0x1000, false, pid)
	if err != nil {
		return "other", nil
	}
	defer syscall.CloseHandle(proc)
	var buf [32768]uint16
	n := uint32(len(buf))
	ok, _, _ := processPath.Call(uintptr(proc), 0, uintptr(unsafe.Pointer(&buf[0])), uintptr(unsafe.Pointer(&n)))
	if ok == 0 || n == 0 || n > uint32(len(buf)) {
		return "other", nil
	}
	return classifyForegroundExe(syscall.UTF16ToString(buf[:n])), nil
}
