package ui

import (
	"fmt"
	"sort"
	"strings"

	"github.com/egoist/mygo/ui"
	"github.com/neko233-com/vpn233-client/internal/geo"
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
			ui.Icon(c, iconNodes).FontSize(42).TextColor(groupTone(c, groupRoute).Base)
			ui.Text(c, "还没有策略组").FontSize(18).Bold()
			ui.Text(c, a.LastError).FontSize(13).TextColor(t.TextMuted)
			if a.LastError == "" {
				if !a.Running {
					ui.Text(c, "暂无节点").FontSize(13).TextColor(t.TextMuted)
				} else {
					ui.Text(c, "正在读取节点").FontSize(13).TextColor(t.TextMuted)
				}
			}
			if ui.PrimaryButton(c, "去添加订阅").Clicked() {
				u.Page = PageProfiles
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

	names := make([]string, 0, len(group.All))
	q := strings.ToLower(strings.TrimSpace(u.nodeQuery))
	for _, n := range group.All {
		// Built-in DIRECT/REJECT targets are not selectable proxies; keep them
		// out of the node cards like Clash Verge does.
		if isBuiltinTarget(n) {
			continue
		}
		if q == "" || strings.Contains(strings.ToLower(n), q) {
			names = append(names, n)
		}
	}
	sortNodeNames(names, u.nodeSort, a.Delays)
	if a.Running && !u.tested[group.Name] && len(names) > 0 {
		u.tested[group.Name] = true
		a.TestGroup(group.Name)
	}

	ui.Row(c).Fill().Gap(12).Children(func() {
		ui.Column(c).Width(224).FillHeight().Background(t.Surface).Border(1, t.Border).Radius(10).Padding(10).Gap(6).Children(func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Padding(2, 4).Children(func() {
				ui.Icon(c, iconNodes).FontSize(14).TextColor(groupTone(c, groupRoute).Base)
				ui.Text(c, "策略组").FontSize(14).Bold()
				ui.Spacer(c).Grow(1)
				pill(c, fmt.Sprintf("%d", len(a.Groups)), t.TextMuted, t.SurfaceHover)
			})
			ui.Scroll(c).Grow(1).Children(func() {
				ui.Column(c).Gap(2).FillWidth().Children(func() {
					for _, g := range a.Groups {
						g := g
						active := g.Name == u.Group
						kind := kindTone(c, g.Type)
						accent := blueInk(c)
						bg := ui.Transparent
						bar := ui.Transparent
						if active {
							bg = accent.Soft
							bar = accent.Base
						}
						row := ui.Row(c.Key("group-"+g.Name)).FillWidth().Padding(1, 0).Radius(7).Background(bg).Gap(0).Children(func() {
							ui.Column(c).Width(2).Height(26).Radius(1).Background(bar)
							ui.Column(c).Grow(1).Padding(6, 6).Gap(2).Children(func() {
								ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
									ui.Icon(c, groupIcon(g.Type)).FontSize(14).TextColor(kind.Base)
									ui.Text(c, g.Name).FontSize(13).Bold().SingleLine().Grow(1)
									pill(c, fmt.Sprintf("%d", len(g.All)), t.TextMuted, t.SurfaceHover)
								})
								ui.Text(c, groupType(g.Type)+" · "+firstNonEmpty(g.Now, "未选择")).FontSize(10).TextColor(t.TextMuted).SingleLine()
							})
						})
						if !active && row.Hovered() {
							row.Background(t.SurfaceHover)
						}
						if row.Clicked() {
							u.Group = g.Name
							u.nodeIndex = -1
						}
					}
				})
			})
		})

		ui.Column(c).Grow(1).FillHeight().Background(t.Surface).Border(1, t.Border).Radius(10).Padding(12).Gap(9).Children(func() {
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
				ui.Column(c).Gap(1).Children(func() {
					ui.Row(c).Gap(7).AlignItems(ui.Center).Children(func() {
						ui.Text(c, group.Name).FontSize(16).Bold()
						tag(c, groupType(group.Type), kindTone(c, group.Type))
					})
					ui.Text(c, fmt.Sprintf("%d 个节点 · 当前 %s", len(names), firstNonEmpty(group.Now, "未选择"))).
						FontSize(11).TextColor(t.TextMuted).SingleLine()
				})
				ui.Spacer(c).Grow(1)
				if actionButton(c, "测速全部", actRoute).Clicked() {
					a.TestAll()
				}
				if actionButton(c, "测速本组", actFlow).Clicked() {
					a.TestGroup(group.Name)
				}
			})
			ui.Divider(c)
			ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
				ui.TextInput(c, &u.nodeQuery).Label("搜索节点").Placeholder("搜索节点").Grow(1)
				ui.Select(c, &u.nodeSort, nodeSortOptions).Width(92)
				ui.Text(c, fmt.Sprintf("%d 个", len(names))).FontSize(11).TextColor(t.TextMuted).SingleLine()
			})
			if len(names) == 0 {
				ui.Column(c).Fill().Center().Children(func() {
					ui.Text(c, "没有匹配的节点").FontSize(13).TextColor(t.TextMuted)
				})
				return
			}
			ui.Scroll(c).Grow(1).Children(func() {
				ui.Column(c).FillWidth().Gap(8).Children(func() {
					for _, name := range names {
						delay := a.Delays[name]
						current := name == group.Now
						stateColor, stateBg := delayTone(c, delay)
						bg := t.SurfaceHover.Alpha(0.35)
						border := t.Border
						if current {
							bg = groupTone(c, groupRoute).Soft.Alpha(0.6)
							border = groupTone(c, groupRoute).Base.Alpha(0.45)
						}
						card := ui.Row(c.Key("node-"+group.Name+"-"+name)).FillWidth().Height(72).Background(bg).Border(1, border).Radius(9).Clip().Children(func() {
							rail(c, stateColor)
							ui.Column(c).Grow(1).Padding(9, 12).Gap(4).Children(func() {
								ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
									ui.Text(c, name).FontSize(14).Bold().SingleLine().Grow(1)
									if current {
										routeTone := groupTone(c, groupRoute)
										pill(c, "当前", routeTone.On, routeTone.Base)
									}
									pill(c, delayText(delay), stateColor, stateBg)
								})
								ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
									typ := "Proxy"
									udp := false
									if p, ok := a.Proxies[name]; ok {
										if p.Type != "" {
											typ = p.Type
										}
										udp = p.UDP
									}
									tag(c, protoLabel(typ), protocolTone(c, typ))
									if udp {
										pill(c, "UDP", t.Success, t.Success.Alpha(0.12))
									}
									ui.Spacer(c).Grow(1)
									ui.Icon(c, iconSignal).FontSize(11).TextColor(stateColor)
								})
							})
						})
						if card.Clicked() {
							a.SelectNode(group.Name, name)
						}
					}
				})
			})
		})
	})
}

// isBuiltinTarget reports whether name is a core built-in target rather than a
// selectable proxy. These are listed by GLOBAL but are not node cards.
func isBuiltinTarget(name string) bool {
	switch strings.ToUpper(name) {
	case "DIRECT", "REJECT", "REJECT-DROP", "PASS", "COMPATIBLE":
		return true
	}
	return false
}

// nodeSortOptions are the orders the node list offers. Delay sorts put
// untested nodes last so a fresh subscription shows real numbers first.
var nodeSortOptions = []string{"默认", "延迟", "名称", "地区"}

func sortNodeNames(names []string, mode string, delays map[string]int) {
	switch mode {
	case "延迟":
		sort.SliceStable(names, func(i, j int) bool {
			di, dj := delays[names[i]], delays[names[j]]
			switch {
			case di <= 0 && dj <= 0:
				return strings.ToLower(names[i]) < strings.ToLower(names[j])
			case di <= 0:
				return false
			case dj <= 0:
				return true
			case di == dj:
				return strings.ToLower(names[i]) < strings.ToLower(names[j])
			default:
				return di < dj
			}
		})
	case "名称":
		sort.SliceStable(names, func(i, j int) bool {
			return strings.ToLower(names[i]) < strings.ToLower(names[j])
		})
	case "地区":
		sort.SliceStable(names, func(i, j int) bool {
			ki, kj := regionKey(names[i]), regionKey(names[j])
			if ki != kj {
				return ki < kj
			}
			return strings.ToLower(names[i]) < strings.ToLower(names[j])
		})
	}
}

// regionKey sorts a node under its country and city. Names the gazetteer
// cannot place go last instead of scattering the list.
func regionKey(name string) string {
	if p, ok := geo.Locate(name); ok {
		return p.Code + "|" + p.City + "|" + name
	}
	return "zz|" + strings.ToLower(name)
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

func protoLabel(t string) string {
	switch strings.ToLower(t) {
	case "socks5":
		return "SOCKS5"
	case "shadowsocks", "ss":
		return "SS"
	case "vmess":
		return "VMess"
	case "vless":
		return "VLESS"
	case "trojan":
		return "Trojan"
	case "hysteria":
		return "Hysteria"
	case "hysteria2":
		return "Hysteria2"
	case "tuic":
		return "TUIC"
	case "http":
		return "HTTP"
	case "direct":
		return "DIRECT"
	case "reject":
		return "REJECT"
	default:
		return strings.ToUpper(t)
	}
}

func groupIcon(t string) *ui.SVG {
	switch t {
	case "URLTest", "Fallback":
		return iconRefresh
	case "LoadBalance":
		return iconSignal
	case "Direct":
		return iconBolt
	case "Reject":
		return iconClose
	default:
		return iconNodes
	}
}
