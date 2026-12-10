package ui

import (
	"fmt"
	"net"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/neko233-com/vpn233-client/internal/core"
)

// sortConnRows applies the table header's sort to the rows. Columns that only
// make sense as text compare as text; traffic compares as bytes.
func sortConnRows(rows []connRow, so *ui.SortOrder) {
	if so == nil || so.Column == "" {
		return
	}
	text := func(r connRow) string {
		c := r.conn
		switch so.Column {
		case "host":
			return strings.ToLower(connectionHost(c))
		case "chain":
			if len(c.Chains) == 0 {
				return "direct"
			}
			return strings.ToLower(strings.Join(c.Chains, " "))
		case "rule":
			return strings.ToLower(c.Rule)
		case "process":
			return strings.ToLower(c.Metadata.Process)
		case "age", "closed":
			if r.closed {
				return r.closedAt.Format(time.RFC3339)
			}
			return c.Start
		}
		return ""
	}
	bytesOf := func(r connRow) int64 { return r.conn.Download + r.conn.Upload }
	sort.SliceStable(rows, func(i, j int) bool {
		var less bool
		if so.Column == "traffic" {
			less = bytesOf(rows[i]) < bytesOf(rows[j])
		} else {
			less = text(rows[i]) < text(rows[j])
		}
		if so.Descending {
			return !less
		}
		return less
	})
}

type connRow struct {
	conn     core.Connection
	closedAt time.Time
	closed   bool
}

func connectionMatches(c core.Connection, q string) bool {
	if q == "" {
		return true
	}
	return strings.Contains(strings.ToLower(c.Metadata.Host), q) ||
		strings.Contains(strings.ToLower(c.Metadata.Process), q) ||
		strings.Contains(strings.ToLower(c.Rule), q) ||
		strings.Contains(strings.ToLower(strings.Join(c.Chains, " ")), q)
}

func (u *UI) connections(c *ui.Context) {
	t := c.Theme()
	a := u.A

	q := strings.ToLower(strings.TrimSpace(u.connQuery))
	active := make([]connRow, 0, len(a.ActiveConnections))
	for _, c := range a.ActiveConnections {
		if connectionMatches(c, q) {
			active = append(active, connRow{conn: c})
		}
	}
	closed := make([]connRow, 0, len(a.ClosedConnections))
	for _, c := range a.ClosedConnections {
		if connectionMatches(c.Connection, q) {
			closed = append(closed, connRow{conn: c.Connection, closedAt: c.ClosedAt, closed: true})
		}
	}
	rows := active
	if u.connTab == 1 {
		rows = closed
	}

	ui.Column(c).Fill().Gap(10).Children(func() {
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			segmented(c, groupFlow, &u.connTab,
				fmt.Sprintf("活跃 %d", len(a.ActiveConnections)),
				fmt.Sprintf("已关闭 %d", len(a.ClosedConnections))).Width(216)
			ui.Spacer(c).Grow(1)
			ui.Icon(c, iconDownload).FontSize(12).TextColor(colorDown(c))
			ui.Text(c, formatSpeed(a.DownSpeed)).FontSize(10).TextColor(t.TextMuted)
			ui.Icon(c, iconUpload).FontSize(12).TextColor(colorUp(c))
			ui.Text(c, formatSpeed(a.UpSpeed)).FontSize(10).TextColor(t.TextMuted)
			ui.TextInput(c, &u.connQuery).Label("过滤连接").Placeholder("过滤主机、进程、规则").Width(220)
			if u.connTab == 0 {
				if actionButton(c, "关闭全部", actDanger).Disabled(len(a.ActiveConnections) == 0).Clicked() {
					a.CloseAllConnections()
				}
			} else if actionButton(c, "清空历史", actDiag).Disabled(len(a.ClosedConnections) == 0).Clicked() {
				a.ClearClosedConnections()
			}
		})

		ui.Column(c).Grow(1).FillHeight().Background(t.Surface).Border(1, t.Border).Radius(10).Padding(6).Children(func() {
			if len(rows) == 0 {
				ui.Column(c).Fill().Center().Gap(5).Children(func() {
					ui.Icon(c, iconLink).FontSize(24).TextColor(groupTone(c, groupFlow).Base)
					switch {
					case u.connTab == 1 && len(a.ClosedConnections) == 0:
						ui.Text(c, "还没有已关闭的连接").FontSize(11).Bold()
					case u.connTab == 1:
						ui.Text(c, "没有匹配的历史连接").FontSize(11).TextColor(t.TextMuted)
					case q != "":
						ui.Text(c, "没有匹配的活跃连接").FontSize(11).TextColor(t.TextMuted)
					case !a.Running:
						ui.Text(c, "暂无连接").FontSize(11).TextColor(t.TextMuted)
					default:
						ui.Text(c, "当前没有活跃连接").FontSize(11).TextColor(t.TextMuted)
					}
				})
				return
			}

			u.connList.Key = func(i int) any {
				if rows[i].closed {
					return "closed:" + rows[i].conn.ID
				}
				return rows[i].conn.ID
			}
			u.connList.RowHeight = 34
			cols := []ui.TableColumn{
				{Title: "主机", ID: "host", Sortable: true},
				{Title: "流量", ID: "traffic", Width: 114, Sortable: true},
				{Title: "链路", ID: "chain", Width: 150, Sortable: true},
				{Title: "规则", ID: "rule", Width: 130, Sortable: true},
				{Title: "进程", ID: "process", Width: 96, Sortable: true},
				{Title: "时长", ID: "age", Width: 68, Sortable: true},
				{Title: "", ID: "close", Width: 78},
			}
			if u.connTab == 1 {
				cols[5] = ui.TableColumn{Title: "关闭", ID: "closed", Width: 68, Sortable: true}
				cols = cols[:6]
			}
			sortConnRows(rows, u.connList.Sort)
			ui.Table(c, &u.connList, cols, len(rows), func(row, col int) {
				item := rows[row]
				conn := item.conn
				switch col {
				case 0:
					ui.Column(c).Gap(0).Children(func() {
						ui.Text(c, connectionHost(conn)).FontSize(11).SingleLine()
						sub := conn.Metadata.Network
						if sub == "" {
							sub = "TCP"
						}
						ui.Text(c, sub).FontSize(8).TextColor(t.TextMuted)
					})
				case 1:
					rate := a.ConnRates[conn.ID]
					ui.Column(c).Gap(0).Children(func() {
						if item.closed {
							ui.Text(c, "↓ "+formatBytes(conn.Download)).FontSize(9).TextColor(colorDown(c))
							ui.Text(c, "↑ "+formatBytes(conn.Upload)).FontSize(8).TextColor(t.TextMuted)
							return
						}
						ui.Text(c, "↓ "+formatSpeed(rate.Down)).FontSize(9).TextColor(colorDown(c))
						ui.Text(c, "↑ "+formatSpeed(rate.Up)+"  /  "+formatBytes(conn.Download)).FontSize(8).TextColor(t.TextMuted)
					})
				case 2:
					chain := "DIRECT"
					chainColor := t.Success
					if len(conn.Chains) > 0 {
						chain = strings.Join(conn.Chains, " → ")
						chainColor = groupTone(c, groupRoute).Base
					}
					ui.Text(c, trim(chain, 30)).FontSize(9).TextColor(chainColor).SingleLine()
				case 3:
					ui.Text(c, trim(conn.Rule, 22)).FontSize(9).TextColor(t.TextMuted).SingleLine()
				case 4:
					ui.Text(c, trim(conn.Metadata.Process, 18)).FontSize(9).TextColor(t.TextMuted).SingleLine()
				case 5:
					if item.closed {
						ui.Text(c, item.closedAt.Format("15:04")).FontSize(9).TextColor(t.TextMuted)
						return
					}
					ui.Text(c, connectionAge(conn.Start)).FontSize(9).TextColor(t.TextMuted)
				case 6:
					if item.closed {
						return
					}
					if actionButton(c, "结束", actDanger).Width(64).Clicked() {
						a.CloseConnection(conn.ID)
					}
				}
			}).Grow(1)
		})
	})
}

func connectionHost(c core.Connection) string {
	if c.Metadata.Host != "" {
		if c.Metadata.DestPort != "" {
			return c.Metadata.Host + ":" + c.Metadata.DestPort
		}
		return c.Metadata.Host
	}
	if c.Metadata.DestIP != "" {
		return net.JoinHostPort(c.Metadata.DestIP, c.Metadata.DestPort)
	}
	return "—"
}
