package ui

import (
	"fmt"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
)

func (u *UI) profiles(c *ui.Context) {
	t := c.Theme()
	a := u.A

	ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Text(c, fmt.Sprintf("%d 个订阅", len(a.Profiles))).FontSize(13).Bold()
		ui.Spacer(c).Grow(1)
		if a.Settings.AutoUpdate {
			pill(c, fmt.Sprintf("每 %d 小时自动更新", a.Settings.UpdateHours), t.Success, t.Success.Alpha(0.14))
		}
		if ui.Button(c, "全部更新").Clicked() {
			a.UpdateAll()
		}
		if ui.Button(c, "导入文件").Clicked() {
			go func() {
				paths, err := mygo.Dialog.Open(mygo.OpenDialogOptions{
					Parent: u.win,
					Title:  "导入 Clash / Mihomo 配置",
					Filters: []mygo.FileFilter{
						{Name: "Clash 配置", Extensions: []string{"yaml", "yml"}},
					},
				})
				if err == nil && len(paths) > 0 {
					a.ImportFile(paths[0])
				}
			}()
		}
		if ui.PrimaryButton(c, "添加订阅").Clicked() {
			u.addOpen = true
			u.addError = ""
		}
	})

	if len(a.Profiles) == 0 {
		card(c, func() {
			ui.Column(c).FillWidth().Center().Gap(8).Padding(24, 0).Children(func() {
				ui.Icon(c, iconLayers).FontSize(38).TextColor(t.TextMuted)
				ui.Text(c, "把订阅链接粘进来").FontSize(16).Bold()
				ui.Text(c, "VPN233 直接读取 Clash / Mihomo 的 YAML，不转格式、不改规则").FontSize(11).TextColor(t.TextMuted)
				if ui.PrimaryButton(c, "添加第一个订阅").Clicked() {
					u.addOpen = true
				}
			})
		})
		return
	}

	for _, p := range a.Profiles {
		p := p
		active := p.ID == a.ActiveID
		card(c, func() {
			ui.Row(c).FillWidth().Gap(16).AlignItems(ui.Center).Children(func() {
				ui.Column(c).Grow(1).Gap(5).Children(func() {
					ui.Row(c).Gap(8).AlignItems(ui.Center).Children(func() {
						ui.Text(c, p.Name).FontSize(15).Bold().SingleLine()
						if active {
							pill(c, "使用中", t.AccentText, t.Accent)
						}
						if p.Kind == "remote" {
							pill(c, "订阅", t.TextMuted, t.SurfaceHover)
						} else {
							pill(c, "本地", t.TextMuted, t.SurfaceHover)
						}
					})
					line := p.URL
					if line == "" {
						line = p.Path
					}
					ui.Text(c, trim(line, 96)).FontSize(10).TextColor(t.TextMuted).SingleLine()
					ui.Text(c, "更新于 "+shortTime(p.Updated)).FontSize(10).TextColor(t.TextMuted)
				})
				ui.Row(c).Gap(7).AlignItems(ui.Center).Children(func() {
					if p.Kind == "remote" {
						if ui.Button(c, "更新").Clicked() {
							a.UpdateProfile(p.ID)
						}
					} else {
						if ui.Button(c, "打开文件").Clicked() {
							_ = mygo.Shell.OpenPath(p.Path)
						}
					}
					if !active {
						if ui.PrimaryButton(c, "使用").Clicked() {
							a.UseProfile(p.ID)
						}
					}
					if ui.Button(c, "删除").Clicked() {
						u.delID = p.ID
						u.delOpen = true
					}
				})
			})
		})
	}
}
