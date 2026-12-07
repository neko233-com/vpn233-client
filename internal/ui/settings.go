package ui

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/neko233-com/vpn233-client/internal/sysproxy"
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
				cardHeader(c, iconShield, "系统", "开机与流量接管")
				ui.Divider(c)
				settingRow(c, "系统代理", "写入 Windows / macOS / Linux 的系统代理", func() {
					on := a.Settings.SystemProxy
					ui.Switch(c, &on).OnChange(func() { a.SetSystemProxy(on) })
				})
				ui.Divider(c)
				settingRow(c, "TUN 模式", "在网络层接管全部 TCP / UDP，需要管理员权限", func() {
					on := a.Settings.Tun
					ui.Switch(c, &on).OnChange(func() {
						if on && !sysproxy.IsElevated() {
							a.Notify("TUN 需要管理员权限，请以管理员身份重新打开 VPN233")
							return
						}
						a.Settings.Tun = on
						a.SetNetwork()
					})
				})
				ui.Divider(c)
				settingRow(c, "开机启动", "登录系统后自动打开 VPN233", func() {
					on := a.Settings.LaunchAtLogin
					ui.Switch(c, &on).OnChange(func() { a.SetStartup(on) })
				})
				ui.Divider(c)
				settingRow(c, "启动即连接", "打开应用后立刻启动内核", func() {
					on := a.Settings.AutoConnect
					ui.Switch(c, &on).OnChange(func() {
						a.Settings.AutoConnect = on
						a.Save()
					})
				})
			})

			card(c, func() {
				cardHeader(c, iconServer, "网络", "端口与内核参数")
				ui.Divider(c)
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
					ui.Column(c).Grow(1).Gap(1).Children(func() {
						ui.Text(c, "混合端口").FontSize(11).Bold()
						ui.Text(c, "HTTP 与 SOCKS5 共用，默认 7890").FontSize(9).TextColor(t.TextMuted)
					})
					ui.NumberInput(c, &u.portValue, 1, 65535, 1).Width(128)
					if ui.Button(c, "应用").Clicked() {
						a.Settings.MixedPort = int(u.portValue)
						a.SetNetwork()
					}
				})
				ui.Divider(c)
				kvRow(c, "控制端口", fmt.Sprintf("127.0.0.1:%d", a.Settings.ControllerPort))
				ui.Divider(c)
				settingRow(c, "允许局域网连接", "同一局域网的设备可以使用本机代理", func() {
					on := a.Settings.AllowLAN
					ui.Switch(c, &on).OnChange(func() {
						a.Settings.AllowLAN = on
						a.SetNetwork()
					})
				})
				ui.Divider(c)
				settingRow(c, "IPv6", "允许内核建立 IPv6 连接", func() {
					on := a.Settings.IPv6
					ui.Switch(c, &on).OnChange(func() {
						a.Settings.IPv6 = on
						a.SetNetwork()
					})
				})
				ui.Divider(c)
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
					ui.Column(c).Grow(1).Gap(1).Children(func() {
						ui.Text(c, "日志级别").FontSize(11).Bold()
						ui.Text(c, "写入 logs/core.log，也影响日志页").FontSize(9).TextColor(t.TextMuted)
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
					if ui.Segmented(c, &level, "静默", "错误", "信息", "调试").Width(230).Changed() {
						a.SetLogLevel([]string{"silent", "error", "info", "debug"}[level])
					}
				})
			})
		})

		ui.Column(c).Grow(1).MinWidth(400).MaxWidthPercent(100).Gap(14).Children(func() {
			card(c, func() {
				cardHeader(c, iconGear, "客户端", "打开应用时的样子")
				ui.Divider(c)
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
					ui.Column(c).Grow(1).Gap(1).Children(func() {
						ui.Text(c, "启动页").FontSize(11).Bold()
						ui.Text(c, "下次打开 VPN233 停在哪个页面").FontSize(9).TextColor(t.TextMuted)
					})
					ui.Select(c, &u.startPage, []string{"首页", "订阅", "节点", "测试", "地图", "连接", "规则", "日志", "进程", "设置"}).Width(124).OnChange(func() {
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
				cardHeader(c, iconLayers, "订阅", "自动更新")
				ui.Divider(c)
				settingRow(c, "自动更新", "按间隔检查远程订阅", func() {
					on := a.Settings.AutoUpdate
					ui.Switch(c, &on).OnChange(func() {
						a.Settings.AutoUpdate = on
						a.Save()
					})
				})
				ui.Divider(c)
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
					ui.Column(c).Grow(1).Gap(1).Children(func() {
						ui.Text(c, "更新间隔").FontSize(11).Bold()
						ui.Text(c, "以小时为单位").FontSize(9).TextColor(t.TextMuted)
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
					cardHeader(c, iconDownload, "客户端更新", "签名更新与自动安装")
					ui.Divider(c)
					settingRow(c, "自动检查更新", "启动后和每天检查 GitHub Release", func() {
						on := u.UpdateAuto != nil && u.UpdateAuto()
						ui.Switch(c, &on).OnChange(func() {
							if u.UpdateSetAuto != nil {
								u.UpdateSetAuto(on)
							}
						})
					})
					ui.Divider(c)
					settingRow(c, "自动下载安装", "发现新版本后静默下载，下次启动生效", func() {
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
						if ui.Button(c, "检查更新").Clicked() {
							u.UpdateCheck()
						}
						if ui.Button(c, "打开发布页").Clicked() {
							c.OpenURL("https://github.com/neko233-com/vpn233-client/releases")
						}
					})
				})
			}

			card(c, func() {
				cardHeader(c, iconServer, "内核", "mihomo 与控制器")
				ui.Divider(c)
				kvRow(c, "版本", shortCoreVersion(a.CoreVersion))
				kvRow(c, "状态", map[bool]string{true: "运行中", false: "未运行"}[a.Running])
				kvRow(c, "控制器", fmt.Sprintf("127.0.0.1:%d", a.Settings.ControllerPort))
				kvRow(c, "路径", filepath.Join("core", "mihomo.exe"))
				ui.Row(c).FillWidth().Gap(7).Children(func() {
					if ui.Button(c, "安装 / 更新内核").Clicked() {
						a.InstallCore()
					}
					if ui.Button(c, "打开数据目录").Clicked() {
						_ = mygo.Shell.OpenPath(a.DataDir)
					}
				})
			})

			card(c, func() {
				cardHeader(c, iconBolt, "关于", "VPN233")
				ui.Divider(c)
				ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
					ui.Text(c, "VPN233").FontSize(15).Bold()
					ui.Spacer(c).Grow(1)
					pill(c, mygo.App.Version(), t.TextMuted, t.SurfaceHover)
				})
				ui.Text(c, "Go + MyGo 写的 mihomo 桌面客户端。GPL-3.0。").FontSize(9).TextColor(t.TextMuted)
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
		return "v1.19.34"
	}
	return v
}
