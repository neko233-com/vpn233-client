package ui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/neko233-com/vpn233-client/internal/app"
)

var logSortOptions = []string{"默认", "级别", "时间正序"}

// sortLogs orders rows in place. Newest first stays the default, the way a
// tail follows the core.
func sortLogs(lines []app.LogEntry, mode string) {
	switch mode {
	case "级别":
		rank := func(level string) int {
			switch levelLabel(level) {
			case "ERROR":
				return 0
			case "WARNING":
				return 1
			case "INFO":
				return 2
			default:
				return 3
			}
		}
		sort.SliceStable(lines, func(i, j int) bool {
			ri, rj := rank(lines[i].Level), rank(lines[j].Level)
			if ri != rj {
				return ri < rj
			}
			return lines[i].Time.After(lines[j].Time)
		})
	case "时间正序":
		sort.SliceStable(lines, func(i, j int) bool { return lines[i].Time.Before(lines[j].Time) })
	}
}

func (u *UI) logs(c *ui.Context) {
	t := c.Theme()
	a := u.A
	if u.logLevel == "" {
		u.logLevel = "ALL"
	}

	q := strings.ToLower(strings.TrimSpace(u.logQuery))
	lines := make([]app.LogEntry, 0, len(a.Logs))
	for _, l := range a.Logs {
		level := levelLabel(l.Level)
		if u.logLevel != "ALL" && level != u.logLevel {
			continue
		}
		if q == "" || strings.Contains(strings.ToLower(l.Message), q) {
			lines = append(lines, l)
		}
	}
	sortLogs(lines, u.logSort)

	ui.Column(c).Fill().Gap(10).Children(func() {
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Select(c, &u.logLevel, []string{"ALL", "INFO", "WARNING", "ERROR", "DEBUG"}).Width(110)
			ui.Select(c, &u.logSort, logSortOptions).Width(104)
			ui.TextInput(c, &u.logQuery).Label("过滤日志").Placeholder("过滤日志内容").Grow(1)
			count := fmt.Sprintf("%d 行", len(lines))
			if len(lines) != len(a.Logs) {
				count = fmt.Sprintf("%d / %d 行", len(lines), len(a.Logs))
			}
			if dropped := a.DroppedLogs(); dropped > 0 {
				count += fmt.Sprintf(" · 丢弃 %d", dropped)
			}
			ui.Text(c, count).FontSize(9).TextColor(t.TextMuted).Width(138).TextAlign(ui.End)
			if actionButton(c, "清空", actDanger).Clicked() {
				a.ClearLogs()
			}
		})
		ui.Column(c).Grow(1).FillHeight().Background(t.Surface).Border(1, t.Border).Radius(10).Clip().Children(func() {
			if len(lines) == 0 {
				ui.Column(c).Fill().Center().Gap(4).Children(func() {
					ui.Icon(c, iconLogs).FontSize(22).TextColor(t.TextMuted)
					msg := "开启 VPN 后这里会滚动日志"
					if !a.Running {
						msg = "尚无日志"
					}
					ui.Text(c, msg).FontSize(11).TextColor(t.TextMuted)
				})
				return
			}
			u.logList.FollowEnd = true
			u.logList.RowHeight = 28
			ui.List(c, &u.logList, len(lines), func(i int) {
				l := lines[i]
				level := levelLabel(l.Level)
				bg := ui.Transparent
				if level == "ERROR" {
					bg = t.Danger.Alpha(0.04)
				} else if level == "WARNING" {
					bg = t.Warning.Alpha(0.035)
				}
				ui.Row(c).FillWidth().Padding(4, 11).Gap(9).AlignItems(ui.Center).Background(bg).
					Cursor(ui.CursorPointer).
					OnClick(func() {
						u.logDetail = l
						u.logDetailOpen = true
					}).Children(func() {
					ui.Text(c, l.Time.Format("01-02 15:04:05")).FontSize(8).TextColor(t.TextMuted).Width(78)
					lt := levelTone(c, level)
					pillS(c, level, lt.Base, lt.Soft, 8).Width(62)
					ui.Text(c, l.Message).FontSize(10).TextColor(t.Text).Grow(1).SingleLine()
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
		return "WARNING"
	case "debug":
		return "DEBUG"
	case "core":
		return "CORE"
	default:
		return "INFO"
	}
}

// levelTone gives each level a chip colour: the two that need attention keep
// the status inks, CORE/DEBUG take group hues, INFO stays blue route ink so a
// tail of normal lines still reads as one calm stream.
func levelTone(c *ui.Context, level string) accentTone {
	t := c.Theme()
	switch level {
	case "ERROR":
		return accentTone{Base: t.Danger, Soft: t.Danger.Alpha(0.14)}
	case "WARNING":
		return accentTone{Base: t.Warning, Soft: t.Warning.Alpha(0.14)}
	case "CORE":
		return groupTone(c, groupDiag)
	case "DEBUG":
		return groupTone(c, groupSystem)
	}
	return groupTone(c, groupRoute)
}
