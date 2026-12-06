//go:build windows

package core

import (
	"os/exec"
	"syscall"
)

// hideWindow keeps the console window of the core from flashing up.
func hideWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{
		HideWindow:    true,
		CreationFlags: 0x08000000, // CREATE_NO_WINDOW
	}
}
