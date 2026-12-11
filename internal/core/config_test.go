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

func TestPatchConfigDropsForeignListeners(t *testing.T) {
	body := []byte(`mixed-port: 7890
listeners:
  - name: socks-in
    type: socks
    port: 7891
    listen: 0.0.0.0
dns:
  enable: true
  listen: 127.0.0.1:5335
  enhanced-mode: fake-ip
  nameserver: [223.5.5.5]
proxies:
  - {name: hk, type: ss, server: example.com, port: 443, cipher: aes-128-gcm, password: x}
rules:
  - MATCH,DIRECT
`)
	out, err := PatchConfig(body, ConfigOptions{MixedPort: 7770, ControllerAddr: "127.0.0.1:7771"})
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := yaml.Unmarshal(out, &doc); err != nil {
		t.Fatal(err)
	}
	if _, ok := doc["listeners"]; ok {
		t.Error("listeners should be dropped so only the app's mixed port listens")
	}
	dns, ok := doc["dns"].(map[string]any)
	if !ok {
		t.Fatalf("dns lost: %#v", doc["dns"])
	}
	if _, ok := dns["listen"]; ok {
		t.Error("dns.listen should be dropped to avoid fighting another client's port")
	}
	if dns["enhanced-mode"] != "fake-ip" {
		t.Errorf("dns config was rewritten: %#v", dns)
	}
}

func TestPatchConfigRejectsGarbage(t *testing.T) {
	if _, err := PatchConfig([]byte("- just\n- a list\n"), ConfigOptions{}); err == nil {
		t.Fatal("a non-mapping YAML should fail")
	}
}

func TestPatchConfigDropsClashVergeControllerPipe(t *testing.T) {
	body := []byte(`mixed-port: 7770
external-controller: 127.0.0.1:9999
external-controller-pipe: \\.\pipe\verge-mihomo-sidecar
external-controller-cors: true
external-controller-tls: true
external-ui: ui
external-ui-name: metacubexd
external-ui-url: https://example.com/ui.zip
proxies:
  - {name: hk, type: ss, server: example.com, port: 443, cipher: aes-128-gcm, password: x}
rules:
  - MATCH,DIRECT
`)
	out, err := PatchConfig(body, ConfigOptions{MixedPort: 7770, ControllerAddr: "127.0.0.1:7771", Secret: "s"})
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := yaml.Unmarshal(out, &doc); err != nil {
		t.Fatal(err)
	}
	if doc["external-controller"] != "127.0.0.1:7771" {
		t.Fatalf("external-controller = %v", doc["external-controller"])
	}
	for _, key := range []string{
		"external-controller-pipe", "external-controller-unix", "external-controller-tls",
		"external-controller-cors", "external-ui", "external-ui-name", "external-ui-url",
	} {
		if _, ok := doc[key]; ok {
			t.Errorf("%s should be removed so the TCP controller is the only API", key)
		}
	}
}

func TestPatchConfigAppliesDNSPage(t *testing.T) {
	body := []byte(`mixed-port: 7770
dns:
  enable: true
  nameserver: [1.1.1.1]
proxies:
  - {name: hk, type: ss, server: example.com, port: 443, cipher: aes-128-gcm, password: x}
rules:
  - MATCH,DIRECT
`)
	out, err := PatchConfig(body, ConfigOptions{
		MixedPort:      7770,
		ControllerAddr: "127.0.0.1:7771",
		IPv6:           true,
		DNS: DNSPatch{
			Mode:               "redir-host",
			IPv6:               true,
			Nameservers:        []string{"https://dns.alidns.com/dns-query", "223.5.5.5"},
			Fallback:           []string{"https://dns.google/dns-query"},
			DefaultNameservers: []string{"223.5.5.5", "2400:3200::1"},
			Hosts:              map[string]string{"router.lan": "192.168.1.1"},
		},
	})
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := yaml.Unmarshal(out, &doc); err != nil {
		t.Fatal(err)
	}
	dns, ok := doc["dns"].(map[string]any)
	if !ok {
		t.Fatalf("dns missing: %#v", doc["dns"])
	}
	if dns["enhanced-mode"] != "redir-host" || dns["ipv6"] != true {
		t.Fatalf("dns mode/ipv6 = %#v", dns)
	}
	if hosts, ok := dns["hosts"].(map[string]any); !ok || hosts["router.lan"] != "192.168.1.1" {
		t.Fatalf("hosts = %#v", dns["hosts"])
	}
}

func TestPatchConfigEnablesIPv6Tun(t *testing.T) {
	body := []byte(`mixed-port: 7770
proxies:
  - {name: hk, type: ss, server: example.com, port: 443, cipher: aes-128-gcm, password: x}
rules:
  - MATCH,DIRECT
`)
	out, err := PatchConfig(body, ConfigOptions{MixedPort: 7770, ControllerAddr: "127.0.0.1:7771", IPv6: true, Tun: true})
	if err != nil {
		t.Fatal(err)
	}
	var doc map[string]any
	if err := yaml.Unmarshal(out, &doc); err != nil {
		t.Fatal(err)
	}
	tun := doc["tun"].(map[string]any)
	if tun["inet6-address"] == nil {
		t.Fatal("TUN IPv6 address missing")
	}
}
