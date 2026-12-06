package core

import (
	"testing"

	"gopkg.in/yaml.v3"
)

func TestPatchConfigOverridesRuntimeAndKeepsProfile(t *testing.T) {
	body := []byte(`mixed-port: 1
proxies:
  - name: hk
    type: ss
    server: example.com
proxy-groups:
  - name: Proxy
    type: select
    proxies: [hk]
rules:
  - MATCH,Proxy
`)
	out, err := PatchConfig(body, ConfigOptions{
		MixedPort:      7891,
		ControllerAddr: "127.0.0.1:9097",
		Secret:         "s3cret",
		Mode:           "rule",
		LogLevel:       "info",
		Tun:            true,
	})
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := yaml.Unmarshal(out, &doc); err != nil {
		t.Fatal(err)
	}
	if doc["mixed-port"] != 7891 {
		t.Errorf("mixed-port = %v", doc["mixed-port"])
	}
	if doc["secret"] != "s3cret" {
		t.Errorf("secret = %v", doc["secret"])
	}
	if _, ok := doc["port"]; ok {
		t.Error("port should be removed so only mixed-port listens")
	}
	proxies, ok := doc["proxies"].([]any)
	if !ok || len(proxies) != 1 {
		t.Fatalf("proxies lost: %#v", doc["proxies"])
	}
	tun, ok := doc["tun"].(map[string]any)
	if !ok || tun["enable"] != true {
		t.Fatalf("tun not enabled: %#v", doc["tun"])
	}
	profile, ok := doc["profile"].(map[string]any)
	if !ok || profile["store-selected"] != true {
		t.Fatalf("store-selected missing: %#v", doc["profile"])
	}
	if doc["mode"] != "rule" {
		t.Errorf("mode = %v", doc["mode"])
	}
}

func TestPatchConfigRejectsGarbage(t *testing.T) {
	if _, err := PatchConfig([]byte("- just\n- a list\n"), ConfigOptions{}); err == nil {
		t.Fatal("a non-mapping YAML should fail")
	}
}
