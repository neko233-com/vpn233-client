package ui

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo/ui"
)

type groupView struct {
	Name string
	Type string
	Now  string
	All  []string
}

func (u *UI) proxies(c *ui.Context) {
	t := c.Theme()
	a := u.A

	if len(a.Groups) == 0 {
		ui.Column(c).Fill().Center().Gap(8).Children(func() {
			ui.Icon(c, iconNodes).FontSize(40).TextColor(t.TextMuted)
			ui.Text(c, "还没有策略组").FontSize(16).Bold()
			ui.Text(c, a.LastError).FontSize(11).TextColor(t.TextMuted)
			if a.LastError == "" {
				ui.Text(c, "连接后，订阅里的节点和策略组会出现在这里").FontSize(11).TextColor(t.TextMuted)
			}
		})
		return
	}

	if u.Group == "" {
		u.Group = a.PrimaryGroup
		if u.Group == "" {
			u.Group = a.Groups[0].Name
		}
	}
	var group *groupView
	for i := range a.Groups {
		if a.Groups[i].Name == u.Group {
			g := a.Groups[i]
			group = &groupView{g.Name, g.Type, g.Now, g.All}
			break
		}
	}
	if group == nil {
		u.Group = a.Groups[0].Name
		g := a.Groups[0]
		group = &groupView{g.Name, g.Type, g.Now, g.All}
	}

	ui.Row(c).Fill().Gap(14).Children(func() {
		ui.Column(c).Width(242).FillHeight().Background(t.Surface).Border(1, t.Border).Radius(12).Padding(12).Gap(8).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
				ui.Text(c, "策略组").FontSize(13).Bold()
				ui.Spacer(c).Grow(1)
				ui.Text(c, fmt.Sprintf("%d", len(a.Groups))).FontSize(10).TextColor(t.TextMuted)
			})
			ui.Scroll(c).Grow(1).Children(func() {
				ui.Column(c).Gap(3).FillWidth().Children(func() {
					for _, g := range a.Groups {
						g := g
						bg := ui.Transparent
						if g.Name == u.Group {
							bg = t.Accent.Alpha(0.16)
						}
						row := ui.Column(c.Key("group-"+g.Name)).FillWidth().Padding(8, 10).Radius(8).Background(bg).Gap(2).Children(func() {
							ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
								ui.Text(c, g.Name).FontSize(12).Bold().SingleLine()
								ui.Spacer(c).Grow(1)
								if g.Name == u.Group {
									ui.Icon(c, iconCheck).FontSize(12).TextColor(t.Accent)
								}
							})
							ui.Text(c, groupType(g.Type)+" · "+firstNonEmpty(g.Now, "未选择")).FontSize(10).TextColor(t.TextMuted).SingleLine()
						})
						if row.Clicked() {
							u.Group = g.Name
							u.nodeIndex = -1
						}
					}
				})
			})
		})

		ui.Column(c).Grow(1).FillHeight().Background(t.Surface).Border(1, t.Border).Radius(12).Padding(14).Gap(10).Children(func() {
			ui.Row(c).FillWidth().Gap(10).AlignItems(ui.Center).Children(func() {
				ui.Column(c).Gap(1).Children(func() {
					ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
						ui.Text(c, group.Name).FontSize(15).Bold()
						pill(c, groupType(group.Type), t.TextMuted, t.SurfaceHover)
					})
					ui.Text(c, fmt.Sprintf("%d 个节点 · 当前 %s", len(group.All), firstNonEmpty(group.Now, "未选择"))).
						FontSize(10).TextColor(t.TextMuted)
				})
				ui.Spacer(c).Grow(1)
				ui.TextInput(c, &u.nodeQuery).Label("搜索节点").Placeholder("搜索节点").Width(170)
				if ui.Button(c, "测速").Clicked() {
					a.TestGroup(group.Name)
				}
			})
			ui.Divider(c)

			names := make([]string, 0, len(group.All))
			q := strings.ToLower(strings.TrimSpace(u.nodeQuery))
			for _, n := range group.All {
				if q == "" || strings.Contains(strings.ToLower(n), q) {
					names = append(names, n)
				}
			}
			u.nodeIndex = -1
			for i, n := range names {
				if n == group.Now {
					u.nodeIndex = i
					break
				}
			}
			if a.Running && !u.tested[group.Name] && len(names) > 0 {
				u.tested[group.Name] = true
				a.TestGroup(group.Name)
			}
			u.nodeList.Key = func(i int) any { return names[i] }
			ui.List(c, &u.nodeList, len(names), func(i int) {
				name := names[i]
				delay := a.Delays[name]
				bg := ui.Transparent
				if i == u.nodeIndex {
					bg = t.Accent.Alpha(0.14)
				}
				row := ui.Row(c).FillWidth().Padding(7, 9).Radius(8).Gap(10).AlignItems(ui.Center).Background(bg).Children(func() {
					dot(c, delayColor(c, delay), 8)
					ui.Text(c, name).FontSize(12).Grow(1).SingleLine()
					if name == group.Now {
						pill(c, "当前", t.AccentText, t.Accent)
					}
					ui.Text(c, delayText(delay)).FontSize(11).TextColor(delayColor(c, delay)).Width(62).TextAlign(ui.End)
				})
				if row.Clicked() {
					a.SelectNode(group.Name, name)
				}
			}).Grow(1)
			if len(names) == 0 {
				ui.Text(c, "没有匹配的节点").FontSize(11).TextColor(t.TextMuted)
			}
		})
	})
}

func groupType(t string) string {
	switch t {
	case "Selector":
		return "手动"
	case "URLTest":
		return "自动"
	case "Fallback":
		return "故障转移"
	case "LoadBalance":
		return "负载均衡"
	case "Relay":
		return "链式"
	case "Direct":
		return "直连"
	case "Reject":
		return "拒绝"
	default:
		return t
	}
}
