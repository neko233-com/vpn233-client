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
	procEnumWindows   = user32.NewProc("EnumWindows")
	procGetWindowText = user32.NewProc("GetWindowTextW")
	procGetWindowLen  = user32.NewProc("GetWindowTextLengthW")
	procIsIconic      = user32.NewProc("IsIconic")
	procShowWindow    = user32.NewProc("ShowWindow")
	procSetForeground = user32.NewProc("SetForegroundWindow")
	procBringToTop    = user32.NewProc("BringWindowToTop")
	procGetThreadPID  = user32.NewProc("GetWindowThreadProcessId")
	procAttachInput   = user32.NewProc("AttachThreadInput")
	procGetForeground = user32.NewProc("GetForegroundWindow")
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
// so a second click on the icon looks like the first one waking up. The
// window may be minimized or hidden to the tray, so restore and show it
// before handing it the foreground; a plain SetForegroundWindow on a
// background process is silently rejected by Windows without the thread
// input attach.
func focusExistingWindow() {
	hwnd := findMainWindow()
	if hwnd == 0 {
		return
	}
	const (
		swRestore = 9
		swShow    = 5
	)
	// Restore first when minimized, then make sure it is visible even when
	// it was hidden to the tray.
	if iconic, _, _ := procIsIconic.Call(hwnd); iconic != 0 {
		procShowWindow.Call(hwnd, swRestore)
	}
	procShowWindow.Call(hwnd, swShow)

	fg, _, _ := procGetForeground.Call()
	foreThread, _, _ := procGetThreadPID.Call(fg)
	appThread, _, _ := procGetThreadPID.Call(hwnd)
	procAttachInput.Call(foreThread, appThread, 1)
	procBringToTop.Call(hwnd)
	procSetForeground.Call(hwnd)
	procAttachInput.Call(foreThread, appThread, 0)
}

// findMainWindow returns the top-level window whose title identifies
// VPN233, walking every top-level window rather than relying on an exact
// FindWindow match (the webview may suffix the title in some builds).
func findMainWindow() uintptr {
	var found uintptr
	cb := syscall.NewCallback(func(hwnd uintptr, lparam uintptr) uintptr {
		if lparam != 0 {
			return 0
		}
		length, _, _ := procGetWindowLen.Call(hwnd)
		if length == 0 {
			return 1
		}
		buf := make([]uint16, length+1)
		procGetWindowText.Call(hwnd, uintptr(unsafe.Pointer(&buf[0])), uintptr(length+1))
		if syscall.UTF16ToString(buf) == "VPN233" {
			found = hwnd
			return 0
		}
		return 1
	})
	procEnumWindows.Call(cb, 0)
	return found
}
