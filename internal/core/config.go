package core

import (
	"fmt"
	"strings"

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
	DNS            DNSPatch
}

// DNSPatch is the resolver block the DNS page owns. Empty lists fall back to
// the recommended defaults so a config reload never leaves the core without a
// nameserver.
type DNSPatch struct {
	Mode               string
	IPv6               bool
	Nameservers        []string
	Fallback           []string
	DefaultNameservers []string
	Hosts              map[string]string
}

// empty reports whether the caller left the resolver block alone. The app
// always sends the DNS page's settings; tests and config-only callers can
// pass zero to preserve a profile's own DNS.
func (d DNSPatch) empty() bool {
	return d.Mode == "" && !d.IPv6 && len(d.Nameservers) == 0 && len(d.Fallback) == 0 && len(d.DefaultNameservers) == 0 && len(d.Hosts) == 0
}

var (
	recommendedNameservers = []string{"223.5.5.5", "119.29.29.29", "https://dns.alidns.com/dns-query", "https://doh.pub/dns-query"}
	recommendedFallback    = []string{"223.5.5.5", "119.29.29.29"}
	recommendedDefaultDNS  = []string{"223.5.5.5", "119.29.29.29"}
)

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
	// No AAAA records means no usable IPv6 egress; advertising IPv6 routes
	// anyway makes resolvers hand out AAAA and every connection first waits
	// for an IPv6 timeout. Keep the two switches consistent.
	ipv6 := o.IPv6 && o.DNS.IPv6
	doc["ipv6"] = ipv6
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

	if !o.DNS.empty() {
		dns := map[string]any{
			"enable":             true,
			"ipv6":               o.DNS.IPv6 && o.IPv6,
			"enhanced-mode":      firstNonEmpty(o.DNS.Mode, "fake-ip"),
			"fake-ip-range":      "198.18.0.1/16",
			"nameserver":         nonEmptyList(o.DNS.Nameservers, recommendedNameservers),
			"fallback":           nonEmptyList(o.DNS.Fallback, recommendedFallback),
			"default-nameserver": nonEmptyList(o.DNS.DefaultNameservers, recommendedDefaultDNS),
			"fallback-filter":    map[string]any{"geoip": true, "geoip-code": "CN", "ipcidr": []string{"240.0.0.0/4"}},
		}
		if len(o.DNS.Hosts) > 0 {
			hosts := map[string]any{}
			for k, v := range o.DNS.Hosts {
				if k = strings.TrimSpace(k); k != "" && strings.TrimSpace(v) != "" {
					hosts[k] = strings.TrimSpace(v)
				}
			}
			if len(hosts) > 0 {
				dns["hosts"] = hosts
			}
		}
		doc["dns"] = dns
	} else if _, ok := doc["dns"]; !ok {
		// A profile without DNS gets a safe default. A profile that already
		// has DNS keeps it until the user opens the DNS page and applies an
		// override.
		doc["dns"] = map[string]any{
			"enable":        true,
			"ipv6":          o.IPv6,
			"enhanced-mode": "fake-ip",
			"fake-ip-range": "198.18.0.1/16",
			"nameserver":    recommendedNameservers,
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

	// url-test and fallback groups check every node before the core starts
	// serving. A subscription whose first node is retired then blocks startup
	// for a minute or more. Lazy defers the checks until the group is used;
	// the app selects a healthy node right after boot anyway.
	if groups, ok := doc["proxy-groups"].([]any); ok {
		for _, raw := range groups {
			g, ok := raw.(map[string]any)
			if !ok {
				continue
			}
			switch g["type"] {
			case "url-test", "fallback", "load-balance":
				g["lazy"] = true
			}
		}
	}

	tun, _ := doc["tun"].(map[string]any)
	if tun == nil {
		tun = map[string]any{}
	}
	tun["enable"] = o.Tun
	if o.Tun {
		// clash-rs defaults Windows TUN MTU to 65535. smoltcp then emits
		// segments far larger than the path MTU; small 204 replies survive
		// but a full TLS handshake to Google is dropped. 1500 is safe for
		// Ethernet and PPPoE.
		tun["mtu"] = 1500
		tun["stack"] = "mixed"
		tun["auto-route"] = true
		tun["auto-detect-interface"] = true
		tun["dns-hijack"] = []string{"any:53"}
		if ipv6 {
			if _, ok := tun["inet6-address"]; !ok {
				tun["inet6-address"] = []string{"fdfe:dcba:9876::1/126"}
			}
		}
	}
	doc["tun"] = tun

	out, err := yaml.Marshal(doc)
	if err != nil {
		return nil, fmt.Errorf("encode config: %w", err)
	}
	return out, nil
}

func nonEmptyList(v []string, fallback []string) []string {
	out := make([]string, 0, len(v))
	for _, s := range v {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	if len(out) == 0 {
		return fallback
	}
	return out
}

func firstNonEmpty(v, fallback string) string {
	if strings.TrimSpace(v) == "" {
		return fallback
	}
	return v
}
