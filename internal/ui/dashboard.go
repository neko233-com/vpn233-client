package ui

import (
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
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

func (u *UI) dashboard(c *ui.Context) {
	t := c.Theme()
	a := u.A

	card(c, func() {
		ui.Row(c).FillWidth().Gap(24).AlignItems(ui.Center).Children(func() {
			bg := t.SurfaceHover
			fg := t.Text
			if a.Running {
				bg, fg = t.Accent, t.AccentText
			} else if a.Busy {
				bg, fg = t.Warning.Alpha(0.18), t.Warning
			}
			orb := ui.Column(c).Size(108, 108).Radius(54).Background(bg).AlignItems(ui.Center).Justify(ui.Center).
				Children(func() {
					ui.Icon(c, iconPower).FontSize(38).TextColor(fg)
				})
			if orb.Clicked() && !a.Busy {
				if a.Running {
					a.Stop()
				} else {
					a.Start()
				}
			}

			ui.Column(c).Grow(1).Gap(7).Children(func() {
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					color := t.TextMuted
					label := "未连接"
					if a.Running {
						color, label = t.Success, "已连接"
					}
					dot(c, color, 9)
					ui.Text(c, label).FontSize(22).Bold()
				})
				name := a.ActiveName
				if name == "" {
					name = "还没有订阅"
				}
				ui.Text(c, name).FontSize(12).TextColor(t.TextMuted).SingleLine()
				ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Text(c, "出口").FontSize(11).TextColor(t.TextMuted)
					node := a.Node
					if node == "" {
						node = "—"
					}
					ui.Text(c, node).FontSize(13).Bold().SingleLine()
					ui.Text(c, delayText(a.NodeDelay)).FontSize(11).TextColor(delayColor(c, a.NodeDelay))
				})

				mode := modeIndex(a.Settings.Mode)
				if ui.Segmented(c, &mode, "规则", "全局", "直连").Width(230).Changed() {
					a.SetMode(modeFromIndex(mode))
				}
			})

			ui.Column(c).Gap(10).AlignItems(ui.End).Children(func() {
				ui.Column(c).Gap(0).AlignItems(ui.End).Children(func() {
					ui.Text(c, formatSpeed(a.DownSpeed)).FontSize(24).Bold().TextColor(t.Accent).SingleLine()
					ui.Text(c, "下载").FontSize(10).TextColor(t.TextMuted)
				})
				ui.Column(c).Gap(0).AlignItems(ui.End).Children(func() {
					ui.Text(c, formatSpeed(a.UpSpeed)).FontSize(18).Bold().SingleLine()
					ui.Text(c, "上传").FontSize(10).TextColor(t.TextMuted)
				})
			})
		})
	})

	card(c, func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
			ui.Text(c, "实时流量").FontSize(13).Bold()
			ui.Spacer(c).Grow(1)
			ui.Row(c).Gap(6).AlignItems(ui.Center).Children(func() {
				dot(c, t.Accent, 7)
				ui.Text(c, "下载").FontSize(10).TextColor(t.TextMuted)
				ui.Spacer(c).Width(8)
				dot(c, t.TextMuted, 7)
				ui.Text(c, "上传").FontSize(10).TextColor(t.TextMuted)
			})
		})
		if len(a.History) < 2 {
			ui.Column(c).FillWidth().Height(72).Background(t.SurfaceHover).Radius(8).AlignItems(ui.Center).Justify(ui.Center).
				Children(func() {
					ui.Text(c, "连接后这里会出现曲线").FontSize(11).TextColor(t.TextMuted)
				})
		} else {
			sparklineChart(c, a.History)
		}
	})

	ui.Row(c).FillWidth().Gap(12).Children(func() {
		statCard(c, "本次下载", formatBytes(a.SessionDown), "累计流量", t.Accent)
		statCard(c, "本次上传", formatBytes(a.SessionUp), "累计流量", t.Text)
		statCard(c, "活动连接", fmt.Sprintf("%d", a.Connections), "当前会话", t.Text)
		if a.Running {
			statCard(c, "在线时长", formatDuration(time.Since(a.StartedAt)), "本次连接", t.Text)
		} else {
			statCard(c, "在线时长", "—", "本次连接", t.Text)
		}
	})

	ui.Row(c).FillWidth().Gap(12).Children(func() {
		ui.Column(c).Grow(1).Children(func() {
			card(c, func() {
				panelTitle(c, "网络接管", "哪些流量会经过 VPN233")
				sys := a.Settings.SystemProxy
				settingRow(c, "系统代理", "浏览器和大多数桌面应用跟随系统设置", func() {
					if ui.Switch(c, &sys).Changed() {
						a.SetSystemProxy(sys)
					}
				})
				tun := a.Settings.Tun
				settingRow(c, "TUN 模式", "接管所有流量；首次启用需要管理员权限", func() {
					if ui.Switch(c, &tun).Changed() {
						a.Settings.Tun = tun
						a.SetNetwork()
					}
				})
			})
		})
		ui.Column(c).Grow(1).Children(func() {
			card(c, func() {
				panelTitle(c, "当前出口", "默认策略组")
				ui.Text(c, firstNonEmpty(a.Node, "尚未选择节点")).FontSize(20).Bold().SingleLine()
				rowNodeInfo(c, "延迟", delayText(a.NodeDelay), delayColor(c, a.NodeDelay))
				rowNodeInfo(c, "模式", modeLabel(a.Settings.Mode), t.Text)
				if ui.Button(c, "管理节点").Clicked() {
					u.Page = PageProxies
				}
			})
		})
	})
}

func statCard(c *ui.Context, label, value, sub string, color ui.Color) {
	t := c.Theme()
	ui.Column(c).Grow(1).Background(t.Surface).Border(1, t.Border).Radius(12).Padding(14).Gap(2).Children(func() {
		ui.Text(c, label).FontSize(10).TextColor(t.TextMuted)
		ui.Text(c, value).FontSize(20).Bold().TextColor(color).SingleLine()
		ui.Text(c, sub).FontSize(9).TextColor(t.TextMuted)
	})
}

func rowNodeInfo(c *ui.Context, label, value string, color ui.Color) {
	t := c.Theme()
	ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
		ui.Text(c, label).FontSize(11).TextColor(t.TextMuted).Width(50)
		ui.Text(c, value).FontSize(12).TextColor(color).SingleLine()
		ui.Spacer(c).Grow(1)
	})
}

func modeLabel(m string) string {
	switch m {
	case "global":
		return "全局"
	case "direct":
		return "直连"
	default:
		return "规则"
	}
}

func firstNonEmpty(v, fallback string) string {
	if v == "" {
		return fallback
	}
	return v
}
