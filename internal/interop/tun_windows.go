//go:build windows

package interop

import (
	"net"
	"strings"
)

// ForeignTun reports whether a live TUN adapter owned by another client is
// still up. Both clients name theirs "Mihomo", so the name is all we can
// match on; the caller only asks when VPN233 is not the one running.
func ForeignTun() bool {
	ifaces, err := net.Interfaces()
	if err != nil {
		return false
	}
	for _, i := range ifaces {
		if i.Flags&net.FlagUp == 0 {
			continue
		}
		name := strings.ToLower(i.Name)
		switch {
		case strings.Contains(name, "mihomo"),
			strings.Contains(name, "clash"),
			strings.Contains(name, "wintun"),
			strings.Contains(name, "sing-box"):
			return true
		}
	}
	return false
}
