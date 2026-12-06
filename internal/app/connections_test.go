package app

import (
	"fmt"
	"testing"
	"time"

	"github.com/neko233-com/vpn233-client/internal/core"
)

func TestMergeClosedOnlyIncludesMissing(t *testing.T) {
	prev := map[string]core.Connection{
		"a": {ID: "a", Start: "2026-12-06T10:00:00Z"},
		"b": {ID: "b", Start: "2026-12-06T10:01:00Z"},
		"c": {ID: "c", Start: "2026-12-06T10:02:00Z"},
	}
	now := time.Unix(100, 0)
	closed := mergeClosed(prev, []core.Connection{{ID: "b"}}, now)
	if len(closed) != 2 {
		t.Fatalf("closed = %d, want 2", len(closed))
	}
	if closed[0].Connection.ID != "a" || closed[1].Connection.ID != "c" {
		t.Fatalf("closed order = %q, %q", closed[0].Connection.ID, closed[1].Connection.ID)
	}
	if !closed[0].ClosedAt.Equal(now) {
		t.Fatal("ClosedAt not set")
	}
}

func TestPrependClosedCapsAndKeepsNewest(t *testing.T) {
	existing := make([]ClosedConnection, 0, MaxClosedConnections)
	for i := 0; i < MaxClosedConnections; i++ {
		existing = append(existing, ClosedConnection{Connection: core.Connection{ID: fmt.Sprintf("old-%d", i)}})
	}
	closed := []ClosedConnection{{Connection: core.Connection{ID: "new"}}}
	got := prependClosed(existing, closed)
	if len(got) != MaxClosedConnections {
		t.Fatalf("len = %d, want %d", len(got), MaxClosedConnections)
	}
	if got[0].Connection.ID != "new" {
		t.Fatalf("first = %q, want new", got[0].Connection.ID)
	}
}

func TestPrependClosedDeduplicates(t *testing.T) {
	existing := []ClosedConnection{{Connection: core.Connection{ID: "same"}}}
	got := prependClosed(existing, []ClosedConnection{{Connection: core.Connection{ID: "same"}}})
	if len(got) != 1 {
		t.Fatalf("len = %d, want 1", len(got))
	}
}

func TestArchiveActiveMovesLiveRows(t *testing.T) {
	a := &App{ActiveConnections: []core.Connection{{ID: "live"}}}
	a.archiveActive(time.Unix(1, 0))
	if len(a.ActiveConnections) != 1 {
		t.Fatal("archiveActive must not touch ActiveConnections")
	}
	if len(a.ClosedConnections) != 1 || a.ClosedConnections[0].Connection.ID != "live" {
		t.Fatalf("closed = %+v", a.ClosedConnections)
	}
}
