package ui

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/neko233-com/vpn233-client/internal/app"
)

func (u *UI) logs(c *ui.Context) {
	t := c.Theme()
	a := u.A

	q := strings.ToLower(strings.TrimSpace(u.logQuery))
	lines := make([]app.LogEntry, 0, len(a.Logs))
	for _, l := range a.Logs {
		if q == "" || strings.Contains(strings.ToLower(l.Message), q) {
			lines = append(lines, l)
		}
	}

	ui.Column(c).Fill().Gap(12).Children(func() {
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Text(c, fmt.Sprintf("%d 行", len(a.Logs))).FontSize(13).Bold()
			ui.Spacer(c).Grow(1)
			ui.TextInput(c, &u.logQuery).Label("筛选日志").Placeholder("筛选日志").Width(220)
			if ui.Button(c, "清空").Clicked() {
				a.ClearLogs()
			}
		})
		ui.Column(c).Grow(1).FillHeight().Background(t.Surface).Border(1, t.Border).Radius(12).Padding(8).Children(func() {
			if len(lines) == 0 {
				ui.Column(c).Fill().Center().Children(func() {
					msg := "连接后这里会滚动内核日志"
					if !a.Running {
						msg = "未连接"
					}
					ui.Text(c, msg).FontSize(12).TextColor(t.TextMuted)
				})
				return
			}
			u.logList.FollowEnd = true
			ui.List(c, &u.logList, len(lines), func(i int) {
				l := lines[i]
				ui.Row(c).FillWidth().Padding(3, 8).Gap(10).AlignItems(ui.Center).Children(func() {
					ui.Text(c, l.Time.Format("15:04:05")).FontSize(10).TextColor(t.TextMuted).Width(64)
					ui.Text(c, levelLabel(l.Level)).FontSize(10).TextColor(levelColor(c, l.Level)).Width(62)
					ui.Text(c, l.Message).FontSize(11).TextColor(t.Text).Grow(1)
				})
			}).Grow(1)
		})
	})
}

func levelLabel(l string) string {
	switch strings.ToLower(l) {
	case "error":
		return "ERROR"
	case "warning", "warn":
		return "WARN"
	case "debug":
		return "DEBUG"
	case "core":
		return "CORE"
	default:
		return "INFO"
	}
}

func levelColor(c *ui.Context, l string) ui.Color {
	t := c.Theme()
	switch strings.ToLower(l) {
	case "error":
		return t.Danger
	case "warning", "warn":
		return t.Warning
	case "debug":
		return t.TextMuted
	default:
		return t.Text
	}
}
