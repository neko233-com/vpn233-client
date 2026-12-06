package ui

import (
	"testing"

	"github.com/neko233-com/vpn233-client/internal/app"
)

func TestHasTraffic(t *testing.T) {
	if hasTraffic(nil) {
		t.Fatal("nil history should be empty")
	}
	if hasTraffic([]app.TrafficPoint{{}, {}}) {
		t.Fatal("zero history should be empty")
	}
	if !hasTraffic([]app.TrafficPoint{{Down: 1}}) {
		t.Fatal("nonzero download should be traffic")
	}
	if !hasTraffic([]app.TrafficPoint{{Up: 1}}) {
		t.Fatal("nonzero upload should be traffic")
	}
}
