package app

import (
	"sort"
	"time"

	"github.com/neko233-com/vpn233-client/internal/core"
)

// MaxClosedConnections bounds the in-memory closed connection history. It is
// deliberately not persisted: a restart starts from the live core snapshot.
const MaxClosedConnections = 300

// ClosedConnection is one connection that disappeared from the core snapshot.
type ClosedConnection struct {
	Connection core.Connection
	ClosedAt   time.Time
}

// mergeClosed returns the previous active connections missing from next. It is
// a pure helper so the diff and cap can be tested without a running core.
func mergeClosed(prev map[string]core.Connection, next []core.Connection, now time.Time) []ClosedConnection {
	if len(prev) == 0 {
		return nil
	}
	live := make(map[string]struct{}, len(next))
	for _, c := range next {
		live[c.ID] = struct{}{}
	}
	closed := make([]ClosedConnection, 0, len(prev))
	for id, c := range prev {
		if _, ok := live[id]; ok {
			continue
		}
		closed = append(closed, ClosedConnection{Connection: c, ClosedAt: now})
	}
	sort.Slice(closed, func(i, j int) bool {
		return closed[i].Connection.Start < closed[j].Connection.Start
	})
	return closed
}

// prependClosed puts newly closed connections in front and keeps the newest
// MaxClosedConnections entries. It never modifies the caller's backing array.
// IDs are deduplicated because a poll and CloseAllConnections can both observe
// the same disappearance in the same second.
func prependClosed(existing, closed []ClosedConnection) []ClosedConnection {
	if len(closed) == 0 {
		return existing
	}
	seen := make(map[string]struct{}, len(existing)+len(closed))
	out := make([]ClosedConnection, 0, MaxClosedConnections)
	for _, c := range closed {
		if _, ok := seen[c.Connection.ID]; ok {
			continue
		}
		seen[c.Connection.ID] = struct{}{}
		out = append(out, c)
		if len(out) == MaxClosedConnections {
			return out
		}
	}
	for _, c := range existing {
		if _, ok := seen[c.Connection.ID]; ok {
			continue
		}
		seen[c.Connection.ID] = struct{}{}
		out = append(out, c)
		if len(out) == MaxClosedConnections {
			break
		}
	}
	return out
}

// archiveActive moves the current live connections into closed history. It is
// called after a full stop or after CloseAllConnections succeeds.
func (a *App) archiveActive(now time.Time) {
	if len(a.ActiveConnections) == 0 {
		return
	}
	closed := make([]ClosedConnection, len(a.ActiveConnections))
	for i, c := range a.ActiveConnections {
		closed[i] = ClosedConnection{Connection: c, ClosedAt: now}
	}
	a.ClosedConnections = prependClosed(a.ClosedConnections, closed)
}

// ClearClosedConnections drops the in-memory closed history.
func (a *App) ClearClosedConnections() {
	a.ClosedConnections = nil
}

// resetLiveState clears everything derived from the current core session. It
// archives the live rows first when the core has just been stopped.
func (a *App) resetLiveState(archive bool) {
	if archive {
		a.archiveActive(time.Now())
	}
	a.UpSpeed = 0
	a.DownSpeed = 0
	a.Connections = 0
	a.NodeDelay = 0
	a.ActiveConnections = nil
	a.ConnRates = map[string]ConnRate{}
	a.connPrev = nil
	a.connPrevAt = time.Time{}
	a.lastUp, a.lastDown, a.lastAt = 0, 0, time.Time{}
	a.History = nil
	a.UpTotal, a.DownTotal = 0, 0
	a.SessionUp, a.SessionDown = 0, 0
	a.PollFailures = 0
	a.CoreError = ""
	a.autoPicked = map[string]bool{}
}
