//go:build windows

package main

import (
	"errors"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// mutexHandle is kept for the life of the process: the named mutex is the
// single-instance lock, and closing it would let a second copy in.
var mutexHandle windows.Handle

var (
	user32            = syscall.NewLazyDLL("user32.dll")
	procFindWindow    = user32.NewProc("FindWindowW")
	procShowWindow    = user32.NewProc("ShowWindow")
	procSetForeground = user32.NewProc("SetForegroundWindow")
)

// acquireSingleInstance reports whether this process may run. MyGo's own lock
// goes through its IPC socket and can be missed by a copy that starts while
// the first one is still bringing its window up; a named mutex is decided by
// the kernel before any of that, so two cores can never start at once.
func acquireSingleInstance() bool {
	name, err := windows.UTF16PtrFromString(`Local\VPN233.SingleInstance`)
	if err != nil {
		return true
	}
	h, err := windows.CreateMutex(nil, false, name)
	if err != nil {
		if errors.Is(err, windows.ERROR_ALREADY_EXISTS) {
			focusExistingWindow()
			return false
		}
		return true
	}
	mutexHandle = h
	return true
}

// focusExistingWindow brings the copy that owns the mutex back to the front,
// so a second click on the icon looks like the first one waking up.
func focusExistingWindow() {
	title, err := windows.UTF16PtrFromString("VPN233")
	if err != nil {
		return
	}
	hwnd, _, _ := procFindWindow.Call(0, uintptr(unsafe.Pointer(title)))
	if hwnd == 0 {
		return
	}
	const swRestore = 9
	procShowWindow.Call(hwnd, swRestore)
	procSetForeground.Call(hwnd)
}
