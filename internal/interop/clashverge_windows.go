//go:build windows

// Package interop removes the other proxy client from the machine when VPN233
// takes the tunnel over. Clash Verge keeps its mihomo core running in the
// background with TUN off; the moment both clients ask for TUN, the later one
// wins and the earlier one looks broken. Rather than letting the user debug a
// silent conflict, VPN233 ends Clash Verge and runs the tunnel alone.
package interop

import (
	"bytes"
	"errors"
	"os/exec"
	"strings"
	"syscall"
	"time"
)

// externalCmdTimeout bounds tasklist/sc/taskkill. A wedged SCM or WMI query
// must not hold the elevated helper (and therefore TUN startup) hostage.
const externalCmdTimeout = 4 * time.Second

// tasklist is slower than sc/taskkill on machines with many processes, so it
// gets its own, wider budget.
const tasklistTimeout = 8 * time.Second

func runLimited(cmd *exec.Cmd) bool {
	hide(cmd)
	if err := cmd.Start(); err != nil {
		return false
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		return err == nil
	case <-time.After(externalCmdTimeout):
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		<-done
		return false
	}
}

func outputLimited(cmd *exec.Cmd) ([]byte, error) {
	var buf bytes.Buffer
	cmd.Stdout = &buf
	hide(cmd)
	if err := cmd.Start(); err != nil {
		return nil, err
	}
	done := make(chan error, 1)
	go func() { done <- cmd.Wait() }()
	select {
	case err := <-done:
		return buf.Bytes(), err
	case <-time.After(tasklistTimeout):
		if cmd.Process != nil {
			_ = cmd.Process.Kill()
		}
		<-done
		return nil, errors.New("command timed out")
	}
}

// vergeImages are the executables Clash Verge ships. Its core goes first so
// the TUN adapter is released before its window can ask for another one.
// "mihomo.exe" is deliberately absent: that is VPN233's own core.
var vergeImages = []string{
	"verge-mihomo.exe",
	"clash-meta.exe",
	"clash-verge.exe",
	"Clash Verge.exe",
}

// vergeServices run Clash Verge's privileged helper. It is the piece that
// restarts verge-mihomo after the core is killed, so a takeover has to stop
// the service before it can keep the core dead. Its own executable is never
// taskkilled: the service manager would only flag it as a crash.
var vergeServices = []string{
	"clash_verge_service",
	"clash-verge-service",
	"ClashVergeService",
}

const serviceImage = "clash-verge-service.exe"

func hide(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
}

func tasklist() string {
	cmd := exec.Command("tasklist.exe", "/NH", "/FO", "CSV")
	out, err := outputLimited(cmd)
	if err != nil {
		return ""
	}
	return string(out)
}

// Running lists the Clash Verge executables that are alive right now.
func Running() []string {
	return runningIn(tasklist())
}

// runningIn keeps the tasklist parsing testable without a live process.
func runningIn(list string) []string {
	var found []string
	for _, img := range vergeImages {
		if hasImage(list, img) {
			found = append(found, img)
		}
	}
	return found
}

func hasImage(list, img string) bool {
	quoted := `"` + strings.ToLower(img) + `"`
	for _, line := range strings.Split(list, "\n") {
		line = strings.ToLower(strings.TrimSpace(line))
		if strings.HasPrefix(line, quoted+",") {
			return true
		}
	}
	return false
}

// Quit ends Clash Verge and its core, then waits up to wait for the TUN
// adapter it owned to disappear. The service goes first: killing the core
// while the service lives only makes it restart, which is how two clients end
// up fighting over the tunnel. It returns what it actually changed, so the
// caller can tell the user instead of doing it silently.
func Quit(wait time.Duration) []string {
	var changed []string
	changed = append(changed, stopServices()...)
	images := Running()
	for _, img := range images {
		_ = runLimited(exec.Command("taskkill.exe", "/F", "/T", "/IM", img))
	}
	changed = append(changed, images...)
	if len(changed) == 0 {
		return nil
	}
	deadline := time.Now().Add(wait)
	for time.Now().Before(deadline) {
		if !ForeignTun() {
			break
		}
		time.Sleep(150 * time.Millisecond)
	}
	return changed
}

// stopServices stops every Clash Verge service that answers and leaves it on
// demand start, so a reboot cannot hand the tunnel back before VPN233 is up.
// The binary stays installed; restoring it is one command:
// sc config clash_verge_service start= auto
func stopServices() []string {
	var stopped []string
	for _, name := range vergeServices {
		if runLimited(exec.Command("sc.exe", "stop", name)) {
			stopped = append(stopped, name)
		}
		_ = runLimited(exec.Command("sc.exe", "config", name, "start=", "demand"))
	}
	if len(stopped) == 0 {
		return nil
	}
	deadline := time.Now().Add(6 * time.Second)
	for time.Now().Before(deadline) {
		if !hasImage(tasklist(), serviceImage) {
			break
		}
		time.Sleep(200 * time.Millisecond)
	}
	return stopped
}
