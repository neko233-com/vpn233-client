package core

import (
	"os"
	"path/filepath"
	"testing"
)

func TestBundledCorePathPrefersPackagedLayout(t *testing.T) {
	dir := t.TempDir()
	packaged := filepath.Join(dir, exeName())
	if err := os.WriteFile(packaged, []byte("packaged"), 0o644); err != nil {
		t.Fatal(err)
	}
	platform := filepath.Join(dir, "windows-amd64", exeName())
	_ = os.MkdirAll(filepath.Dir(platform), 0o755)
	if err := os.WriteFile(platform, []byte("platform"), 0o644); err != nil {
		t.Fatal(err)
	}
	if got := BundledCorePath(dir); got != packaged {
		t.Fatalf("BundledCorePath = %q, want %q", got, packaged)
	}
}

func TestInstallBundledCopiesOnce(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "mihomo-src")
	if err := os.WriteFile(src, []byte("0123456789"), 0o644); err != nil {
		t.Fatal(err)
	}
	m := New(filepath.Join(dir, "core"), filepath.Join(dir, "logs"), "")
	if err := m.InstallBundled(src); err != nil {
		t.Fatal(err)
	}
	got, err := os.ReadFile(m.BinPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "0123456789" {
		t.Fatalf("installed core = %q", got)
	}
	if err := os.WriteFile(src, []byte("different"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := m.InstallBundled(src); err != nil {
		t.Fatal(err)
	}
	got, _ = os.ReadFile(m.BinPath)
	if string(got) != "different" {
		t.Fatalf("stale core was not replaced: %q", got)
	}
}
