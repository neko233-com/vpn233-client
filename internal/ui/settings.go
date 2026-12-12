package ui

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func (u *UI) settings(c *ui.Context) {
	ui.Scroll(c).FillHeight().Children(func() {
		ui.Column(c).FillWidth().Gap(14).Children(func() {
			u.settingsContent(c)
		})
	})
}

func (u *UI) settingsContent(c *ui.Context) {
	t := c.Theme()
	a := u.A
	if u.startPage == "" {
		u.startPage = startPageLabel(a.Settings.StartPage)
	}
	if u.portValue == 0 {
		u.portValue = float64(a.Settings.MixedPort)
	}

	ui.Row(c).FillWidth().Gap(14).AlignItems(ui.Start).Wrap().Children(func() {
		ui.Column(c).Grow(1).MinWidth(400).MaxWidthPercent(100).Gap(14).Children(func() {
			card(c, func() {
				cardHeader(c, groupSystem, iconShield, "系统", "")
				ui.Divider(c)
				settingRow(c, "一键修复", "重新释放内置引擎、清理残留状态并重启内核", func() {
					if actionButton(c, "立即修复", actSystem).Clicked() {
						a.Repair()
					}
				})
				ui.Divider(c)
				settingRow(c, "虚拟网卡", "全部系统流量走 VPN，关闭后恢复直连", func() {
					on := a.Settings.Tun
					ui.Switch(c, &on).Tooltip("虚拟网卡").OnChange(func() { a.SetTun(on) })
				})
				ui.Divider(c)
				settingRow(c, "开机启动", "登录后自动启动并显示主窗口", func() {
					on := a.Settings.LaunchAtLogin
					ui.Switch(c, &on).OnChange(func() { a.SetStartup(on) })
				})
				ui.Divider(c)
				settingRow(c, "开启 VPN 时退出 Clash Verge", "两者同时开启只会有一个生效", func() {
					on := a.Settings.ReplaceClashVerge
					ui.Switch(c, &on).OnChange(func() {
						a.Settings.ReplaceClashVerge = on
						a.Save()
					})
				})
				ui.Divider(c)
				settingRow(c, "随应用启动", "", func() {
					on := a.Settings.CoreAutostart
					ui.Switch(c, &on).OnChange(func() {
						a.Settings.CoreAutostart = on
						a.Save()
					})
				})
			})

			card(c, func() {
				cardHeader(c, groupSystem, iconServer, "网络", "")
				ui.Divider(c)
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
					ui.Column(c).Grow(1).Gap(1).Children(func() {
						ui.Text(c, "混合端口").FontSize(13).Bold()
					})
					ui.NumberInput(c, &u.portValue, 1, 65535, 1).Width(128)
					if actionButton(c, "应用", actSystem).Clicked() {
						a.Settings.MixedPort = int(u.portValue)
						a.SetNetwork()
					}
				})
				ui.Divider(c)
				kvRow(c, "控制端口", fmt.Sprintf("127.0.0.1:%d", a.Settings.ControllerPort))
				ui.Divider(c)
				settingRow(c, "允许局域网连接", "", func() {
					on := a.Settings.AllowLAN
					ui.Switch(c, &on).OnChange(func() {
						a.Settings.AllowLAN = on
						a.SetNetwork()
					})
				})
				ui.Divider(c)
				settingRow(c, "IPv6", "优先使用 IPv6，减少 IPv4 连接数限制", func() {
					on := a.Settings.IPv6
					ui.Switch(c, &on).OnChange(func() {
						a.Settings.IPv6 = on
						a.SetNetwork()
					})
				})
				ui.Divider(c)
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
					ui.Column(c).Grow(1).Gap(1).Children(func() {
						ui.Text(c, "日志级别").FontSize(13).Bold()
					})
					level := 2
					switch a.Settings.LogLevel {
					case "silent":
						level = 0
					case "error":
						level = 1
					case "debug":
						level = 3
					}
					if segmented(c, groupSystem, &level, "静默", "错误", "信息", "调试").Width(230).Changed() {
						a.SetLogLevel([]string{"silent", "error", "info", "debug"}[level])
					}
				})
			})
		})

		ui.Column(c).Grow(1).MinWidth(400).MaxWidthPercent(100).Gap(14).Children(func() {
			card(c, func() {
				cardHeader(c, groupSystem, iconGear, "客户端", "")
				ui.Divider(c)
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
					ui.Column(c).Grow(1).Gap(1).Children(func() {
						ui.Text(c, "启动页").FontSize(13).Bold()
					})
					ui.Select(c, &u.startPage, []string{"首页", "订阅", "节点", "测试", "地图", "连接", "规则", "DNS", "日志", "进程", "设置"}).Width(124).OnChange(func() {
						a.Settings.StartPage = startPageValue(u.startPage)
						a.Save()
					})
				})
				ui.Divider(c)
				kvRow(c, "语言", "简体中文")
				ui.Divider(c)
				kvRow(c, "主题", "跟随系统")
			})

			card(c, func() {
				cardHeader(c, groupRoute, iconLayers, "订阅", "")
				ui.Divider(c)
				settingRow(c, "自动更新", "", func() {
					on := a.Settings.AutoUpdate
					ui.Switch(c, &on).OnChange(func() {
						a.Settings.AutoUpdate = on
						a.Save()
					})
				})
				ui.Divider(c)
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
					ui.Column(c).Grow(1).Gap(1).Children(func() {
						ui.Text(c, "更新间隔").FontSize(13).Bold()
					})
					hours := float64(a.Settings.UpdateHours)
					ui.NumberInput(c, &hours, 1, 720, 1).Width(100).OnChange(func() {
						a.Settings.UpdateHours = int(hours)
						a.Save()
					})
				})
			})

			if u.UpdateCheck != nil {
				card(c, func() {
					cardHeader(c, groupSystem, iconDownload, "客户端更新", "")
					ui.Divider(c)
					settingRow(c, "自动检查更新", "每 10 分钟检查一次新版本", func() {
						on := u.UpdateAuto != nil && u.UpdateAuto()
						ui.Switch(c, &on).OnChange(func() {
							if u.UpdateSetAuto != nil {
								u.UpdateSetAuto(on)
							}
						})
					})
					ui.Divider(c)
					settingRow(c, "自动下载安装", "", func() {
						on := u.UpdateAutoDownload != nil && u.UpdateAutoDownload()
						ui.Switch(c, &on).OnChange(func() {
							if u.UpdateSetAutoDownload != nil {
								u.UpdateSetAutoDownload(on)
							}
						})
					})
					ui.Divider(c)
					kvRow(c, "当前版本", mygo.App.Version())
					if u.UpdateAvailable != nil {
						if v := u.UpdateAvailable(); v != "" {
							kvRow(c, "可用版本", "v"+strings.TrimPrefix(v, "v"))
						}
					}
					ui.Row(c).FillWidth().Gap(7).Children(func() {
						if actionButton(c, "检查更新", actSystem).Clicked() {
							u.UpdateCheck()
						}
						if ui.Button(c, "打开发布页").Clicked() {
							c.OpenURL("https://github.com/neko233-com/vpn233-client/releases")
						}
					})
				})
			}

			card(c, func() {
				cardHeader(c, groupRoute, iconServer, "内核", "")
				ui.Divider(c)
				kvRow(c, "版本", shortCoreVersion(a.CoreVersion))
				kvRow(c, "状态", map[bool]string{true: "运行中", false: "未运行"}[a.Running])
				kvRow(c, "控制器", fmt.Sprintf("127.0.0.1:%d", a.Settings.ControllerPort))
				kvRow(c, "路径", filepath.Join("core", "vpn233-engine.exe"))
				ui.Row(c).FillWidth().Gap(7).Children(func() {
					if actionButton(c, "重新释放内置引擎", actRoute).Clicked() {
						a.InstallCore()
					}
					if ui.Button(c, "打开数据目录").Clicked() {
						_ = mygo.Shell.OpenPath(a.DataDir)
					}
				})
			})

			card(c, func() {
				cardHeader(c, groupSystem, iconBolt, "关于", "")
				ui.Divider(c)
				ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
					ui.Text(c, "VPN233").FontSize(17).Bold()
					ui.Spacer(c).Grow(1)
					pill(c, mygo.App.Version(), t.TextMuted, t.SurfaceHover)
				})
				ui.Text(c, "vpn233-engine 桌面客户端 · GPL-3.0").FontSize(11).TextColor(t.TextMuted)
				ui.Row(c).FillWidth().Gap(7).Children(func() {
					if ui.Button(c, "官网").Clicked() {
						c.OpenURL("https://vpn.neko233.com")
					}
					if ui.Button(c, "GitHub").Clicked() {
						c.OpenURL("https://github.com/neko233-com/vpn233-client")
					}
				})
			})
		})
	})
}

func shortCoreVersion(v string) string {
	for _, field := range strings.Fields(v) {
		if len(field) > 1 && field[0] == 'v' && field[1] >= '0' && field[1] <= '9' {
			return field
		}
	}
	if v == "" {
		return "vpn233-engine"
	}
	return v
}