package ui

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/neko233-com/vpn233-client/internal/core"
)

func (u *UI) rules(c *ui.Context) {
	t := c.Theme()
	a := u.A

	if a.Running {
		if !u.rulesAsked {
			u.rulesAsked = true
			a.RefreshRules()
		}
	} else {
		u.rulesAsked = false
	}

	all := a.Rules
	q := strings.ToLower(strings.TrimSpace(u.ruleQuery))
	var rows []core.Rule
	for _, r := range all {
		if q == "" || strings.Contains(strings.ToLower(r.Type), q) ||
			strings.Contains(strings.ToLower(r.Payload), q) ||
			strings.Contains(strings.ToLower(r.Proxy), q) {
			rows = append(rows, r)
		}
	}

	ui.Column(c).Fill().Gap(12).Children(func() {
		ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Text(c, fmt.Sprintf("%d 条规则", len(all))).FontSize(13).Bold()
			ui.Spacer(c).Grow(1)
			ui.TextInput(c, &u.ruleQuery).Label("搜索规则").Placeholder("搜索类型、域名或策略").Width(260)
			if ui.Button(c, "刷新").Clicked() {
				a.RefreshRules()
			}
		})

		ui.Column(c).Grow(1).FillHeight().Background(t.Surface).Border(1, t.Border).Radius(12).Padding(6).Children(func() {
			if !a.Running {
				ui.Column(c).Fill().Center().Children(func() {
					ui.Text(c, "连接后加载规则").FontSize(12).TextColor(t.TextMuted)
				})
				return
			}
			if len(rows) == 0 {
				ui.Column(c).Fill().Center().Children(func() {
					ui.Text(c, "没有匹配的规则").FontSize(12).TextColor(t.TextMuted)
				})
				return
			}
			u.ruleList.Key = func(i int) any { return rows[i].Type + "|" + rows[i].Payload + "|" + rows[i].Proxy }
			cols := []ui.TableColumn{
				{Title: "类型", ID: "type", Width: 150},
				{Title: "匹配", ID: "payload"},
				{Title: "策略", ID: "proxy", Width: 220},
			}
			ui.Table(c, &u.ruleList, cols, len(rows), func(row, col int) {
				r := rows[row]
				var text string
				color := t.Text
				switch col {
				case 0:
					text, color = r.Type, t.TextMuted
				case 1:
					text = r.Payload
				case 2:
					text = r.Proxy
				}
				ui.Text(c, text).FontSize(11).TextColor(color).SingleLine()
			}).Grow(1)
		})
	})
}
