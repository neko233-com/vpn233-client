package app

import (
	"sort"
	"strings"
	"time"

	"github.com/neko233-com/vpn233-client/internal/core"
)

// TrafficStat is one row of the traffic ranking: who moved how many bytes.
type TrafficStat struct {
	Key   string
	Up    int64
	Down  int64
	Conns int
}

// Total is the row's combined traffic.
func (s TrafficStat) Total() int64 { return s.Up + s.Down }

type trafficAgg struct {
	up, down int64
	conns    int
}

// trafficPair is a connection's stable app/host labels, computed once per
// connection instead of on every poll: process and host never change for a
// live connection, and the string work showed up in the CPU profile on
// profiles with hundreds of connections.
type trafficPair struct {
	app, host string
}

const (
	trafficRankLimit = 200
	trafficKeyLimit  = 2048
)

// accumulateTraffic rolls the per-connection delta since prev into per-app and
// per-host session totals. prev is the previous snapshot keyed by connection
// id, so a connection contributes each byte once.
func (a *App) accumulateTraffic(cur []core.Connection, prev map[string]core.Connection) {
	if a.trafficApp == nil {
		a.trafficApp = make(map[string]*trafficAgg, 64)
		a.trafficHost = make(map[string]*trafficAgg, 256)
		a.trafficKey = make(map[string]trafficPair, 256)
		a.TrafficSince = time.Now()
	}
	for _, c := range cur {
		du, dd := c.Upload, c.Download
		fresh := true
		if p, ok := prev[c.ID]; ok {
			fresh = false
			du, dd = c.Upload-p.Upload, c.Download-p.Download
			if du < 0 {
				du = 0
			}
			if dd < 0 {
				dd = 0
			}
			if du == 0 && dd == 0 {
				continue
			}
		}
		pair, ok := a.trafficKey[c.ID]
		if !ok {
			if len(a.trafficKey) >= trafficKeyLimit {
				a.trafficKey = make(map[string]trafficPair, 256)
			}
			pair = trafficPair{app: appKey(c), host: hostKey(c)}
			a.trafficKey[c.ID] = pair
		}
		a.bumpTraffic(a.trafficApp, pair.app, du, dd, fresh)
		if pair.host != "" {
			a.bumpTraffic(a.trafficHost, pair.host, du, dd, fresh)
		}
	}
	// Forget labels of connections that closed, or the map would grow with
	// every request the browser makes all session.
	if len(a.trafficKey) > 512 && len(cur) < len(a.trafficKey)/2 {
		live := make(map[string]struct{}, len(cur))
		for _, c := range cur {
			live[c.ID] = struct{}{}
		}
		for id := range a.trafficKey {
			if _, ok := live[id]; !ok {
				delete(a.trafficKey, id)
			}
		}
	}
	a.TrafficApps = topTraffic(a.trafficApp, trafficRankLimit)
	a.TrafficHosts = topTraffic(a.trafficHost, trafficRankLimit)
}

func (a *App) bumpTraffic(m map[string]*trafficAgg, key string, up, down int64, fresh bool) {
	agg, ok := m[key]
	if !ok {
		if len(m) >= trafficKeyLimit {
			return
		}
		agg = &trafficAgg{}
		m[key] = agg
	}
	agg.up += up
	agg.down += down
	if fresh {
		agg.conns++
	}
}

// appKey names the process behind a connection. mihomo reports a full path on
// Windows, so only the executable name is kept.
func appKey(c core.Connection) string {
	p := strings.TrimSpace(c.Metadata.Process)
	if p == "" {
		return "未知进程"
	}
	p = strings.ReplaceAll(p, "\\", "/")
	if i := strings.LastIndex(p, "/"); i >= 0 && i+1 < len(p) {
		p = p[i+1:]
	}
	if p == "" {
		return "未知进程"
	}
	return p
}

// hostKey names the destination: the SNI host when the core resolved one,
// otherwise the bare IP.
func hostKey(c core.Connection) string {
	if h := strings.TrimSpace(c.Metadata.Host); h != "" {
		return h
	}
	return strings.TrimSpace(c.Metadata.DestIP)
}

// topTraffic returns the heaviest rows, biggest total first.
func topTraffic(m map[string]*trafficAgg, n int) []TrafficStat {
	out := make([]TrafficStat, 0, len(m))
	for k, v := range m {
		out = append(out, TrafficStat{Key: k, Up: v.up, Down: v.down, Conns: v.conns})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Total() != out[j].Total() {
			return out[i].Total() > out[j].Total()
		}
		return out[i].Key < out[j].Key
	})
	if len(out) > n {
		out = out[:n]
	}
	return out
}

// TrafficTotals sums the session ranking back into one up/down pair.
func (a *App) TrafficTotals() (up, down int64) {
	for _, s := range a.TrafficApps {
		up += s.Up
		down += s.Down
	}
	return up, down
}

// ResetTraffic starts a new accounting window.
func (a *App) ResetTraffic() {
	a.trafficApp = nil
	a.trafficHost = nil
	a.TrafficApps = nil
	a.TrafficHosts = nil
	a.TrafficSince = time.Time{}
}
