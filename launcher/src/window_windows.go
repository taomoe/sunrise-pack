//go:build windows

package main

import (
	"sync"
	"syscall"
	"unsafe"
)

var (
	user32                       = syscall.NewLazyDLL("user32.dll")
	procEnumWindows              = user32.NewProc("EnumWindows")
	procIsWindowVisible          = user32.NewProc("IsWindowVisible")
	procGetWindowThreadProcessID = user32.NewProc("GetWindowThreadProcessId")

	windowProbe struct {
		sync.Mutex
		pid   uint32
		found bool
	}
	enumWindowsCallback = syscall.NewCallback(probeWindow)
)

func probeWindow(hwnd, _ uintptr) uintptr {
	var owner uint32
	procGetWindowThreadProcessID.Call(hwnd, uintptr(unsafe.Pointer(&owner)))
	if owner != windowProbe.pid {
		return 1
	}
	if visible, _, _ := procIsWindowVisible.Call(hwnd); visible == 0 {
		return 1
	}
	windowProbe.found = true
	return 0
}

func gameWindowVisible(pid uint32) bool {
	windowProbe.Lock()
	defer windowProbe.Unlock()
	windowProbe.pid = pid
	windowProbe.found = false
	procEnumWindows.Call(enumWindowsCallback, 0)
	return windowProbe.found
}
