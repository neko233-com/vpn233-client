package profile

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sampleYAML = `proxies:
  - name: hk
    type: ss
    server: example.com
rules:
  - MATCH,DIRECT
`

func TestValidateYAMLRejectsPlainText(t *testing.T) {
	if err := validateYAML([]byte("hello world")); err == nil {
		t.Fatal("plain text must be rejected")
	}
	if err := validateYAML([]byte(sampleYAML)); err != nil {
		t.Fatalf("valid profile rejected: %v", err)
	}
}

func TestHostNameStripsSchemeAndQuery(t *testing.T) {
	cases := map[string]string{
		"https://example.com/sub?token=1": "example.com",
		"example.com/path":                "example.com",
		"":                                "订阅",
	}
	for in, want := range cases {
		if got := hostName(in); got != want {
			t.Errorf("hostName(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestOpenResolvesRelativeAndBarePath(t *testing.T) {
	dir := t.TempDir()
	meta := `[
		{"id":"id-a","name":"A","kind":"local","path":"rel.yaml"},
		{"id":"id-b","name":"B","kind":"local","path":""}
	]`
	if err := os.WriteFile(filepath.Join(dir, "profiles.json"), []byte(meta), 0o644); err != nil {
		t.Fatal(err)
	}
	store, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	list := store.List()
	if len(list) != 2 {
		t.Fatalf("loaded %d profiles", len(list))
	}
	for _, p := range list {
		if !filepath.IsAbs(p.Path) {
			t.Errorf("profile %s path not absolute: %q", p.ID, p.Path)
		}
	}
}

func TestConfigureRenameAndRemove(t *testing.T) {
	dir := t.TempDir()
	store, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(t.TempDir(), "in.yaml")
	if err := os.WriteFile(src, []byte(sampleYAML), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := store.AddLocal("A", src)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Configure(p.ID, false, 6); err != nil {
		t.Fatal(err)
	}
	got, _ := store.Get(p.ID)
	if got.AutoUpdate || got.IntervalHours != 6 {
		t.Errorf("configure did not persist: %+v", got)
	}
	if err := store.Rename(p.ID, "B"); err != nil {
		t.Fatal(err)
	}
	got, _ = store.Get(p.ID)
	if got.Name != "B" {
		t.Errorf("rename did not persist: %q", got.Name)
	}
	if err := store.Remove(p.ID); err != nil {
		t.Fatal(err)
	}
	if _, ok := store.Get(p.ID); ok {
		t.Fatal("removed profile still listed")
	}
	if _, err := os.Stat(p.Path); !os.IsNotExist(err) {
		t.Fatalf("profile file not removed: %v", err)
	}
}

func TestUpdateRejectsLocalProfile(t *testing.T) {
	dir := t.TempDir()
	store, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(t.TempDir(), "in.yaml")
	if err := os.WriteFile(src, []byte(sampleYAML), 0o644); err != nil {
		t.Fatal(err)
	}
	p, err := store.AddLocal("A", src)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Update(p.ID); err == nil {
		t.Fatal("local profile must refuse update")
	}
}

func TestConfigureUnknownProfileErrors(t *testing.T) {
	dir := t.TempDir()
	store, err := Open(dir)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Configure("nope", true, 24); err == nil {
		t.Fatal("unknown profile should error")
	}
	if err := store.Rename("nope", "X"); err == nil {
		t.Fatal("unknown profile rename should error")
	}
	if err := store.Remove("nope"); err == nil {
		t.Fatal("unknown profile remove should error")
	}
}

func TestSubscriptionUAIdentifiesMihomo(t *testing.T) {
	// Portals gate the full node list behind a recognized core UA; a custom
	// app UA comes back with an empty proxies block.
	if !strings.HasPrefix(subscriptionUA, "mihomo/") {
		t.Fatalf("subscription UA must identify mihomo, got %q", subscriptionUA)
	}
}
