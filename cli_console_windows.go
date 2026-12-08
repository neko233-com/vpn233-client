//go:build windows

package main

import (
	"os"
	"syscall"
)

// attachConsole reconnects stdout when the process is a GUI binary started
// from a terminal, so `vpn233 --cli state` prints where the user can see it.
func attachConsole() {
	kernel32 := syscall.NewLazyDLL("kernel32.dll")
	attach := kernel32.NewProc("AttachConsole")
	const attachParentProcess = ^uintptr(0) // -1
	if r, _, _ := attach.Call(attachParentProcess); r == 0 {
		return
	}
	f, err := os.OpenFile("CONOUT$", os.O_RDWR, 0)
	if err != nil {
		return
	}
	os.Stdout = f
	os.Stderr = f
}
