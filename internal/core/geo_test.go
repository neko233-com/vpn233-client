package core

import (
	"os"
	"path/filepath"
	"testing"
)

func writeGeo(t *testing.T, dir string, names ...string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	for _, n := range names {
		if err := os.WriteFile(filepath.Join(dir, n), []byte("db:"+n), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}

// A release install must serve rule mode without reaching GitHub at runtime:
// the databases shipped with the app are copied into the core home.
func TestEnsureGeoReleasesBundledDatabases(t *testing.T) {
	res := t.TempDir()
	writeGeo(t, filepath.Join(res, "geo"), geoFiles...)
	dir := t.TempDir()
	m := New(dir, dir, "")

	if err := m.EnsureGeo(res); err != nil {
		t.Fatal(err)
	}
	for _, n := range geoFiles {
		b, err := os.ReadFile(filepath.Join(dir, n))
		if err != nil {
			t.Fatalf("%s not released: %v", n, err)
		}
		if string(b) != "db:"+n {
			t.Fatalf("%s copied wrong content: %q", n, b)
		}
	}

	// An existing database is kept as is, so a user-refreshed file survives.
	if err := os.WriteFile(filepath.Join(dir, "Country.mmdb"), []byte("updated"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := m.EnsureGeo(res); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(dir, "Country.mmdb")); string(b) != "updated" {
		t.Fatalf("existing database was overwritten: %q", b)
	}
}

func TestEnsureGeoIgnoresMissingSource(t *testing.T) {
	dir := t.TempDir()
	m := New(dir, dir, "")
	if err := m.EnsureGeo(t.TempDir()); err != nil {
		t.Fatalf("missing bundle should be skipped, got %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "Country.mmdb")); !os.IsNotExist(err) {
		t.Fatalf("nothing should be written without a bundle, stat err=%v", err)
	}
}
