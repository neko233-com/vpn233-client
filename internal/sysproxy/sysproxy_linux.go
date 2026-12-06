//go:build linux

package sysproxy

import (
	"os"
	"os/exec"
	"strconv"
)

// IsElevated reports whether the process can create a TUN adapter.
func IsElevated() bool { return os.Geteuid() == 0 }

func enable(port int) error {
	p := strconv.Itoa(port)
	set := func(args ...string) error {
		return exec.Command("gsettings", args...).Run()
	}
	if err := set("set", "org.gnome.system.proxy", "mode", "manual"); err != nil {
		return err
	}
	_ = set("set", "org.gnome.system.proxy.http", "host", "127.0.0.1")
	_ = set("set", "org.gnome.system.proxy.http", "port", p)
	_ = set("set", "org.gnome.system.proxy.https", "host", "127.0.0.1")
	_ = set("set", "org.gnome.system.proxy.https", "port", p)
	_ = set("set", "org.gnome.system.proxy", "ignore-hosts", "['localhost', '127.0.0.0/8', '::1']")
	return nil
}

func disable() error {
	return exec.Command("gsettings", "set", "org.gnome.system.proxy", "mode", "none").Run()
}

func enabled() bool { return false }
