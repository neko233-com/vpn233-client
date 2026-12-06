package ui

import (
	"math"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/neko233-com/vpn233-client/internal/app"
	"github.com/neko233-com/vpn233-client/internal/geo"
)

func TestWrapYawWrapsBothWays(t *testing.T) {
	cases := []struct{ in, want float64 }{
		{0, 0},
		{190, -170},
		{-190, 170},
		{540, 180},
		{-540, -180},
	}
	for _, c := range cases {
		if got := wrapYaw(c.in); math.Abs(got-c.want) > 1e-9 {
			t.Fatalf("wrapYaw(%v) = %v, want %v", c.in, got, c.want)
		}
	}
}

func TestProjectGlobePutsYawAtCenter(t *testing.T) {
	const (
		cx = 400
		cy = 300
		r  = 200
	)
	q := projectGlobe(0, 114, 114, cx, cy, r)
	if math.Abs(float64(q.X-cx)) > 0.01 || math.Abs(float64(q.Y-cy)) > 0.01 {
		t.Fatalf("center point = (%v,%v), want (%v,%v)", q.X, q.Y, cx, cy)
	}
	if q.Z < 0.999 {
		t.Fatalf("center depth = %v, want near 1", q.Z)
	}
	back := projectGlobe(0, -66, 114, cx, cy, r)
	if back.Z >= 0 {
		t.Fatalf("opposite longitude depth = %v, want behind the sphere", back.Z)
	}
}

func TestWorldCoastIsUsable(t *testing.T) {
	if len(worldCoast) < 100 {
		t.Fatalf("coast rings = %d, want at least 100", len(worldCoast))
	}
	points := 0
	for _, ring := range worldCoast {
		points += len(ring)
		for _, pt := range ring {
			if pt[0] < -180 || pt[0] > 180 || pt[1] < -90 || pt[1] > 90 {
				t.Fatalf("coast point out of range: %v", pt)
			}
		}
	}
	if points < 3000 {
		t.Fatalf("coast points = %d, want a recognizable world map", points)
	}
}

func TestMapFocusYawPrefersSelection(t *testing.T) {
	clusters := []mapCluster{
		{Place: geo.Place{Key: "jp-tokyo", Lon: 139.7}},
		{Place: geo.Place{Key: "hk", Lon: 114.2}, Current: true},
	}
	if got := mapFocusYaw(clusters, "jp-tokyo"); math.Abs(got-139.7) > 1e-9 {
		t.Fatalf("selected yaw = %v, want 139.7", got)
	}
	if got := mapFocusYaw(clusters, "missing"); math.Abs(got-114.2) > 1e-9 {
		t.Fatalf("fallback yaw = %v, want current node 114.2", got)
	}
	if got := mapFocusYaw(nil, ""); got != mapGlobeDefaultYaw {
		t.Fatalf("empty yaw = %v, want default %v", got, mapGlobeDefaultYaw)
	}
}

func TestMapAndChartRenderAtWindowSizes(t *testing.T) {
	a := testApp(t)
	for i := 0; i < 120; i++ {
		a.History = append(a.History, app.TrafficPoint{Down: int64(i * 1024), Up: int64(i * 128)})
	}
	u := New(a)
	for _, page := range []string{PageMap, PageHome} {
		u.Page = page
		for _, size := range [][2]int{{1000, 660}, {1160, 780}, {1440, 900}} {
			tt := ui.NewTester(u.View, size[0], size[1])
			if len(tt.Texts()) == 0 && page == PageHome {
				t.Fatalf("%s at %dx%d rendered no text", page, size[0], size[1])
			}
		}
	}
}
