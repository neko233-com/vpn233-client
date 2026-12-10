package settings

import (
	"os"
	"path/filepath"
	"testing"
)

func writeSettings(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "settings.json"), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
	return dir
}

func TestLoadMigratesLegacySystemProxyToTun(t *testing.T) {
	dir := writeSettings(t, `{"systemProxy":true,"tun":false}`)
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if !s.Tun || s.SystemProxy {
		t.Fatalf("legacy system proxy should move to TUN: tun=%v systemProxy=%v", s.Tun, s.SystemProxy)
	}
}

func TestLoadBackfillsEmptySecret(t *testing.T) {
	dir := writeSettings(t, `{"secret":""}`)
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if len(s.Secret) != 32 {
		t.Fatalf("empty secret should be backfilled, got %q", s.Secret)
	}
}

func TestLoadClampsInvalidUpdateHours(t *testing.T) {
	dir := writeSettings(t, `{"updateHours":0}`)
	s, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if s.UpdateHours < 1 {
		t.Fatalf("updateHours = %d", s.UpdateHours)
	}
}

func TestLoadNormalizesLanguage(t *testing.T) {
	for _, lang := range []string{"en", "zh", "fr", ""} {
		dir := writeSettings(t, `{"language":"`+lang+`"}`)
		s, err := Load(dir)
		if err != nil {
			t.Fatal(err)
		}
		want := "en"
		if lang != "en" {
			want = "zh"
		}
		if s.Language != want {
			t.Errorf("language %q -> %q, want %q", lang, s.Language, want)
		}
	}
}

func TestSaveIsRoundTrip(t *testing.T) {
	dir := t.TempDir()
	s := Default()
	s.ActiveProfile = "id-a"
	if err := s.Save(dir); err != nil {
		t.Fatal(err)
	}
	got, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got.ActiveProfile != "id-a" {
		t.Fatalf("round trip lost active profile: %q", got.ActiveProfile)
	}
}
