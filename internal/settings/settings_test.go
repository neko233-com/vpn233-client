package settings

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

func TestDefaultIsCleanInstall(t *testing.T) {
	s := Default()
	if s.ActiveProfile != "" {
		t.Fatalf("fresh settings must not select a profile, got %q", s.ActiveProfile)
	}
	if s.MixedPort != 7770 || s.ControllerPort != 7771 {
		t.Fatalf("unexpected default ports: %d/%d", s.MixedPort, s.ControllerPort)
	}
	if s.Mode != "rule" || s.LogLevel != "info" || s.StartPage != "home" {
		t.Fatalf("unexpected defaults: mode=%q log=%q start=%q", s.Mode, s.LogLevel, s.StartPage)
	}
	if !regexp.MustCompile(`^[0-9a-f]{32}$`).MatchString(s.Secret) {
		t.Fatalf("secret should be 32 hex chars, got %q", s.Secret)
	}
	// A fresh install is expected to come back after a reboot and to own the
	// tunnel without a second client on it.
	if !s.LaunchAtLogin {
		t.Fatal("fresh install should launch at login")
	}
	if !s.ReplaceClashVerge {
		t.Fatal("fresh install should replace Clash Verge on takeover")
	}
}

func TestLoadKeepsReplacementOptOut(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{"replaceClashVerge":false}`), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if s.ReplaceClashVerge {
		t.Fatal("explicit opt-out was overwritten by the default")
	}
}

func TestLoadEmptyDirDoesNotSeedProfiles(t *testing.T) {
	dir := t.TempDir()
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if s.ActiveProfile != "" {
		t.Fatalf("empty data dir selected %q", s.ActiveProfile)
	}
	if _, err := os.Stat(filepath.Join(dir, "profiles", "profiles.json")); !os.IsNotExist(err) {
		t.Fatalf("settings load must not create a profile store, stat err=%v", err)
	}
}

func TestLoadAcceptsProcessStartPage(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(`{"startPage":"processes"}`), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if s.StartPage != "processes" {
		t.Fatalf("processes start page normalized away: %q", s.StartPage)
	}
}

func TestLoadNormalizesInvalidValues(t *testing.T) {
	dir := t.TempDir()
	body := `{
  "mixedPort": 0,
  "controllerPort": 99999,
  "mode": "turbo",
  "logLevel": "verbose",
  "startPage": "nowhere",
  "activeProfile": ""
}`
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if s.MixedPort != 7770 || s.ControllerPort != 7771 {
		t.Fatalf("invalid ports not normalized: %d/%d", s.MixedPort, s.ControllerPort)
	}
	if s.Mode != "rule" || s.LogLevel != "info" || s.StartPage != "home" {
		t.Fatalf("invalid enums not normalized: %q/%q/%q", s.Mode, s.LogLevel, s.StartPage)
	}
	if s.ActiveProfile != "" {
		t.Fatalf("unexpected active profile %q", s.ActiveProfile)
	}
}

func TestLoadMigratesOldDefaultPorts(t *testing.T) {
	dir := t.TempDir()
	body := `{"mixedPort":7890,"controllerPort":9097}`
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if s.MixedPort != 7770 || s.ControllerPort != 7771 {
		t.Fatalf("old defaults not migrated: %d/%d", s.MixedPort, s.ControllerPort)
	}
}

func TestLoadKeepsCustomPorts(t *testing.T) {
	dir := t.TempDir()
	body := `{"mixedPort":1080,"controllerPort":9091}`
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if s.MixedPort != 1080 || s.ControllerPort != 9091 {
		t.Fatalf("custom ports overwritten: %d/%d", s.MixedPort, s.ControllerPort)
	}
}
