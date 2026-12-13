// Package settings keeps the user's preferences on disk.
package settings

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"os"
	"path/filepath"
)

// Settings is everything the app remembers between runs.
type Settings struct {
	MixedPort      int    `json:"mixedPort"`
	ControllerPort int    `json:"controllerPort"`
	AllowLAN       bool   `json:"allowLan"`
	IPv6           bool   `json:"ipv6"`
	Mode           string `json:"mode"`
	LogLevel       string `json:"logLevel"`
	Tun            bool   `json:"tun"`
	SystemProxy    bool   `json:"systemProxy"`
	AutoConnect    bool   `json:"autoConnect"`
	// ProxyMigrated marks the one-time move from global TUN to system proxy.
	ProxyMigrated bool `json:"proxyMigrated"`
	// CoreAutostart keeps mihomo running with the app, like Clash Verge:
	// nodes, rules and logs are readable without pressing "connect" first.
	CoreAutostart bool `json:"coreAutostart"`
	AutoUpdate    bool `json:"autoUpdate"`
	UpdateHours   int  `json:"updateHours"`
	LaunchAtLogin bool `json:"launchAtLogin"`
	// ReplaceClashVerge ends a running Clash Verge when VPN233 takes TUN over.
	// Two TUN clients cannot both route the machine, so the other one is
	// closed instead of being left to fight for the adapter.
	ReplaceClashVerge bool   `json:"replaceClashVerge"`
	Language          string `json:"language"`
	StartPage         string `json:"startPage"`
	DNS               DNS    `json:"dns"`
	CorePath          string `json:"corePath"`
	Secret            string `json:"secret"`
	ActiveProfile     string `json:"activeProfile"`
}

// DNS keeps the resolver overrides the DNS page writes into runtime.yaml.
type DNS struct {
	Mode               string            `json:"mode"` // fake-ip or redir-host
	IPv6               bool              `json:"ipv6"`
	Nameservers        []string          `json:"nameservers"`
	Fallback           []string          `json:"fallback"`
	DefaultNameservers []string          `json:"defaultNameservers"`
	Hosts              map[string]string `json:"hosts"`
}

// RecommendedDNS is the default a fresh install and the DNS page use: two
// domestic DoH resolvers plus plain IPv4/IPv6 fallbacks. DoH survives DNS
// poisoning better than UDP 53; the plain entries cover networks that block
// DoH entirely.
func RecommendedDNS() DNS {
	return DNS{
		Mode: "fake-ip",
		// Most proxy nodes are IPv4-only. Handing out AAAA records makes apps
		// wait for an IPv6 timeout before falling back, which looks exactly
		// like a dead VPN. Users whose nodes have IPv6 can turn this on.
		IPv6: false,
		// Plain UDP first: DoH handshakes to domestic resolvers are an extra
		// failure point while TUN is coming up, and a failed DNS lookup looks
		// exactly like a dead VPN. DoH stays in the list as a backup.
		Nameservers: []string{
			"223.5.5.5",
			"119.29.29.29",
			"https://dns.alidns.com/dns-query",
			"https://doh.pub/dns-query",
		},
		// Google/Cloudflare DoH is unreachable from mainland networks, so it
		// must not sit in the fallback path: every non-CN lookup would wait
		// for it. Fake-IP already sends the domain to the proxy, so domestic
		// resolvers are enough here.
		Fallback: []string{
			"223.5.5.5",
			"119.29.29.29",
		},
		DefaultNameservers: []string{
			"223.5.5.5",
			"119.29.29.29",
		},
		Hosts: map[string]string{},
	}
}

// Default returns the settings of a fresh install.
func Default() Settings {
	return Settings{
		MixedPort:      7770,
		ControllerPort: 7771,
		IPv6:           true,
		Mode:           "rule",
		LogLevel:       "info",
		AutoUpdate:     true,
		CoreAutostart:  true,
		ProxyMigrated:  true,
		UpdateHours:    12,
		Language:       "zh",
		StartPage:      "home",
		DNS:            RecommendedDNS(),
		Secret:         NewSecret(),
		// A desktop proxy is expected to be there after a reboot; the login
		// item is written on first launch and can still be switched off.
		LaunchAtLogin:     true,
		ReplaceClashVerge: true,
	}
}

// NewSecret makes the random password of the local controller.
func NewSecret() string {
	b := make([]byte, 16)
	if _, err := rand.Read(b); err != nil {
		return "vpn233"
	}
	return hex.EncodeToString(b)
}

// Load reads settings.json from dir, filling in defaults for what it lacks.
func Load(dir string) (Settings, error) {
	s := Default()
	data, err := os.ReadFile(filepath.Join(dir, "settings.json"))
	if err != nil {
		if os.IsNotExist(err) {
			return s, nil
		}
		return s, err
	}
	if err := json.Unmarshal(data, &s); err != nil {
		return Default(), err
	}
	s.normalize()
	return s, nil
}

func (s *Settings) normalize() {
	d := Default()
	// v0.9 moved the shipped defaults off 7890/9097 so VPN233 can run next to
	// Clash Verge or Clash for Windows without port collisions. Values that
	// are exactly the old defaults are migrated once; custom ports stay.
	if s.MixedPort == 7890 {
		s.MixedPort = d.MixedPort
	}
	if s.ControllerPort == 9097 {
		s.ControllerPort = d.ControllerPort
	}
	if s.MixedPort < 1 || s.MixedPort > 65535 {
		s.MixedPort = d.MixedPort
	}
	if s.ControllerPort < 1 || s.ControllerPort > 65535 {
		s.ControllerPort = d.ControllerPort
	}
	switch s.Mode {
	case "rule", "global", "direct":
	default:
		s.Mode = d.Mode
	}
	switch s.LogLevel {
	case "silent", "error", "warning", "info", "debug":
	default:
		s.LogLevel = d.LogLevel
	}
	if s.UpdateHours < 1 {
		s.UpdateHours = d.UpdateHours
	}
	// Move existing installs from global TUN to the system proxy once. TUN
	// reroutes every process (including the agent that maintains this app),
	// so a failed start can cut the machine off completely.
	if !s.ProxyMigrated {
		if s.Tun && !s.SystemProxy {
			s.Tun = false
			s.SystemProxy = true
		}
		s.ProxyMigrated = true
	}
	if s.Language != "en" {
		s.Language = "zh"
	}
	switch s.StartPage {
	case "home", "proxies", "map", "connections", "profiles", "rules", "logs", "tests", "processes", "dns", "settings":
	default:
		s.StartPage = d.StartPage
	}
	s.normalizeDNS()
	if s.Secret == "" {
		s.Secret = NewSecret()
	}
}

func equalStrings(a, b []string) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// normalizeDNS fills missing resolver fields and clamps the mode. Empty lists
// are treated as "use recommended" so a hand-edited settings.json cannot
// leave the core with no nameserver.
func (s *Settings) normalizeDNS() {
	d := RecommendedDNS()
	// 0.9.27 shipped DoH-first nameservers and Google/Cloudflare fallback.
	// That combination makes non-CN DNS lookups time out on mainland
	// networks. Replace the exact old defaults, leave custom lists alone.
	if equalStrings(s.DNS.Nameservers, []string{
		"https://dns.alidns.com/dns-query", "https://doh.pub/dns-query", "223.5.5.5", "119.29.29.29",
	}) {
		s.DNS.Nameservers = d.Nameservers
	}
	if equalStrings(s.DNS.Fallback, []string{
		"https://dns.google/dns-query", "https://cloudflare-dns.com/dns-query", "1.1.1.1", "8.8.8.8",
	}) {
		s.DNS.Fallback = d.Fallback
	}
	switch s.DNS.Mode {
	case "fake-ip", "redir-host":
	default:
		s.DNS.Mode = d.Mode
	}
	if len(s.DNS.Nameservers) == 0 {
		s.DNS.Nameservers = d.Nameservers
	}
	if len(s.DNS.Fallback) == 0 {
		s.DNS.Fallback = d.Fallback
	}
	if len(s.DNS.DefaultNameservers) == 0 {
		s.DNS.DefaultNameservers = d.DefaultNameservers
	}
	if s.DNS.Hosts == nil {
		s.DNS.Hosts = map[string]string{}
	}
	if !s.IPv6 {
		// An explicit IPv4-only setting wins; a missing field keeps the
		// recommended IPv6-on default from Default().
		s.DNS.IPv6 = false
	}
}

// Save writes the settings atomically.
func (s Settings) Save(dir string) error {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(s, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(dir, "settings.json.tmp")
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(dir, "settings.json"))
}
