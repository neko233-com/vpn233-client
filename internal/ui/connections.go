package ui

import (
	"fmt"
	"net"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/neko233-com/vpn233-client/internal/core"
)

func (u *UI) connections(c *ui.Context) {
	t := c.Theme()
	a := u.A

	q := strings.ToLower(strings.TrimSpace(u.connQuery))
	rows := make([]core.Connection, 0, len(a.ActiveConnections))
	for _, c := range a.ActiveConnections {
		if q == "" ||
			strings.Contains(strings.ToLower(c.Metadata.Host), q) ||
			strings.Contains(strings.ToLower(c.Metadata.Process), q) ||
			strings.Contains(strings.ToLower(c.Rule), q) ||
			strings.Contains(strings.ToLower(strings.Join(c.Chains, " ")), q) {
			rows = append(rows, c)
		}
	}

	ui.Column(c).Fill().Gap(10).Children(func() {
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			ui.Segmented(c, &u.connTab, fmt.Sprintf("活跃 %d", len(a.ActiveConnections)), "已关闭").Width(180)
			ui.Spacer(c).Grow(1)
			ui.Icon(c, iconDownload).FontSize(12).TextColor(t.Accent)
			ui.Text(c, formatSpeed(a.DownSpeed)).FontSize(10).TextColor(t.TextMuted)
			ui.Icon(c, iconUpload).FontSize(12).TextColor(t.Warning)
			ui.Text(c, formatSpeed(a.UpSpeed)).FontSize(10).TextColor(t.TextMuted)
			ui.TextInput(c, &u.connQuery).Label("过滤连接").Placeholder("过滤主机、进程、规则").Width(220)
			if ui.PrimaryButton(c, "关闭全部").Disabled(len(a.ActiveConnections) == 0).Clicked() {
				a.CloseAllConnections()
			}
		})

		ui.Column(c).Grow(1).FillHeight().Background(t.Surface).Border(1, t.Border).Radius(10).Padding(6).Children(func() {
			if u.connTab == 1 {
				ui.Column(c).Fill().Center().Gap(4).Children(func() {
					ui.Text(c, "已关闭的连接暂不保留").FontSize(11).TextColor(t.TextMuted)
					ui.Text(c, "关闭后的连接会从活跃列表消失").FontSize(9).TextColor(t.TextMuted)
				})
				return
			}
			if !a.Running {
				ui.Column(c).Fill().Center().Children(func() {
					ui.Text(c, "连接后这里会列出实时连接").FontSize(11).TextColor(t.TextMuted)
				})
				return
			}
			if len(rows) == 0 {
				ui.Column(c).Fill().Center().Children(func() {
					ui.Text(c, "没有匹配的连接").FontSize(11).TextColor(t.TextMuted)
				})
				return
			}
			u.connList.Key = func(i int) any { return rows[i].ID }
			u.connList.RowHeight = 34
			cols := []ui.TableColumn{
				{Title: "主机", ID: "host"},
				{Title: "流量", ID: "traffic", Width: 114},
				{Title: "链路", ID: "chain", Width: 150},
				{Title: "规则", ID: "rule", Width: 130},
				{Title: "进程", ID: "process", Width: 96},
				{Title: "时长", ID: "age", Width: 68},
				{Title: "", ID: "close", Width: 40},
			}
			ui.Table(c, &u.connList, cols, len(rows), func(row, col int) {
				conn := rows[row]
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
						ui.Text(c, "↓ "+formatSpeed(rate.Down)).FontSize(9).TextColor(t.Accent)
						ui.Text(c, "↑ "+formatSpeed(rate.Up)+"  /  "+formatBytes(conn.Download)).FontSize(8).TextColor(t.TextMuted)
					})
				case 2:
					chain := "DIRECT"
					if len(conn.Chains) > 0 {
						chain = strings.Join(conn.Chains, " → ")
					}
					ui.Text(c, trim(chain, 30)).FontSize(9).TextColor(t.TextMuted).SingleLine()
				case 3:
					ui.Text(c, trim(conn.Rule, 22)).FontSize(9).TextColor(t.TextMuted).SingleLine()
				case 4:
					ui.Text(c, trim(conn.Metadata.Process, 18)).FontSize(9).TextColor(t.TextMuted).SingleLine()
				case 5:
					ui.Text(c, connectionAge(conn.Start)).FontSize(9).TextColor(t.TextMuted)
				case 6:
					if ui.Button(c, "×").Width(28).Clicked() {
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
