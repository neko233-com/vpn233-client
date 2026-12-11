package core

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// ConfigOptions are the runtime values the app applies on top of a
// profile, as Clash Verge does with its "merge" settings.
type ConfigOptions struct {
	MixedPort      int
	ControllerAddr string // host:port, local only
	Secret         string
	Mode           string
	LogLevel       string
	AllowLAN       bool
	IPv6           bool
	Tun            bool
}

// PatchConfig rewrites a profile's YAML with the app's runtime values while
// keeping proxies, providers, groups and rules untouched.
func PatchConfig(body []byte, o ConfigOptions) ([]byte, error) {
	var doc map[string]any
	if err := yaml.Unmarshal(body, &doc); err != nil {
		return nil, fmt.Errorf("parse profile: %w", err)
	}
	if doc == nil {
		return nil, fmt.Errorf("parse profile: empty document")
	}

	doc["mixed-port"] = o.MixedPort
	delete(doc, "port")
	delete(doc, "socks-port")
	delete(doc, "redir-port")
	delete(doc, "tproxy-port")
	doc["allow-lan"] = o.AllowLAN
	doc["ipv6"] = o.IPv6
	doc["mode"] = o.Mode
	doc["log-level"] = o.LogLevel
	doc["external-controller"] = o.ControllerAddr
	// A profile imported from Clash Verge can carry its sidecar pipe or a
	// TLS/Unix controller. Mihomo then opens that transport instead of the
	// TCP controller we just asked for, and every API poll looks like a dead
	// kernel. The app talks HTTP on localhost only; drop the alternatives.
	delete(doc, "external-controller-pipe")
	delete(doc, "external-controller-unix")
	delete(doc, "external-controller-tls")
	delete(doc, "external-controller-cors")
	delete(doc, "external-ui")
	delete(doc, "external-ui-name")
	delete(doc, "external-ui-url")
	doc["secret"] = o.Secret
	// The app owns bind-address: the controller never leaves localhost.
	doc["bind-address"] = "127.0.0.1"

	// Keep the node the user picked for a group across restarts.
	profile, _ := doc["profile"].(map[string]any)
	if profile == nil {
		profile = map[string]any{}
	}
	profile["store-selected"] = true
	doc["profile"] = profile

	if _, ok := doc["dns"]; !ok {
		doc["dns"] = map[string]any{
			"enable":        true,
			"ipv6":          o.IPv6,
			"enhanced-mode": "fake-ip",
			"fake-ip-range": "198.18.0.1/16",
			"nameserver":    []string{"223.5.5.5", "119.29.29.29", "8.8.8.8"},
		}
	}

	// An imported subscription may carry extra inbound listeners (other
	// clients' habits). The app exposes one mixed port only, so drop them
	// rather than let them collide with whatever else runs on the machine.
	delete(doc, "listeners")

	// A profile that ships dns.listen wants to own a fixed port (Clash Verge
	// uses 5335). Two clients on one machine would fight over it, and the app
	// never needs to serve DNS to anyone, so drop the listener entirely.
	if dns, ok := doc["dns"].(map[string]any); ok {
		delete(dns, "listen")
	}

	tun, _ := doc["tun"].(map[string]any)
	if tun == nil {
		tun = map[string]any{}
	}
	tun["enable"] = o.Tun
	if o.Tun {
		tun["stack"] = "mixed"
		tun["auto-route"] = true
		tun["auto-detect-interface"] = true
		tun["dns-hijack"] = []string{"any:53"}
	}
	doc["tun"] = tun

	out, err := yaml.Marshal(doc)
	if err != nil {
		return nil, fmt.Errorf("encode config: %w", err)
	}
	return out, nil
}
