// Package ui draws VPN233's native interface.
package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/neko233-com/vpn233-client/internal/app"
)

// Pages of the sidebar.
const (
	PageHome        = "home"
	PageProxies     = "proxies"
	PageMap         = "map"
	PageConnections = "connections"
	PageTraffic     = "traffic"
	PageProfiles    = "profiles"
	PageRules       = "rules"
	PageLogs        = "logs"
	PageTests       = "tests"
	PageProcesses   = "processes"
	PageSettings    = "settings"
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
	connList  ui.ListState
	nodeIndex int
	nodeQuery string
	nodeSort  string
	ruleSort  string
	logSort   string
	profSort  string

	ruleQuery string
	logQuery  string
	logLevel  string

	logDetailOpen bool
	logDetail     app.LogEntry

	connQuery string
	connTab   int

	mapRegion  string
	mapYaw     float64
	mapYawSet  bool
	mapSort    string
	mapDragged bool
	startPage  string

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

	testStates  map[string]*serviceState
	testingAll  bool
	testStarted bool

	bootedAt time.Time
	exitOpen bool
	killOpen bool
	win      *mygo.Window

	UpdateCheck           func()
	UpdateAuto            func() bool
	UpdateSetAuto         func(bool)
	UpdateAutoDownload    func() bool
	UpdateSetAutoDownload func(bool)
	UpdateAvailable       func() string
}

// New makes the view for a.
func New(a *app.App) *UI {
	return &UI{
		A:          a,
		Page:       PageHome,
		nodeIndex:  -1,
		nodeSort:   "默认",
		mapSort:    "默认",
		ruleSort:   "默认",
		logSort:    "默认",
		profSort:   "默认",
		tested:     map[string]bool{},
		testStates: newServiceStates(),
		startPage:  startPageLabel(a.Settings.StartPage),
		bootedAt:   time.Now(),
	}
}

// Attach remembers the window for dialogs.
func (u *UI) Attach(w *mygo.Window) { u.win = w }

// StartPage returns the configured landing page when it is valid.
func StartPage(page string) string {
	switch page {
	case PageHome, PageProxies, PageMap, PageConnections, PageTraffic, PageProfiles, PageRules, PageLogs, PageTests, PageProcesses, PageSettings:
		return page
	}
	return PageHome
}

func startPageLabel(page string) string {
	switch page {
	case PageProxies:
		return "节点"
	case PageMap:
		return "地图"
	case PageConnections:
		return "连接"
	case PageTraffic:
		return "流量"
	case PageProfiles:
		return "订阅"
	case PageRules:
		return "规则"
	case PageLogs:
		return "日志"
	case PageTests:
		return "测试"
	case PageProcesses:
		return "进程"
	case PageSettings:
		return "设置"
	default:
		return "首页"
	}
}

func startPageValue(label string) string {
	switch label {
	case "节点":
		return PageProxies
	case "地图":
		return PageMap
	case "连接":
		return PageConnections
	case "流量":
		return PageTraffic
	case "订阅":
		return PageProfiles
	case "规则":
		return PageRules
	case "日志":
		return PageLogs
	case "测试":
		return PageTests
	case "进程":
		return PageProcesses
	case "设置":
		return PageSettings
	default:
		return PageHome
	}
}

// View builds the whole window.
func (u *UI) View(c *ui.Context) {
	c.SetTheme(theme(c))
	t := c.Theme()
	c.Root().Background(t.Background)

	// Fast navigation: the ten pages are a keyboard row away. Registered in
	// the root scope so they work regardless of which page is showing.
	for _, s := range []struct {
		key  ui.Key
		page string
	}{
		{ui.Key1, PageHome},
		{ui.Key2, PageProfiles},
		{ui.Key3, PageProxies},
		{ui.Key4, PageTests},
		{ui.Key5, PageMap},
		{ui.Key6, PageConnections},
		{ui.Key7, PageTraffic},
		{ui.Key8, PageRules},
		{ui.Key9, PageLogs},
		{ui.Key0, PageSettings},
	} {
		page := s.page
		c.OnShortcut(ui.Ctrl, s.key, func() { u.Page = page })
	}
	c.OnShortcut(ui.Ctrl, ui.KeyP, func() { u.Page = PageProcesses })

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
			case PageProxies, PageMap, PageConnections, PageTraffic, PageRules, PageLogs:
				ui.Column(c).Grow(1).FillHeight().Padding(18, 22).Children(func() {
					switch u.Page {
					case PageProxies:
						u.proxies(c)
					case PageMap:
						u.worldMap(c)
					case PageConnections:
						u.connections(c)
					case PageTraffic:
						u.traffic(c)
					case PageRules:
						u.rules(c)
					case PageLogs:
						u.logs(c)
					}
				})
			default:
				ui.Scroll(c).Grow(1).Children(func() {
					ui.Column(c).Padding(18, 22).Gap(14).FillWidth().Children(func() {
						switch u.Page {
						case PageHome:
							u.dashboard(c)
						case PageProfiles:
							u.profiles(c)
						case PageTests:
							u.serviceTests(c)
						case PageProcesses:
							u.processes(c)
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
	ui.Column(c).Width(204).FillHeight().Background(t.Surface).Padding(12, 12).Gap(8).Children(func() {
		ui.Row(c).Padding(4, 8).Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Column(c).Size(32, 32).Radius(9).Background(t.Inverse).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				ui.Icon(c, iconLogo).FontSize(19).TextColor(t.InverseText)
			})
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				ui.Text(c, "VPN233").FontSize(15).Bold()
				version := mygo.App.Version()
				if version == "" || version == "0.0.0" {
					version = "dev"
				}
				pill(c, "v"+strings.TrimPrefix(version, "v"), t.TextMuted, t.SurfaceHover)
			})
		})

		ui.Column(c).Gap(2).Children(func() {
			u.navItem(c, PageHome, iconHome, "首页", "")
			u.navItem(c, PageProfiles, iconLayers, "订阅", "")
			u.navItem(c, PageProxies, iconNodes, "节点", "")
			u.navItem(c, PageTests, iconTest, "测试", "")
			u.navItem(c, PageMap, iconGlobe, "地图", "")
			badge := ""
			if u.A.Connections > 0 {
				badge = fmt.Sprintf("%d", u.A.Connections)
			}
			u.navItem(c, PageConnections, iconLink, "连接", badge)
			u.navItem(c, PageTraffic, iconSignal, "流量", "")
			u.navItem(c, PageRules, iconRules, "规则", "")
			u.navItem(c, PageLogs, iconLogs, "日志", "")
			u.navItem(c, PageProcesses, iconProcess, "进程", "")
			u.navItem(c, PageSettings, iconGear, "设置", "")
		}).Grow(1)

		ui.Divider(c)
		miniTraffic(c, u.A.History)
		down, up := trafficTones(c)
		ui.Row(c).FillWidth().Gap(10).Children(func() {
			ui.Column(c).Grow(1).Gap(1).Children(func() {
				ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
					ui.Icon(c, iconUpload).FontSize(10).TextColor(up.Base)
					ui.Text(c, formatSpeed(u.A.UpSpeed)).FontSize(11).TextColor(t.Text)
				})
				ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
					ui.Icon(c, iconDownload).FontSize(10).TextColor(down.Base)
					ui.Text(c, formatSpeed(u.A.DownSpeed)).FontSize(11).TextColor(t.Text)
				})
			})
			ui.Column(c).Gap(1).AlignItems(ui.End).Children(func() {
				takeover := u.A.Settings.Tun
				state := t.TextMuted
				label := "VPN 未开启"
				switch {
				case u.A.CoreError != "":
					state, label = t.Danger, u.A.CoreError
				case u.A.Busy:
					state, label = t.Warning, "处理中"
				case takeover && u.A.Running:
					state, label = t.Success, "VPN 已开启"
				case takeover:
					state, label = t.Warning, "内核未运行"
				}
				ui.Row(c).Gap(5).AlignItems(ui.Center).Children(func() {
					dot(c, state, 6)
					ui.Text(c, label).FontSize(10).TextColor(t.TextMuted)
				})
				ui.Text(c, fmt.Sprintf("%d 连接", u.A.Connections)).FontSize(10).TextColor(t.TextMuted)
			})
		})
	})
}

func (u *UI) navItem(c *ui.Context, page string, icon *ui.SVG, label, badge string) {
	t := c.Theme()
	tone := groupTone(c, pageGroup(page))
	active := u.Page == page
	bg := ui.Transparent
	fg := t.TextMuted
	bar := ui.Transparent
	if active {
		bg = tone.Soft
		fg = tone.Base
		bar = tone.Base
	}
	row := ui.Row(c.Key("nav-"+page)).FillWidth().Height(40).Padding(8, 12).Radius(9).Gap(8).AlignItems(ui.Center).Background(bg).Children(func() {
		ui.Column(c).Width(3).Height(18).Radius(2).Background(bar)
		ui.Icon(c, icon).FontSize(16).TextColor(tone.Base)
		labelEl := ui.Text(c, label).FontSize(12.5).TextColor(fg)
		if active {
			labelEl.Bold()
		}
		ui.Spacer(c).Grow(1)
		if badge != "" {
			pill(c, badge, tone.Base, tone.Soft)
		}
	})
	if !active && row.Hovered() {
		row.Background(t.SurfaceHover)
	}
	if row.Clicked() {
		u.Page = page
	}
}

func (u *UI) header(c *ui.Context) {
	t := c.Theme()
	title, sub := u.pageTitle()
	ui.Row(c).FillWidth().Padding(18, 22).Gap(12).AlignItems(ui.Center).Children(func() {
		ui.Row(c).Gap(10).AlignItems(ui.Center).Children(func() {
			ui.Column(c).Width(3).Height(30).Radius(2).Background(groupTone(c, pageGroup(u.Page)).Base)
			ui.Column(c).Gap(1).Children(func() {
				ui.Text(c, title).FontSize(21).Bold()
				ui.Text(c, sub).FontSize(11).TextColor(t.TextMuted).SingleLine()
			})
		})
		ui.Spacer(c).Grow(1)
		if u.Page == PageHome || u.Page == PageProxies || u.Page == PageMap {
			mode := modeIndex(u.A.Settings.Mode)
			if segmented(c, groupRoute, &mode, "规则", "全局", "直连").Width(186).Changed() {
				u.A.SetMode(modeFromIndex(mode))
			}
		}
		takeover := u.A.Settings.Tun
		// Only two states exist for the user: the VPN is on and all traffic
		// runs through it, or it is off and traffic goes out directly. How the
		// tunnel is built is our business, never a word the user has to learn.
		status := "VPN 未开启"
		color := t.TextMuted
		bg := t.SurfaceHover
		switch {
		case u.A.CoreError != "":
			status = "VPN 异常"
			color, bg = t.Danger, t.Danger.Alpha(0.14)
		case u.A.Busy:
			status = "处理中"
			color, bg = t.Warning, t.Warning.Alpha(0.14)
		case takeover && u.A.Running:
			status = "VPN 已开启"
			color, bg = t.Success, t.Success.Alpha(0.14)
		case takeover:
			status = "内核未运行"
			color, bg = t.Warning, t.Warning.Alpha(0.14)
		}
		ui.Row(c).Gap(6).AlignItems(ui.Center).Padding(4, 9).Radius(20).Background(bg).Children(func() {
			dot(c, color, 6)
			ui.Text(c, status).FontSize(10).TextColor(color)
		})
		// One switch, one meaning: the VPN is on or off. Solid while it is off
		// (the one thing worth doing), quiet outline while it is on, so the bar
		// never reads as "cancel".
		if u.Page != PageProxies {
			label := "开启 VPN"
			if takeover {
				label = "关闭 VPN"
			}
			if u.A.Busy {
				label = "处理中…"
			}
			tip := "开启后全部流量走 VPN"
			if takeover {
				tip = "关闭后恢复直连"
			}
			var btn ui.Element
			if takeover {
				btn = ui.Button(c, label)
			} else {
				btn = ui.PrimaryButton(c, label)
			}
			btn = btn.Width(96).Tooltip(tip).Disabled(u.A.Busy || u.A.Installing)
			if btn.Clicked() {
				u.A.Takeover()
			}
		}
	})
	if u.A.CoreError != "" {
		ui.Row(c).FillWidth().Padding(10, 22).Gap(8).AlignItems(ui.Center).Background(t.Danger.Alpha(0.08)).Radius(10).Children(func() {
			ui.Icon(c, iconShield).FontSize(12).TextColor(t.Danger)
			ui.Text(c, "内核状态异常："+u.A.CoreError).FontSize(10).TextColor(t.Danger).Grow(1).SingleLine()
			if ui.Button(c, "查看进程").Clicked() {
				u.Page = PageProcesses
			}
			if ui.Button(c, "重启内核").Disabled(u.A.Busy || u.A.Installing).Clicked() {
				u.A.Restart()
			}
		})
	}
	ui.Divider(c)
}

func (u *UI) pageTitle() (string, string) {
	switch u.Page {
	case PageProxies:
		return "节点", ""
	case PageMap:
		return "地图", ""
	case PageConnections:
		return "连接", ""
	case PageTraffic:
		return "流量", ""
	case PageProfiles:
		return "订阅", ""
	case PageRules:
		return "规则", ""
	case PageLogs:
		return "日志", ""
	case PageTests:
		return "测试", ""
	case PageProcesses:
		return "进程", ""
	case PageSettings:
		return "设置", ""
	default:
		return "首页", ""
	}
}

func (u *UI) dialogs(c *ui.Context) {
	t := c.Theme()

	if u.addOpen {
		ui.Modal(c, &u.addOpen, func() {
			ui.Column(c).Width(520).Gap(12).Children(func() {
				ui.Text(c, "添加订阅").FontSize(18).Bold()
				ui.Text(c, "Clash / Mihomo YAML").FontSize(11).TextColor(t.TextMuted)
				ui.TextInput(c, &u.addName).Label("名称").Placeholder("例如：我的订阅")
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

	if u.logDetailOpen {
		ui.Modal(c, &u.logDetailOpen, func() {
			ui.Column(c).Width(660).Gap(12).Children(func() {
				ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
					lt := levelTone(c, levelLabel(u.logDetail.Level))
					pill(c, levelLabel(u.logDetail.Level), lt.Base, lt.Soft)
					ui.Text(c, u.logDetail.Time.Format("2006-01-02 15:04:05")).FontSize(10).TextColor(t.TextMuted)
					ui.Spacer(c).Grow(1)
					if ui.Button(c, "复制").Clicked() {
						c.WriteClipboard(u.logDetail.Message)
						u.A.Notify("日志已复制")
					}
					if ui.Button(c, "关闭").Clicked() {
						u.logDetailOpen = false
					}
				})
				ui.Scroll(c).Width(636).Height(300).Children(func() {
					ui.Text(c, u.logDetail.Message).FontSize(11).TextColor(t.Text).Width(616)
				})
			})
		})
	}
}
