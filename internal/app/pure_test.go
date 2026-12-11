package app

import (
	"net"
	"strconv"
	"strings"
	"testing"

	"github.com/neko233-com/vpn233-client/internal/core"
	"github.com/neko233-com/vpn233-client/internal/profile"
	"github.com/neko233-com/vpn233-client/internal/settings"
)

func TestCleanVersionStripsCorePrefix(t *testing.T) {
	cases := map[string]string{
		"Mihomo v1.19.34": "v1.19.34",
		"mihomo v1.19.34": "v1.19.34",
		"  v1.19.34  ":    "v1.19.34",
		"v1.19.34":        "v1.19.34",
		"Mihomo":          "Mihomo",
	}
	for in, want := range cases {
		if got := cleanVersion(in); got != want {
			t.Errorf("cleanVersion(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestFirstLineTruncatesNewlineAndLongText(t *testing.T) {
	if got := firstLine("one\ntwo\nthree"); got != "one" {
		t.Errorf("firstLine newline = %q", got)
	}
	long := strings.Repeat("x", 300)
	if got := firstLine(long); len(got) != 240 {
		t.Errorf("firstLine truncate len = %d, want 240", len(got))
	}
	if got := firstLine("short"); got != "short" {
		t.Errorf("firstLine short = %q", got)
	}
}

func TestNodesByDelayPutsUntestedLast(t *testing.T) {
	names := []string{"a", "b", "c"}
	delays := map[string]int{"a": 120, "b": 40}
	got := NodesByDelay(names, delays)
	// b (40) first, then a (120), c untested last.
	if got[0] != "b" || got[1] != "a" || got[2] != "c" {
		t.Errorf("NodesByDelay = %v", got)
	}
}

func TestFirstRealNodeSkipsBuiltinTargets(t *testing.T) {
	cases := []struct {
		in   []string
		want string
	}{
		{[]string{"DIRECT", "REJECT", "hk"}, "hk"},
		{[]string{"REJECT-DROP", "PASS", "COMPATIBLE"}, ""},
		{[]string{"jp"}, "jp"},
		{[]string{"DIRECT"}, ""},
	}
	for _, c := range cases {
		if got := firstRealNode(c.in); got != c.want {
			t.Errorf("firstRealNode(%v) = %q, want %q", c.in, got, c.want)
		}
	}
}

func TestPrimaryGroupPrefersFixedNamesThenSelector(t *testing.T) {
	groups := []core.Proxy{
		{Name: "GLOBAL", Type: "Selector"},
		{Name: "香港节点", Type: "Selector"},
	}
	g, ok := primaryGroup(groups)
	if !ok || g.Name != "香港节点" {
		t.Errorf("primaryGroup = %+v, ok=%v", g, ok)
	}
	fixed := []core.Proxy{{Name: "Proxy", Type: "Selector"}, {Name: "香港节点", Type: "Selector"}}
	g, ok = primaryGroup(fixed)
	if !ok || g.Name != "Proxy" {
		t.Errorf("fixed-name primaryGroup = %+v", g)
	}
	if _, ok := primaryGroup(nil); ok {
		t.Error("empty groups must report no primary")
	}
}

func TestPickPortSkipsOccupiedAndAvoids(t *testing.T) {
	// Pick a free high port, occupy it, then let pickPort move off it while
	// avoiding the next one; the third free port should be returned.
	probe, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	want := probe.Addr().(*net.TCPAddr).Port
	avoid := want + 1
	if err := probe.Close(); err != nil {
		t.Fatal(err)
	}
	l, err := net.Listen("tcp", "127.0.0.1:"+strconv.Itoa(want))
	if err != nil {
		t.Fatal(err)
	}
	defer l.Close()
	if got := pickPort(want, avoid); got != avoid+1 {
		t.Errorf("pickPort = %d, want %d", got, avoid+1)
	}
}

func TestConfigOptionsMirrorsSettings(t *testing.T) {
	a := &App{}
	a.Settings.MixedPort = 7770
	a.Settings.ControllerPort = 7771
	a.Settings.Secret = "s3"
	a.Settings.Mode = "global"
	a.Settings.LogLevel = "debug"
	a.Settings.AllowLAN = true
	a.Settings.IPv6 = true
	a.Settings.Tun = true
	opts := a.configOptions()
	if opts.MixedPort != 7770 || opts.Secret != "s3" || opts.Mode != "global" {
		t.Errorf("options lost settings: %+v", opts)
	}
	if opts.ControllerAddr != "127.0.0.1:7771" {
		t.Errorf("controller addr = %q", opts.ControllerAddr)
	}
	if !opts.AllowLAN || !opts.IPv6 || !opts.Tun {
		t.Errorf("boolean flags not mirrored: %+v", opts)
	}
}

func TestActiveProfileAndNameResolve(t *testing.T) {
	a := &App{
		Profiles: []profile.Profile{
			{ID: "id-a", Name: "A"},
			{ID: "id-b", Name: "B"},
		},
		ActiveID: "id-b",
	}
	if p, ok := a.activeProfile(); !ok || p.Name != "B" {
		t.Errorf("activeProfile = %+v, ok=%v", p, ok)
	}
	if got := a.activeName(); got != "B" {
		t.Errorf("activeName = %q", got)
	}
	a.ActiveID = "missing"
	if _, ok := a.activeProfile(); ok {
		t.Error("missing id must not resolve")
	}
	if got := a.activeName(); got != "" {
		t.Errorf("activeName missing = %q", got)
	}
}

func TestSortedNodesReadsGroupAll(t *testing.T) {
	a := &App{
		Groups: []core.Proxy{
			{Name: "Proxy", Type: "Selector", All: []string{"hk", "jp"}},
		},
	}
	if got := a.SortedNodes("Proxy"); len(got) != 2 || got[0] != "hk" {
		t.Errorf("SortedNodes = %v", got)
	}
	if got := a.SortedNodes("nope"); got != nil {
		t.Errorf("unknown group = %v", got)
	}
}

func TestRuntimePortsOverrideSettingsAfterDrift(t *testing.T) {
	a := &App{Settings: settings.Settings{MixedPort: 7770, ControllerPort: 7771}}
	if got := a.MixedPort(); got != 7770 {
		t.Fatalf("before start mixed port = %d, want 7770", got)
	}
	if got := a.ControllerPort(); got != 7771 {
		t.Fatalf("before start controller port = %d, want 7771", got)
	}
	a.setRuntimePorts(7773, 7774)
	if got := a.MixedPort(); got != 7773 {
		t.Fatalf("after drift mixed port = %d, want 7773", got)
	}
	if got := a.ControllerPort(); got != 7774 {
		t.Fatalf("after drift controller port = %d, want 7774", got)
	}
}
