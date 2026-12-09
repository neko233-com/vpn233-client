package app

import (
	"net"
	"strings"
)

// foreignTunAdapter reports the name of a live TUN adapter that another
// client owns, such as Clash Verge's Mihomo device. Two TUN clients cannot
// both route the machine's traffic: the last one to start wins and the other
// silently stops passing packets, so the app warns before that happens.
//
// It cannot tell our own adapter from theirs by name (both default to
// "Mihomo"), so callers only ask when our core is not running.
func foreignTunAdapter() (string, bool) {
	ifaces, err := net.Interfaces()
	if err != nil {
		return "", false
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
			return i.Name, true
		}
	}
	return "", false
}
