// Package ui draws VPN233's native interface.
package ui

import (
	"fmt"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/neko233-com/vpn233-client/internal/app"
)

// Pages of the sidebar.
const (
	PageHome     = "home"
	PageProxies  = "proxies"
	PageProfiles = "profiles"
	PageRules    = "rules"
	PageLogs     = "logs"
	PageSettings = "settings"
)

// UI is the view state that lives between frames: the page, filters,
// list positions and dialogs. It is only touched on the main thread.
type UI struct {
	A *app.App

	Page  string
	Group string

	nodeList  ui.ListState
	ruleList  ui.ListState
	logList   ui.ListState
	nodeIndex int
	nodeQuery string

	ruleQuery string
	logQuery  string

	addOpen  bool
	addName  string
	addURL   string
	addError string

	delOpen bool
	delID   string

	portValue  float64
	toastSeq   int
	tested     map[string]bool
	rulesAsked bool

	win *mygo.Window
}

// New makes the view for a.
func New(a *app.App) *UI {
	return &UI{A: a, Page: PageHome, nodeIndex: -1, tested: map[string]bool{}}
}

// Attach remembers the window for dialogs.
func (u *UI) Attach(w *mygo.Window) { u.win = w }

// View builds the whole window.
func (u *UI) View(c *ui.Context) {
	c.SetTheme(theme(c))
	t := c.Theme()
	c.Root().Background(t.Background)

	if u.A.ToastSeq != u.toastSeq {
		u.toastSeq = u.A.ToastSeq
		if u.A.Toast != "" {
			c.Toast(u.A.Toast)
		}
	}

	ui.Row(c).Fill().Children(func() {
		u.sidebar(c)
		ui.Column(c).Grow(1).FillHeight().Children(func() {
			u.header(c)
			switch u.Page {
			case PageProxies, PageRules, PageLogs:
				ui.Column(c).Grow(1).FillHeight().Padding(24, 28).Children(func() {
					switch u.Page {
					case PageProxies:
						u.proxies(c)
					case PageRules:
						u.rules(c)
					case PageLogs:
						u.logs(c)
					}
				})
			default:
				ui.Scroll(c).Grow(1).Children(func() {
					ui.Column(c).Padding(24, 28).Gap(16).FillWidth().Children(func() {
						switch u.Page {
						case PageHome:
							u.dashboard(c)
						case PageProfiles:
							u.profiles(c)
						case PageSettings:
							u.settings(c)
						}
					})
				})
			}
		})
	})
	u.dialogs(c)
}

func (u *UI) sidebar(c *ui.Context) {
	t := c.Theme()
	ui.Column(c).Width(228).FillHeight().Background(t.Surface).Padding(14, 12).Gap(10).Children(func() {
		ui.Row(c).Padding(4, 6).Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Column(c).Size(30, 30).Radius(9).Background(t.Accent).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				ui.Icon(c, iconBolt).FontSize(18).TextColor(t.AccentText)
			})
			ui.Column(c).Gap(0).Children(func() {
				ui.Text(c, "VPN233").FontSize(16).Bold()
				ui.Text(c, "MIHOMO CLIENT").FontSize(8).TextColor(t.TextMuted).LetterSpacing(1.2)
			})
		})
		ui.Divider(c)
		ui.Sidebar(c, &u.Page, func() {
			ui.SidebarSection(c, "控制台", nil, func() {
				ui.SidebarItem(c, PageHome, iconHome, "首页")
				ui.SidebarItem(c, PageProxies, iconNodes, "节点")
				ui.SidebarItem(c, PageProfiles, iconLayers, "订阅")
			})
			ui.SidebarSection(c, "观察", nil, func() {
				ui.SidebarItem(c, PageRules, iconRules, "规则")
				ui.SidebarItem(c, PageLogs, iconLogs, "日志")
			})
			ui.SidebarItem(c, PageSettings, iconGear, "设置")
		}).Grow(1)

		ui.Divider(c)
		ui.Column(c).FillWidth().Background(t.SurfaceHover).Radius(10).Padding(10).Gap(6).Children(func() {
			ui.Row(c).Gap(7).AlignItems(ui.Center).Children(func() {
				state := t.TextMuted
				label := "未连接"
				if u.A.Busy {
					state = t.Warning
					label = "处理中"
				} else if u.A.Running {
					state = t.Success
					label = "代理中"
				}
				dot(c, state, 8)
				ui.Text(c, label).FontSize(12).Bold()
				ui.Spacer(c).Grow(1)
				if u.A.Running {
					ui.Text(c, fmt.Sprintf("%d", u.A.Connections)).FontSize(10).TextColor(t.TextMuted)
					ui.Text(c, "连接").FontSize(9).TextColor(t.TextMuted)
				}
			})
			ui.Text(c, fmt.Sprintf("↓ %s   ↑ %s", formatSpeed(u.A.DownSpeed), formatSpeed(u.A.UpSpeed))).
				FontSize(11).TextColor(t.TextMuted).SingleLine()
			ver := u.A.CoreVersion
			if ver == "" {
				ver = "未安装"
			}
			ui.Text(c, "内核 "+ver).FontSize(10).TextColor(t.TextMuted).SingleLine()
		})
	})
}

func (u *UI) header(c *ui.Context) {
	t := c.Theme()
	title, sub := u.pageTitle()
	ui.Row(c).FillWidth().Padding(20, 28).Gap(12).AlignItems(ui.Center).Children(func() {
		ui.Column(c).Gap(2).Children(func() {
			ui.Text(c, title).FontSize(22).Bold()
			ui.Text(c, sub).FontSize(11).TextColor(t.TextMuted)
		})
		ui.Spacer(c).Grow(1)
		status := "未连接"
		color := t.TextMuted
		bg := t.SurfaceHover
		if u.A.Running {
			status = "代理中"
			color, bg = t.Success, t.Success.Alpha(0.14)
		}
		pill(c, status, color, bg)
		label := "连接"
		if u.A.Running {
			label = "断开"
		}
		if u.A.Busy {
			label = "处理中…"
		}
		btn := ui.PrimaryButton(c, label).Width(104).Disabled(u.A.Busy)
		if btn.Clicked() {
			if u.A.Running {
				u.A.Stop()
			} else {
				u.A.Start()
			}
		}
	})
	ui.Divider(c)
}

func (u *UI) pageTitle() (string, string) {
	switch u.Page {
	case PageProxies:
		return "节点", "策略组、出口，以及每次握手的速度"
	case PageProfiles:
		return "订阅", "Clash / Mihomo 配置与自动更新"
	case PageRules:
		return "规则", "每一个请求走哪条路，由这些规则说了算"
	case PageLogs:
		return "日志", "内核在说什么"
	case PageSettings:
		return "设置", "端口、接管方式与内核"
	default:
		return "首页", "一眼看到出口与流量"
	}
}

func (u *UI) dialogs(c *ui.Context) {
	t := c.Theme()

	if u.addOpen {
		ui.Modal(c, &u.addOpen, func() {
			ui.Column(c).Width(520).Gap(12).Children(func() {
				ui.Text(c, "添加订阅").FontSize(18).Bold()
				ui.Text(c, "支持 Clash / Mihomo YAML 订阅地址").FontSize(11).TextColor(t.TextMuted)
				ui.TextInput(c, &u.addName).Label("名称").Placeholder("例如：机场 A")
				ui.TextInput(c, &u.addURL).Label("订阅地址").Placeholder("https://example.com/sub?token=…")
				if u.addError != "" {
					ui.Text(c, u.addError).FontSize(11).TextColor(t.Danger)
				}
				ui.Row(c).Gap(8).Justify(ui.End).Children(func() {
					if ui.Button(c, "取消").Clicked() {
						u.addOpen = false
					}
					if ui.PrimaryButton(c, "添加").Clicked() {
						if strings.TrimSpace(u.addURL) == "" {
							u.addError = "订阅地址不能为空"
						} else {
							u.A.AddProfile(u.addName, u.addURL)
							u.addOpen = false
							u.addName, u.addURL, u.addError = "", "", ""
						}
					}
				})
			})
		})
	}

	if u.delOpen {
		name := ""
		for _, p := range u.A.Profiles {
			if p.ID == u.delID {
				name = p.Name
			}
		}
		switch ui.AlertDialogWith(c, &u.delOpen, "删除订阅？", "「"+name+"」的配置会一起删除。",
			ui.AlertButton{Label: "取消"},
			ui.AlertButton{Label: "删除", Destructive: true}) {
		case 1:
			u.A.DeleteProfile(u.delID)
		}
	}
}
