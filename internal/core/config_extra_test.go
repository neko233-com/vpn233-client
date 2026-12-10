package core

import (
	"testing"

	"gopkg.in/yaml.v3"
)

func patchDoc(t *testing.T, body string, o ConfigOptions) map[string]any {
	t.Helper()
	out, err := PatchConfig([]byte(body), o)
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := yaml.Unmarshal(out, &doc); err != nil {
		t.Fatal(err)
	}
	return doc
}

func TestPatchConfigDisablesTunCleanly(t *testing.T) {
	body := `proxies:
  - name: hk
    type: ss
    server: example.com
rules:
  - MATCH,DIRECT
`
	doc := patchDoc(t, body, ConfigOptions{MixedPort: 7770, ControllerAddr: "127.0.0.1:7771", Tun: false})
	tun, ok := doc["tun"].(map[string]any)
	if !ok || tun["enable"] != false {
		t.Fatalf("tun not disabled: %#v", doc["tun"])
	}
	if _, hasStack := tun["stack"]; hasStack {
		t.Error("disabled TUN must not carry an interface stack")
	}
}

func TestPatchConfigSeedsDefaultDNSWhenMissing(t *testing.T) {
	body := `proxies:
  - name: hk
    type: ss
    server: example.com
rules:
  - MATCH,DIRECT
`
	doc := patchDoc(t, body, ConfigOptions{MixedPort: 7770, ControllerAddr: "127.0.0.1:7771"})
	dns, ok := doc["dns"].(map[string]any)
	if !ok {
		t.Fatalf("dns not seeded: %#v", doc["dns"])
	}
	if dns["enable"] != true || dns["enhanced-mode"] != "fake-ip" {
		t.Errorf("dns defaults wrong: %#v", dns)
	}
	if dns["fake-ip-range"] != "198.18.0.1/16" {
		t.Errorf("fake-ip range = %v", dns["fake-ip-range"])
	}
}

func TestPatchConfigMirrorsLanAndIPv6(t *testing.T) {
	body := `proxies:
  - name: hk
    type: ss
    server: example.com
rules:
  - MATCH,DIRECT
`
	doc := patchDoc(t, body, ConfigOptions{
		MixedPort: 7770, ControllerAddr: "127.0.0.1:7771",
		AllowLAN: true, IPv6: true,
	})
	if doc["allow-lan"] != true || doc["ipv6"] != true {
		t.Errorf("lan/ipv6 not mirrored: %#v", doc)
	}
}

func TestPatchConfigKeepsUserDNSNameserver(t *testing.T) {
	body := `dns:
  enable: true
  enhanced-mode: redir-host
  nameserver: [1.1.1.1]
proxies:
  - name: hk
    type: ss
    server: example.com
rules:
  - MATCH,DIRECT
`
	doc := patchDoc(t, body, ConfigOptions{MixedPort: 7770, ControllerAddr: "127.0.0.1:7771"})
	dns := doc["dns"].(map[string]any)
	if dns["enhanced-mode"] != "redir-host" {
		t.Errorf("user DNS mode rewritten: %#v", dns)
	}
}
