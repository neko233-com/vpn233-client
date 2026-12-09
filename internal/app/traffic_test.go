package app

import (
	"testing"

	"github.com/neko233-com/vpn233-client/internal/core"
)

func TestAppKeyStripsWindowsPath(t *testing.T) {
	c := core.Connection{Metadata: core.ConnectionMeta{Process: `C:\Program Files\Chrome\chrome.exe`}}
	if got := appKey(c); got != "chrome.exe" {
		t.Fatalf("appKey = %q", got)
	}
}

func TestAppKeyFallsBackWhenProcessMissing(t *testing.T) {
	if got := appKey(core.Connection{}); got != "未知进程" {
		t.Fatalf("appKey = %q", got)
	}
}

func TestHostKeyPrefersHostThenIP(t *testing.T) {
	c := core.Connection{Metadata: core.ConnectionMeta{Host: "www.youtube.com", DestIP: "1.2.3.4"}}
	if got := hostKey(c); got != "www.youtube.com" {
		t.Fatalf("hostKey = %q", got)
	}
	c.Metadata.Host = ""
	if got := hostKey(c); got != "1.2.3.4" {
		t.Fatalf("hostKey fallback = %q", got)
	}
}

func TestAccumulateTrafficCountsEachByteOnce(t *testing.T) {
	a := &App{}
	c := core.Connection{
		ID:       "1",
		Upload:   100,
		Download: 1000,
		Metadata: core.ConnectionMeta{Process: `C:\a\chrome.exe`, Host: "youtube.com"},
	}
	a.accumulateTraffic([]core.Connection{c}, nil)
	if len(a.TrafficApps) != 1 || a.TrafficApps[0].Down != 1000 {
		t.Fatalf("first pass = %+v", a.TrafficApps)
	}

	prev := map[string]core.Connection{"1": c}
	c.Upload, c.Download = 150, 1500
	a.accumulateTraffic([]core.Connection{c}, prev)
	if len(a.TrafficApps) != 1 || a.TrafficApps[0].Down != 1500 || a.TrafficApps[0].Up != 150 {
		t.Fatalf("delta pass = %+v", a.TrafficApps)
	}
	if a.TrafficHosts[0].Key != "youtube.com" || a.TrafficHosts[0].Down != 1500 {
		t.Fatalf("hosts = %+v", a.TrafficHosts)
	}
}

func TestTopTrafficSortsByTotalDesc(t *testing.T) {
	m := map[string]*trafficAgg{
		"a": {up: 10, down: 10},
		"b": {up: 1, down: 100},
		"c": {up: 0, down: 0},
	}
	got := topTraffic(m, 2)
	if len(got) != 2 || got[0].Key != "b" || got[1].Key != "a" {
		t.Fatalf("topTraffic = %+v", got)
	}
}

func TestResetTrafficClearsRanking(t *testing.T) {
	a := &App{}
	c := core.Connection{ID: "1", Download: 10, Metadata: core.ConnectionMeta{Host: "x.com"}}
	a.accumulateTraffic([]core.Connection{c}, nil)
	a.ResetTraffic()
	if len(a.TrafficApps) != 0 || len(a.TrafficHosts) != 0 {
		t.Fatalf("reset left %d apps", len(a.TrafficApps))
	}
}
