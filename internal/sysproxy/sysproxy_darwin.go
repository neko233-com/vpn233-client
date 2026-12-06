//go:build darwin

package sysproxy

import (
	"os"
	"os/exec"
	"strconv"
)

// IsElevated reports whether the process can create a TUN adapter.
func IsElevated() bool { return os.Geteuid() == 0 }

// services are the network services the app tries, in order; enabling is
// best effort, as a laptop may have only one of them.
var services = []string{"Wi-Fi", "Ethernet", "Thunderbolt Bridge"}

func enable(port int) error {
	p := strconv.Itoa(port)
	var first error
	for _, svc := range services {
		if err := exec.Command("networksetup", "-setwebproxy", svc, "127.0.0.1", p).Run(); err != nil {
			if first == nil {
				first = err
			}
			continue
		}
		_ = exec.Command("networksetup", "-setsecurewebproxy", svc, "127.0.0.1", p).Run()
		_ = exec.Command("networksetup", "-setproxybypassdomains", svc, "127.0.0.1", "localhost", "*.local").Run()
		return nil
	}
	return first
}

func disable() error {
	for _, svc := range services {
		_ = exec.Command("networksetup", "-setwebproxystate", svc, "off").Run()
		_ = exec.Command("networksetup", "-setsecurewebproxystate", svc, "off").Run()
	}
	return nil
}

func enabled() bool { return false }
