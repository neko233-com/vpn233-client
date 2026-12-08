package ui

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/neko233-com/vpn233-client/internal/app"
	"github.com/neko233-com/vpn233-client/internal/geo"
	"github.com/neko233-com/vpn233-client/internal/profile"
)

func modeIndex(m string) int {
	switch m {
	case "global":
		return 1
	case "direct":
		return 2
	default:
		return 0
	}
}

func modeFromIndex(i int) string {
	switch i {
	case 1:
		return "global"
	case 2:
		return "direct"
	default:
		return "rule"
	}
}

func hasTraffic(history []app.TrafficPoint) bool {
	for _, pt := range history {
		if pt.Up > 0 || pt.Down > 0 {
			return true
		}
	}
	return false
}

func (u *UI) dashboard(c *ui.Context) {
	ui.Scroll(c).FillHeight().Children(func() {
		ui.Column(c).FillWidth().Gap(14).Children(func() {
			u.dashboardContent(c)
		})
	})
}

func (u *UI) dashboardContent(c *ui.Context) {
	t := c.Theme()
	a := u.A

	if u.contentWidth(c) < 820 {
		ui.Column(c).FillWidth().Gap(14).Children(func() {
			u.profileCard(c)
			u.currentNodeCard(c)
		})
	} else {
		ui.Row(c).FillWidth().Gap(14).Children(func() {
			ui.Column(c).Grow(1.35).Children(func() {
				u.profileCard(c)
			})
			ui.Column(c).Grow(1).Children(func() {
				u.currentNodeCard(c)
			})
		})
	}

	networkRow := func() {
		ui.Column(c).Grow(1).Children(func() {
			card(c, func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
					cardHeader(c, groupSystem, iconShield, "网络接管", "哪些流量会经过 VPN233")
					ui.Spacer(c).Grow(1)
					if a.Settings.SystemProxy || a.Settings.Tun {
						pill(c, "已接管", t.Success, t.Success.Alpha(0.13))
					}
				})
				ui.Row(c).FillWidth().Gap(9).Children(func() {
					u.takeoverButton(c, iconServer, "系统代理", "跟随系统设置", a.Settings.SystemProxy, func() {
						a.SetSystemProxy(!a.Settings.SystemProxy)
					})
					u.takeoverButton(c, iconBolt, "TUN 模式", "接管全部流量", a.Settings.Tun, func() {
						a.Settings.Tun = !a.Settings.Tun
						a.SetNetwork()
					})
				})
				ui.Text(c, "系统代理只影响遵循系统设置的软件；TUN 在内核层接管全部 TCP/UDP。").
					FontSize(9).TextColor(t.TextMuted).Wrap()
			})
		})
		ui.Column(c).Grow(1).Children(func() {
			card(c, func() {
				cardHeader(c, groupRoute, iconGlobe, "代理模式", "流量怎么选路")
				idx := modeIndex(a.Settings.Mode)
				if ui.Segmented(c, &idx, "规则", "全局", "直连").FillWidth().Changed() {
					a.SetMode(modeFromIndex(idx))
				}
				ui.Text(c, modeHint(a.Settings.Mode)).FontSize(10).TextColor(t.TextMuted).Wrap()
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(5).Children(func() {
					ui.Icon(c, iconPin).FontSize(10).TextColor(t.TextMuted)
					ui.Text(c, "当前出口").FontSize(9).TextColor(t.TextMuted)
					ui.Text(c, firstNonEmpty(a.Node, "未选择")).FontSize(10).TextColor(t.Text).SingleLine().Grow(1)
					ui.Text(c, delayText(a.NodeDelay)).FontSize(10).TextColor(delayColor(c, a.NodeDelay))
				})
			})
		})
	}
	if u.contentWidth(c) < 760 {
		ui.Column(c).FillWidth().Gap(14).Children(networkRow)
	} else {
		ui.Row(c).FillWidth().Gap(14).Children(networkRow)
	}

	card(c, func() {
		downTone, upTone := trafficTones(c)
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			cardHeader(c, groupFlow, iconSignal, "流量统计", "最近两分钟")
			ui.Spacer(c).Grow(1)
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				dot(c, downTone.Base, 6)
				ui.Text(c, "下载").FontSize(9).TextColor(t.TextMuted).Width(24).SingleLine()
				ui.Spacer(c).Width(6)
				dot(c, upTone.Base, 6)
				ui.Text(c, "上传").FontSize(9).TextColor(t.TextMuted).Width(24).SingleLine()
			})
		})
		if len(a.History) < 2 || !hasTraffic(a.History) {
			ui.Column(c).FillWidth().Height(76).Background(t.SurfaceHover.Alpha(0.6)).Radius(8).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				ui.Text(c, "有流量后这里会出现实时曲线").FontSize(10).TextColor(t.TextMuted)
			})
		} else {
			sparklineChart(c, a.History)
		}
		ui.Row(c).FillWidth().Gap(8).Children(func() {
			statTile(c, iconUpload, "上传速度", formatSpeed(a.UpSpeed), "实时", upTone.Base)
			statTile(c, iconDownload, "下载速度", formatSpeed(a.DownSpeed), "实时", downTone.Base)
			statTile(c, iconLink, "活跃连接", fmt.Sprintf("%d", a.Connections), "当前会话", t.Success)
		})
		ui.Row(c).FillWidth().Gap(8).Children(func() {
			statTile(c, iconUpload, "上传量", formatBytes(a.SessionUp), "本次连接", t.TextMuted)
			statTile(c, iconDownload, "下载量", formatBytes(a.SessionDown), "本次连接", t.TextMuted)
			dur := "—"
			if a.Running {
				dur = formatDuration(time.Since(a.StartedAt))
			}
			statTile(c, iconClock, "在线时长", dur, "本次连接", t.TextMuted)
		})
	})

	if u.contentWidth(c) < 720 {
		ui.Column(c).FillWidth().Gap(10).Children(func() {
			u.quickCard(c, groupRoute, iconGlobe, "世界地图", "看看节点都落在哪些城市", func() { u.Page = PageMap })
			u.quickCard(c, groupPolicy, iconRules, "规则", "检查某个请求为什么走这条路", func() { u.Page = PageRules })
			u.quickCard(c, groupDiag, iconLogs, "日志", "内核正在处理什么", func() { u.Page = PageLogs })
		})
	} else {
		ui.Row(c).FillWidth().Gap(12).Children(func() {
			u.quickCard(c, groupRoute, iconGlobe, "世界地图", "看看节点都落在哪些城市", func() { u.Page = PageMap })
			u.quickCard(c, groupPolicy, iconRules, "规则", "检查某个请求为什么走这条路", func() { u.Page = PageRules })
			u.quickCard(c, groupDiag, iconLogs, "日志", "内核正在处理什么", func() { u.Page = PageLogs })
		})
	}
}

func (u *UI) profileCard(c *ui.Context) {
	t := c.Theme()
	a := u.A
	var active profile.Profile
	found := false
	for _, p := range a.Profiles {
		if p.ID == a.ActiveID {
			active, found = p, true
			break
		}
	}

	card(c, func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			cardHeader(c, groupRoute, iconLayers, "当前订阅", "配置与订阅流量")
			ui.Spacer(c).Grow(1)
			if ui.Button(c, "管理").Clicked() {
				u.Page = PageProfiles
			}
		})
		if !found {
			ui.Column(c).FillWidth().Center().Padding(14, 0).Gap(6).Children(func() {
				ui.Text(c, "还没有订阅").FontSize(15).Bold()
				ui.Text(c, "添加 Clash / Mihomo 订阅后，这里会显示流量与到期时间").FontSize(10).TextColor(t.TextMuted)
				if ui.PrimaryButton(c, "添加订阅").Clicked() {
					u.addOpen = true
					u.addError = ""
				}
			})
			return
		}

		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Text(c, active.Name).FontSize(16).Bold().SingleLine()
			pill(c, "使用中", groupTone(c, groupRoute).On, groupTone(c, groupRoute).Base)
			if active.Kind == "remote" {
				pill(c, "订阅", t.TextMuted, t.SurfaceHover)
			} else {
				pill(c, "本地", t.TextMuted, t.SurfaceHover)
			}
		})
		kvRow(c, "来源", profileSource(active))
		kvRow(c, "更新时间", shortTime(active.Updated))
		if active.Total > 0 {
			used := active.Used()
			kvRow(c, "已用 / 总量", fmt.Sprintf("%s / %s", formatBytes(used), formatBytes(active.Total)))
			progressBar(c, float64(used)/float64(active.Total), groupTone(c, groupRoute))
			ui.Row(c).FillWidth().Children(func() {
				ui.Text(c, fmt.Sprintf("%.1f%% 已使用", float64(used)/float64(active.Total)*100)).FontSize(9).TextColor(t.TextMuted)
				ui.Spacer(c).Grow(1)
				ui.Text(c, expireText(active.Expire)).FontSize(9).TextColor(expireColor(c, active.Expire))
			})
		} else {
			kvRow(c, "流量", "订阅未上报")
			kvRow(c, "到期", expireText(active.Expire))
		}
		ui.Row(c).FillWidth().Gap(7).Children(func() {
			if active.Kind == "remote" {
				if ui.Button(c, "更新订阅").Clicked() {
					a.UpdateProfile(active.ID)
				}
			}
			if ui.Button(c, "复制链接").Disabled(active.URL == "").Clicked() {
				c.WriteClipboard(active.URL)
				a.Notify("订阅地址已复制")
			}
			ui.Spacer(c).Grow(1)
			ui.Text(c, fmt.Sprintf("%d 个订阅", len(a.Profiles))).FontSize(9).TextColor(t.TextMuted)
		})
	})
}

// profileSource is a short source label without query tokens.
func profileSource(p profile.Profile) string {
	if p.URL == "" {
		return "本地配置 · " + filepath.Base(p.Path)
	}
	s := p.URL
	if i := strings.Index(s, "://"); i >= 0 {
		s = s[i+3:]
	}
	if i := strings.IndexAny(s, "/?#"); i >= 0 {
		s = s[:i]
	}
	return trim(s, 42)
}

func (u *UI) currentNodeCard(c *ui.Context) {
	t := c.Theme()
	a := u.A
	loc, located := geo.Locate(a.Node)
	card(c, func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			cardHeader(c, groupRoute, iconPin, "当前节点", "默认策略组")
			ui.Spacer(c).Grow(1)
			if ui.Button(c, "管理").Clicked() {
				u.Page = PageProxies
			}
		})
		if a.Node == "" {
			ui.Column(c).FillWidth().Center().Padding(12, 0).Gap(6).Children(func() {
				ui.Icon(c, iconPin).FontSize(28).TextColor(groupTone(c, groupRoute).Base)
				ui.Text(c, "尚未选择节点").FontSize(15).Bold()
				ui.Text(c, "内核就绪后会自动选择策略组里的第一个节点").FontSize(10).TextColor(t.TextMuted).Wrap()
				if ui.PrimaryButton(c, "去选择节点").Clicked() {
					u.Page = PageProxies
				}
			})
			return
		}
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Text(c, a.Node).FontSize(17).Bold().SingleLine().Grow(1)
			ui.Text(c, delayText(a.NodeDelay)).FontSize(12).Bold().TextColor(delayColor(c, a.NodeDelay))
		})
		ui.Row(c).FillWidth().Gap(6).Children(func() {
			if located {
				pill(c, loc.City, groupTone(c, groupRoute).Base, groupTone(c, groupRoute).Soft)
			}
			if u.A.PrimaryGroup != "" {
				pill(c, u.A.PrimaryGroup, t.TextMuted, t.SurfaceHover)
			}
			if p, ok := a.Proxies[a.Node]; ok && p.Type != "" {
				pill(c, protoLabel(p.Type), t.TextMuted, t.SurfaceHover)
			}
			if p, ok := a.Proxies[a.Node]; ok && p.UDP {
				pill(c, "UDP", t.Success, t.Success.Alpha(0.12))
			}
		})
		ui.Divider(c)
		ui.Row(c).FillWidth().Gap(7).Children(func() {
			if ui.Button(c, "测速").Clicked() {
				a.TestGroup(a.PrimaryGroup)
			}
			if ui.Button(c, "换一个").Clicked() {
				a.SelectNextNode()
			}
			ui.Spacer(c).Grow(1)
			ui.Text(c, "当前出口").FontSize(9).TextColor(t.TextMuted)
		})
	})
}

func (u *UI) takeoverButton(c *ui.Context, icon *ui.SVG, title, sub string, active bool, click func()) {
	t := c.Theme()
	tone := groupTone(c, groupSystem)
	bg := t.SurfaceHover.Alpha(0.7)
	border := t.Border
	fg := t.Text
	if active {
		bg = tone.Soft
		border = tone.Base.Alpha(0.45)
		fg = tone.Base
	}
	btn := ui.Column(c).Grow(1).Background(bg).Border(1, border).Radius(9).Padding(10).Gap(3).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
			ui.Icon(c, icon).FontSize(13).TextColor(fg)
			ui.Text(c, title).FontSize(11).Bold().TextColor(fg)
			ui.Spacer(c).Grow(1)
			if active {
				pill(c, "开启", tone.On, tone.Base)
			} else {
				pill(c, "关闭", t.TextMuted, t.Surface)
			}
		})
		ui.Text(c, sub).FontSize(9).TextColor(t.TextMuted).SingleLine()
	})
	if btn.Clicked() {
		click()
	}
}

func (u *UI) quickCard(c *ui.Context, group string, icon *ui.SVG, title, sub string, open func()) {
	t := c.Theme()
	tone := groupTone(c, group)
	item := ui.Column(c).Grow(1).Background(t.Surface).Border(1, t.Border).Radius(10).Padding(12).Gap(3).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(7).Children(func() {
			ui.Icon(c, icon).FontSize(14).TextColor(tone.Base)
			ui.Text(c, title).FontSize(12).Bold()
			ui.Spacer(c).Grow(1)
			ui.Icon(c, iconChevron).FontSize(11).TextColor(t.TextMuted)
		})
		ui.Text(c, sub).FontSize(9).TextColor(t.TextMuted).SingleLine()
	})
	if item.Clicked() {
		open()
	}
}

func expireText(unix int64) string {
	if unix <= 0 {
		return "未提供"
	}
	return time.Unix(unix, 0).Format("2006-01-02")
}

func expireColor(c *ui.Context, unix int64) ui.Color {
	t := c.Theme()
	if unix <= 0 {
		return t.TextMuted
	}
	if time.Now().After(time.Unix(unix, 0)) {
		return t.Danger
	}
	if time.Until(time.Unix(unix, 0)) < 7*24*time.Hour {
		return t.Warning
	}
	return t.TextMuted
}

func modeHint(mode string) string {
	switch mode {
	case "global":
		return "所有请求都走当前选中的节点。"
	case "direct":
		return "全部直连，等同于暂时关掉代理。"
	default:
		return "按订阅里的规则分流，国内直连、国外走代理。"
	}
}
