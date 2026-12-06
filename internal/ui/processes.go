package ui

import (
	"fmt"
	"os"
	"runtime"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/neko233-com/vpn233-client/internal/proc"
)

func (u *UI) processes(c *ui.Context) {
	t := c.Theme()
	a := u.A
	corePID := a.Core.PID()
	coreRunning := a.Core.Running()
	coreStarted := a.Core.StartedAt()
	coreMem := proc.Memory(corePID)

	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
		ui.Column(c).Gap(1).Children(func() {
			ui.Text(c, fmt.Sprintf("%d 个后台进程", processCount(coreRunning))).FontSize(12).Bold()
			ui.Text(c, "关窗口只隐藏到托盘；退出 VPN233 才会停内核并还原系统代理").FontSize(9).TextColor(t.TextMuted).SingleLine()
		})
		ui.Spacer(c).Grow(1)
		if ui.Button(c, "打开数据目录").Clicked() {
			_ = mygo.Shell.OpenPath(a.DataDir)
		}
		if ui.Button(c, "退出 VPN233").TextColor(t.Danger).Clicked() {
			u.exitOpen = true
		}
	})

	cols := 2
	if u.contentWidth(c) < 720 {
		cols = 1
	}
	ui.Grid(c).FillWidth().Columns(cols).Gap(12).Children(func() {
		u.processCard(c, "VPN233", "桌面客户端", os.Getpid(), u.bootedAt, proc.Memory(os.Getpid()), true, func() {
			if u.win != nil {
				if ui.Button(c, "隐藏到托盘").Clicked() {
					u.win.Hide()
				}
			}
			if ui.Button(c, "退出应用").TextColor(t.Danger).Clicked() {
				u.exitOpen = true
			}
		})

		u.processCard(c, "mihomo", "代理内核 "+shortCoreVersion(a.CoreVersion), corePID, coreStarted, coreMem, coreRunning, func() {
			if coreRunning {
				if ui.Button(c, "结束内核").TextColor(t.Danger).Disabled(a.Busy).Clicked() {
					u.killOpen = true
				}
				if ui.Button(c, "重启内核").Disabled(a.Busy || a.ActiveID == "").Clicked() {
					a.Restart()
				}
			} else {
				if ui.PrimaryButton(c, "启动内核").Disabled(a.Busy || a.ActiveID == "").Clicked() {
					a.Start()
				}
			}
		})
	})

	card(c, func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Icon(c, iconServer).FontSize(14).TextColor(t.TextMuted)
			ui.Text(c, "运行环境").FontSize(11).Bold()
			ui.Spacer(c).Grow(1)
			pill(c, runtime.GOOS+"/"+runtime.GOARCH, t.TextMuted, t.SurfaceHover)
		})
		ui.Divider(c)
		kvRow(c, "VPN233", mygo.App.Version())
		kvRow(c, "数据目录", trim(a.DataDir, 72))
		kvRow(c, "内核路径", trim(a.Core.BinPath, 72))
		kvRow(c, "内核版本", shortCoreVersion(a.CoreVersion))
	})

	card(c, func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
			ui.Icon(c, iconProcess).FontSize(14).TextColor(t.TextMuted)
			ui.Text(c, "后台进程说明").FontSize(11).Bold()
		})
		ui.Text(c, "mihomo 由 VPN233 启动并托管；结束内核会立即中断代理，但不会退出 VPN233。退出 VPN233 会先停止内核，再还原系统代理并结束本进程。").FontSize(9).TextColor(t.TextMuted).Wrap()
	})

	if u.killOpen {
		switch ui.AlertDialogWith(c, &u.killOpen, "结束 mihomo？", "当前连接会立刻断开，VPN233 仍保持运行，可以重新启动内核。",
			ui.AlertButton{Label: "取消"},
			ui.AlertButton{Label: "结束内核", Destructive: true}) {
		case 1:
			a.Stop()
		}
	}
	if u.exitOpen {
		switch ui.AlertDialogWith(c, &u.exitOpen, "退出 VPN233？", "会停止 mihomo、还原系统代理并结束 VPN233 进程。",
			ui.AlertButton{Label: "取消"},
			ui.AlertButton{Label: "退出", Destructive: true}) {
		case 1:
			mygo.App.Quit()
		}
	}
}

func (u *UI) processCard(c *ui.Context, name, role string, pid int, started time.Time, memory int64, running bool, actions func()) {
	t := c.Theme()
	status := "未运行"
	statusColor := t.TextMuted
	if running {
		status = "运行中"
		statusColor = t.Success
	}
	ui.Column(c.Key("process-"+name)).FillWidth().Background(t.Surface).Border(1, t.Border).Radius(8).Padding(14).Gap(10).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(10).Children(func() {
			ui.Column(c).Size(30, 30).Radius(6).Background(t.SurfaceHover).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
				ui.Icon(c, iconProcess).FontSize(15).TextColor(t.Text)
			})
			ui.Column(c).Grow(1).Gap(1).Children(func() {
				ui.Text(c, name).FontSize(13).Bold().SingleLine()
				ui.Text(c, role).FontSize(9).TextColor(t.TextMuted).SingleLine()
			})
			pill(c, status, statusColor, statusColor.Alpha(0.13))
		})
		ui.Divider(c)
		processKV(c, "PID", func() string {
			if pid > 0 {
				return fmt.Sprintf("%d", pid)
			}
			return "—"
		}())
		processKV(c, "内存", func() string {
			if memory > 0 {
				return formatBytes(memory)
			}
			return "—"
		}())
		processKV(c, "运行时长", func() string {
			if started.IsZero() {
				return "—"
			}
			return shortDuration(time.Since(started))
		}())
		processKV(c, "启动时间", func() string {
			if started.IsZero() {
				return "—"
			}
			return started.Format("2006-01-02 15:04:05")
		}())
		ui.Row(c).FillWidth().Gap(6).Children(actions)
	})
}

func processKV(c *ui.Context, key, value string) {
	t := c.Theme()
	ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
		ui.Text(c, key).FontSize(9).TextColor(t.TextMuted)
		ui.Spacer(c).Grow(1)
		ui.Text(c, value).FontSize(10).SingleLine()
	})
}

func processCount(coreRunning bool) int {
	if coreRunning {
		return 2
	}
	return 1
}

func shortDuration(d time.Duration) string {
	if d < 0 {
		return "—"
	}
	if d < time.Minute {
		return fmt.Sprintf("%d 秒", int(d.Seconds()))
	}
	if d < time.Hour {
		return fmt.Sprintf("%d 分 %02d 秒", int(d.Minutes()), int(d.Seconds())%60)
	}
	return fmt.Sprintf("%d 时 %02d 分", int(d.Hours()), int(d.Minutes())%60)
}
