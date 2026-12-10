package profile

import "testing"

func TestHasNodes(t *testing.T) {
	cases := []struct {
		name string
		body string
		want bool
	}{
		{"inline proxies", "proxies:\n  - {name: a, type: ss, server: x, port: 1}\n", true},
		{"empty map", "proxies: {}\nproxy-groups: []\n", false},
		{"no proxies", "rules: []\n", false},
		{"provider", "proxy-providers:\n  p: {type: http, url: https://x}\n", true},
		{"invalid yaml", "proxies: [\n", false},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := HasNodes([]byte(c.body)); got != c.want {
				t.Fatalf("HasNodes() = %v, want %v", got, c.want)
			}
		})
	}
}
