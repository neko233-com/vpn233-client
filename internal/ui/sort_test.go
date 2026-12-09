package ui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/neko233-com/vpn233-client/internal/app"
	"github.com/neko233-com/vpn233-client/internal/core"
)

func TestSortRulesByTypeThenPayload(t *testing.T) {
	rows := []core.Rule{
		{Type: "DOMAIN", Payload: "b.com", Proxy: "DIRECT"},
		{Type: "DOMAIN-SUFFIX", Payload: "a.com", Proxy: "PROXY"},
		{Type: "DOMAIN", Payload: "a.com", Proxy: "PROXY"},
	}
	sortRules(rows, "类型")
	if rows[0].Type != "DOMAIN" || rows[0].Payload != "a.com" || rows[2].Type != "DOMAIN-SUFFIX" {
		t.Fatalf("type order = %+v", rows)
	}
}

func TestSortRulesByProxy(t *testing.T) {
	rows := []core.Rule{{Proxy: "PROXY"}, {Proxy: "DIRECT"}, {Proxy: "REJECT"}}
	sortRules(rows, "策略")
	if rows[0].Proxy != "DIRECT" || rows[2].Proxy != "REJECT" {
		t.Fatalf("proxy order = %+v", rows)
	}
}

func TestSortLogsByLevelPutsErrorsFirst(t *testing.T) {
	now := time.Now()
	lines := []app.LogEntry{
		{Level: "info", Time: now.Add(-2 * time.Second)},
		{Level: "error", Time: now.Add(-3 * time.Second)},
		{Level: "warning", Time: now.Add(-time.Second)},
	}
	sortLogs(lines, "级别")
	if levelLabel(lines[0].Level) != "ERROR" || levelLabel(lines[2].Level) != "INFO" {
		t.Fatalf("level order = %+v", lines)
	}
}

func TestSortLogsTimeAscending(t *testing.T) {
	now := time.Now()
	lines := []app.LogEntry{{Time: now}, {Time: now.Add(-3 * time.Second)}}
	sortLogs(lines, "时间正序")
	if !lines[0].Time.Before(lines[1].Time) {
		t.Fatalf("time order = %+v", lines)
	}
}

func TestSortConnRowsByTrafficDescending(t *testing.T) {
	rows := []connRow{
		{conn: core.Connection{Download: 10}},
		{conn: core.Connection{Download: 900}},
		{conn: core.Connection{Download: 100}},
	}
	sortConnRows(rows, &ui.SortOrder{Column: "traffic", Descending: true})
	if rows[0].conn.Download != 900 || rows[2].conn.Download != 10 {
		t.Fatalf("traffic order = %+v", rows)
	}
}
