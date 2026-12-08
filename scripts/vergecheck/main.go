// Command vergecheck applies VPN233's runtime overlay to a profile and writes
// the result, so a real Clash Verge config can be validated with mihomo -t.
//
// It lives in the repo (not build/) so scripts/verify-verge-config.ps1 keeps
// working on a fresh clone.
package main

import (
	"fmt"
	"os"
	"strconv"

	"github.com/neko233-com/vpn233-client/internal/core"
)

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintln(os.Stderr, "usage: vergecheck <in.yaml> <out.yaml> [tun]")
		os.Exit(2)
	}
	body, err := os.ReadFile(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	tun := false
	if len(os.Args) > 3 {
		tun, _ = strconv.ParseBool(os.Args[3])
	}
	out, err := core.PatchConfig(body, core.ConfigOptions{
		MixedPort:      7770,
		ControllerAddr: "127.0.0.1:7771",
		Secret:         "vpn233-check",
		Mode:           "rule",
		LogLevel:       "info",
		AllowLAN:       false,
		IPv6:           true,
		Tun:            tun,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "patch:", err)
		os.Exit(1)
	}
	if err := os.WriteFile(os.Args[2], out, 0o644); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("patched %d bytes -> %s (tun=%v)\n", len(out), os.Args[2], tun)
}
