package ui

import (
	"testing"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/neko233-com/vpn233-client/internal/app"
	"github.com/neko233-com/vpn233-client/internal/core"
)

func coreConnection(id, host string) core.Connection {
	return core.Connection{ID: id, Metadata: core.ConnectionMeta{Host: host}}
}

func testApp(t *testing.T) *app.App {
	t.Helper()
	a, err := app.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return a
}

func TestLogRowOpensDetail(t *testing.T) {
	a := testApp(t)
	a.Logs = []app.LogEntry{{
		Time:    time.Unix(10, 0),
		Level:   "WARNING",
		Message: "a very long core log line that must open the detail modal",
	}}
	u := New(a)
	u.Page = PageLogs
	tt := ui.NewTester(u.View, 1000, 660)

	if err := tt.Click("a very long core log line that must open the detail modal"); err != nil {
		t.Fatalf("click: %v (texts=%q)", err, tt.Texts())
	}
	if !u.logDetailOpen {
		t.Fatalf("log detail did not open (texts=%q)", tt.Texts())
	}
	if !tt.HasText("复制") {
		t.Fatalf("modal actions missing (texts=%q)", tt.Texts())
	}
}

func TestClosedConnectionsTabRendersRows(t *testing.T) {
	a := testApp(t)
	a.ClosedConnections = []app.ClosedConnection{{
		Connection: coreConnection("closed-1", "old.example.com"),
		ClosedAt:   time.Unix(20, 0),
	}}
	u := New(a)
	u.Page = PageConnections
	tt := ui.NewTester(u.View, 1000, 660)

	if err := tt.Click("已关闭 1"); err != nil {
		t.Fatalf("click tab: %v (texts=%q)", err, tt.Texts())
	}
	if !tt.HasText("old.example.com") {
		t.Fatalf("closed row missing (texts=%q)", tt.Texts())
	}
	if tt.HasText("已关闭的连接暂不保留") {
		t.Fatal("placeholder copy still rendered")
	}
}
