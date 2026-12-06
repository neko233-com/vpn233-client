package ui

import (
	"fmt"
	"path/filepath"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/neko233-com/vpn233-client/internal/sysproxy"
)

func (u *UI) settings(c *ui.Context) {
	t := c.Theme()
	a := u.A

	if u.portValue == 0 {
		u.portValue = float64(a.Settings.MixedPort)
	}

	card(c, func() {
		panelTitle(c, "网络", "端口只监听本机，除非打开局域网")
		ui.Row(c).FillWidth().Gap(14).AlignItems(ui.End).Children(func() {
			ui.Column(c).Width(150).Children(func() {
				ui.NumberInput(c, &u.portValue, 1024, 65535, 1).Label("混合端口")
			})
			if ui.Button(c, "应用端口").Clicked() {
				a.Settings.MixedPort = int(u.portValue)
				a.SetNetwork()
			}
			ui.Text(c, fmt.Sprintf("HTTP / SOCKS5 共用 %d", int(u.portValue))).FontSize(10).TextColor(t.TextMuted)
		})
		lan := a.Settings.AllowLAN
		settingRow(c, "允许局域网", "其他设备通过 127.0.0.1 以外的地址连进来", func() {
			if ui.Switch(c, &lan).Changed() {
				a.Settings.AllowLAN = lan
				a.SetNetwork()
			}
		})
		ipv6 := a.Settings.IPv6
		settingRow(c, "IPv6", "允许内核使用 IPv6 解析与连接", func() {
			if ui.Switch(c, &ipv6).Changed() {
				a.Settings.IPv6 = ipv6
				a.SetNetwork()
			}
		})
		levels := []string{"silent", "error", "warning", "info", "debug"}
		idx := 3
		for i, l := range levels {
			if l == a.Settings.LogLevel {
				idx = i
			}
		}
		settingRow(c, "日志级别", "debug 会写入大量内容，排查问题时再开", func() {
			if ui.Segmented(c, &idx, "关闭", "错误", "警告", "信息", "调试").Changed() {
				a.SetLogLevel(levels[idx])
			}
		})
	})

	card(c, func() {
		panelTitle(c, "接管", "离开窗口后 VPN233 仍在托盘里工作")
		sys := a.Settings.SystemProxy
		settingRow(c, "系统代理", "把 Windows / macOS / GNOME 的 HTTP 代理指向本机端口", func() {
			if ui.Switch(c, &sys).Changed() {
				a.SetSystemProxy(sys)
			}
		})
		tun := a.Settings.Tun
		settingRow(c, "TUN 模式", "接管所有 TCP/UDP；需要管理员权限，重启内核后生效", func() {
			if ui.Switch(c, &tun).Changed() {
				if tun && !sysproxy.IsElevated() {
					tun = false
					a.Notify("TUN 需要管理员权限，请以管理员身份重新打开 VPN233")
					return
				}
				a.Settings.Tun = tun
				a.SetNetwork()
			}
		})
		login := false
		if u.win != nil {
			login = mygo.App.OpenAtLogin()
		}
		settingRow(c, "开机启动", "登录系统后自动打开 VPN233", func() {
			if ui.Switch(c, &login).Changed() {
				a.SetStartup(login)
				if err := mygo.App.SetOpenAtLogin(login); err != nil {
					a.Notify("开机启动设置失败：" + err.Error())
				}
			}
		})
		ac := a.Settings.AutoConnect
		settingRow(c, "启动即连接", "打开应用后自动使用当前订阅", func() {
			if ui.Switch(c, &ac).Changed() {
				a.Settings.AutoConnect = ac
				a.Save()
			}
		})
	})

	card(c, func() {
		panelTitle(c, "内核", "由 VPN233 管理，也可以换成自己的 mihomo")
		kvRow(c, "版本", firstNonEmpty(a.CoreVersion, "未安装"))
		kvRow(c, "位置", a.Core.BinPath)
		kvRow(c, "控制器", fmt.Sprintf("127.0.0.1:%d", a.Settings.ControllerPort))
		if a.Installing {
			ui.Progress(c, a.InstallProgress).FillWidth()
			ui.Text(c, fmt.Sprintf("正在下载内核 %.0f%%", a.InstallProgress*100)).FontSize(10).TextColor(t.TextMuted)
		}
		ui.Row(c).Gap(8).Children(func() {
			if !a.Installing {
				label := "安装内核"
				if a.CoreInstalled {
					label = "重新安装内核"
				}
				if ui.PrimaryButton(c, label).Clicked() {
					a.InstallCore()
				}
			}
			if ui.Button(c, "打开目录").Clicked() {
				_ = mygo.Shell.OpenPath(filepath.Dir(a.Core.BinPath))
			}
			if a.Running && ui.Button(c, "重启内核").Clicked() {
				a.Restart()
			}
		})
	})

	card(c, func() {
		panelTitle(c, "订阅", "远端配置会按间隔自动拉取")
		au := a.Settings.AutoUpdate
		settingRow(c, "自动更新", "启动时和后台都会检查", func() {
			if ui.Switch(c, &au).Changed() {
				a.Settings.AutoUpdate = au
				a.Save()
			}
		})
		hours := a.Settings.UpdateHours
		opts := []int{6, 12, 24, 48}
		idx := 1
		for i, h := range opts {
			if h == hours {
				idx = i
			}
		}
		settingRow(c, "更新间隔", "越短越新，流量也越多", func() {
			if ui.Segmented(c, &idx, "6 小时", "12 小时", "24 小时", "48 小时").Changed() {
				a.Settings.UpdateHours = opts[idx]
				a.Save()
			}
		})
	})

	card(c, func() {
		panelTitle(c, "关于", "")
		kvRow(c, "VPN233", mygo.App.Version())
		kvRow(c, "协议", "GPL-3.0 · 仅作代理客户端，不提供任何节点")
		ui.Row(c).Gap(8).Children(func() {
			if ui.Button(c, "GitHub 仓库").Clicked() {
				c.OpenURL("https://github.com/neko233-com/vpn233-client")
			}
			if ui.Button(c, "下载页").Clicked() {
				c.OpenURL("https://vpn.neko233.com")
			}
			ui.Spacer(c).Grow(1)
			ui.Text(c, "mihomo core "+a.CoreVersion).FontSize(10).TextColor(t.TextMuted)
		})
	})
}
