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
	CorePath          string `json:"corePath"`
	Secret            string `json:"secret"`
	ActiveProfile     string `json:"activeProfile"`
}

// Default returns the settings of a fresh install.
func Default() Settings {
	return Settings{
		MixedPort:      7770,
		ControllerPort: 7771,
		Mode:           "rule",
		LogLevel:       "info",
		AutoUpdate:     true,
		CoreAutostart:  true,
		UpdateHours:    12,
		Language:       "zh",
		StartPage:      "home",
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
	// v0.9.4 has one takeover switch: TUN. An old setting that only enabled
	// the system proxy becomes TUN so the app still takes over after upgrade.
	if s.SystemProxy && !s.Tun {
		s.Tun = true
		s.SystemProxy = false
	}
	if s.Language != "en" {
		s.Language = "zh"
	}
	switch s.StartPage {
	case "home", "proxies", "map", "connections", "profiles", "rules", "logs", "tests", "processes", "settings":
	default:
		s.StartPage = d.StartPage
	}
	if s.Secret == "" {
		s.Secret = NewSecret()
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
