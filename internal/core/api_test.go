package core

import "testing"

func TestProxyIsGroup(t *testing.T) {
	groupTypes := []string{"Selector", "URLTest", "Fallback", "LoadBalance", "Relay"}
	for _, typ := range groupTypes {
		if !(Proxy{Type: typ}).IsGroup() {
			t.Errorf("%s should be a group", typ)
		}
	}
	for _, typ := range []string{"Shadowsocks", "Vmess", "Trojan", "Direct", ""} {
		if (Proxy{Type: typ}).IsGroup() {
			t.Errorf("%s should not be a group", typ)
		}
	}
}

func TestGroupsFromOrdersGlobalFirstThenByName(t *testing.T) {
	all := map[string]Proxy{
		"GLOBAL": {Name: "GLOBAL", Type: "Selector"},
		"Proxy":  {Name: "Proxy", Type: "Selector"},
		"香港":     {Name: "香港", Type: "URLTest"},
		"hk":     {Name: "hk", Type: "Shadowsocks"},
	}
	got := GroupsFrom(all)
	if len(got) != 3 {
		t.Fatalf("groups = %v", got)
	}
	if got[0].Name != "GLOBAL" {
		t.Errorf("GLOBAL must be first: %v", got)
	}
	if got[1].Name != "Proxy" || got[2].Name != "香港" {
		t.Errorf("remaining groups not sorted by name: %v", got)
	}
}

func TestNewClientBaseURL(t *testing.T) {
	c := NewClient("127.0.0.1:7771", "s3")
	if c.Base != "http://127.0.0.1:7771" || c.Secret != "s3" {
		t.Errorf("client = %+v", c)
	}
}
