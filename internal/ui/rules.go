package ui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/neko233-com/vpn233-client/internal/core"
)

var ruleSortOptions = []string{"默认", "类型", "策略", "域名"}

// proxyPill tags a rule's target. DIRECT and REJECT are outcomes with their
// own status ink; a named policy group takes the policy hue, so a rule list
// can be scanned for "how does this get out" by colour alone.
func proxyPill(c *ui.Context, name string) ui.Element {
	t := c.Theme()
	switch strings.ToUpper(name) {
	case "DIRECT":
		return pill(c, name, t.Success, t.Success.Alpha(0.12))
	case "REJECT", "REJECT-DROP":
		return pill(c, name, t.Danger, t.Danger.Alpha(0.12))
	case "—":
		return pill(c, name, t.TextMuted, t.SurfaceHover)
	}
	return tag(c, name, groupTone(c, groupPolicy))
}

// sortRules orders rows in place by the toolbar choice. "默认" keeps the
// subscription's own order, which is the order the core matches them in.
func sortRules(rows []core.Rule, mode string) {
	switch mode {
	case "类型":
		sort.SliceStable(rows, func(i, j int) bool {
			if rows[i].Type != rows[j].Type {
				return rows[i].Type < rows[j].Type
			}
			return rows[i].Payload < rows[j].Payload
		})
	case "策略":
		sort.SliceStable(rows, func(i, j int) bool {
			if rows[i].Proxy != rows[j].Proxy {
				return rows[i].Proxy < rows[j].Proxy
			}
			return rows[i].Payload < rows[j].Payload
		})
	case "域名":
		sort.SliceStable(rows, func(i, j int) bool {
			if rows[i].Payload != rows[j].Payload {
				return rows[i].Payload < rows[j].Payload
			}
			return rows[i].Type < rows[j].Type
		})
	}
}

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
	sortRules(rows, u.ruleSort)

	ui.Column(c).Fill().Gap(10).Children(func() {
		ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
			ui.TextInput(c, &u.ruleQuery).Label("过滤规则").Placeholder("过滤类型、域名或策略").Grow(1)
			ui.Select(c, &u.ruleSort, ruleSortOptions).Width(96)
			ui.Text(c, fmt.Sprintf("%d / %d", len(rows), len(all))).FontSize(9).TextColor(t.TextMuted).Width(64).TextAlign(ui.End)
			if actionButton(c, "刷新", actPolicy).Clicked() {
				a.RefreshRules()
			}
		})

		ui.Column(c).Grow(1).FillHeight().Background(t.Surface).Border(1, t.Border).Radius(10).Clip().Children(func() {
			if !a.Running {
				ui.Column(c).Fill().Center().Children(func() {
					ui.Text(c, "订阅载入后加载规则").FontSize(11).TextColor(t.TextMuted)
				})
				return
			}
			if len(rows) == 0 {
				ui.Column(c).Fill().Center().Children(func() {
					ui.Text(c, "没有匹配的规则").FontSize(11).TextColor(t.TextMuted)
				})
				return
			}
			u.ruleList.RowHeight = 36
			u.ruleList.Key = func(i int) any { return fmt.Sprintf("%d|%s|%s|%s", i, rows[i].Type, rows[i].Payload, rows[i].Proxy) }
			ui.List(c, &u.ruleList, len(rows), func(i int) {
				r := rows[i]
				ui.Row(c).FillWidth().Padding(4, 12).Gap(10).AlignItems(ui.Center).Children(func() {
					ui.Text(c, fmt.Sprintf("%d", i+1)).FontSize(9).TextColor(t.TextMuted).Width(28).TextAlign(ui.End)
					ui.Text(c, firstNonEmpty(r.Payload, "—")).FontSize(11).TextColor(t.Text).Grow(1).SingleLine()
					ui.Text(c, r.Type).FontSize(9).TextColor(t.TextMuted).Width(112).SingleLine()
					proxyPill(c, firstNonEmpty(r.Proxy, "—"))
				})
			}).Grow(1)
		})
	})
}
