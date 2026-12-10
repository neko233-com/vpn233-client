package ui

import (
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/neko233-com/vpn233-client/internal/app"
	"github.com/neko233-com/vpn233-client/internal/geo"
)

func testCluster(key, city string, lat, lon float64, best int, nodes int, current bool) mapCluster {
	cl := mapCluster{Place: geo.Place{Key: key, City: city, Lat: lat, Lon: lon}, Best: best, Current: current}
	for i := 0; i < nodes; i++ {
		cl.Nodes = append(cl.Nodes, app.NodeInfo{Name: city})
	}
	return cl
}

func TestSortMapClustersByDelay(t *testing.T) {
	cs := []mapCluster{
		testCluster("slow", "慢", 0, 0, 320, 2, false),
		testCluster("none", "未测", 0, 0, 0, 5, false),
		testCluster("fast", "快", 0, 0, 40, 1, false),
	}
	sortMapClusters(cs, "延迟")
	if cs[0].Place.Key != "fast" || cs[1].Place.Key != "slow" || cs[2].Place.Key != "none" {
		t.Fatalf("delay order = %s/%s/%s", cs[0].Place.Key, cs[1].Place.Key, cs[2].Place.Key)
	}
}

func TestSortMapClustersByNodes(t *testing.T) {
	cs := []mapCluster{
		testCluster("a", "A", 0, 0, 10, 1, false),
		testCluster("b", "B", 0, 0, 10, 6, false),
	}
	sortMapClusters(cs, "节点数")
	if cs[0].Place.Key != "b" {
		t.Fatalf("node count order = %s first", cs[0].Place.Key)
	}
}

func TestSortMapClustersDefaultKeepsCurrentFirst(t *testing.T) {
	cs := []mapCluster{
		testCluster("many", "多", 0, 0, 10, 9, false),
		testCluster("now", "当前", 0, 0, 10, 1, true),
	}
	sortMapClusters(cs, "默认")
	if cs[0].Place.Key != "now" {
		t.Fatalf("current cluster not first: %s", cs[0].Place.Key)
	}
}

func TestMapMarkerAtPicksUnderPointer(t *testing.T) {
	box := ui.Rect{X: 0, Y: 0, W: 600, H: 400}
	// Orthographic centre for lat 0 sits exactly at (cx, cy) when yaw equals
	// the longitude.
	cs := []mapCluster{testCluster("jp", "东京", 0, 30, 60, 3, false)}
	key, ok := mapMarkerAt(cs, 30, box, 300, 200)
	if !ok || key != "jp" {
		t.Fatalf("centre hit = %q %v", key, ok)
	}
	if _, ok := mapMarkerAt(cs, 30, box, 80, 80); ok {
		t.Fatal("empty ocean must not hit a marker")
	}
}

func TestMapMarkerAtIgnoresFarHemisphere(t *testing.T) {
	box := ui.Rect{X: 0, Y: 0, W: 600, H: 400}
	// 200 degrees away from the yaw is on the hidden back of the sphere.
	cs := []mapCluster{testCluster("back", "背面", 0, 200, 60, 1, false)}
	if key, ok := mapMarkerAt(cs, 20, box, 300, 200); ok {
		t.Fatalf("hidden marker picked: %q", key)
	}
}
