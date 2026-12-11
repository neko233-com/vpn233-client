package ui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/neko233-com/vpn233-client/internal/app"
	"github.com/neko233-com/vpn233-client/internal/profile"
)

var profileSortOptions = []string{"默认", "名称", "更新时间", "到期"}

// sortProfiles orders the grid in place. "默认" keeps the add order so the
// cards do not jump around while a subscription updates.
func sortProfiles(list []profile.Profile, mode string) {
	switch mode {
	case "名称":
		sort.SliceStable(list, func(i, j int) bool {
			return strings.ToLower(list[i].Name) < strings.ToLower(list[j].Name)
		})
	case "更新时间":
		sort.SliceStable(list, func(i, j int) bool { return list[i].Updated.After(list[j].Updated) })
	case "到期":
		sort.SliceStable(list, func(i, j int) bool {
			a, b := list[i].Expire, list[j].Expire
			if (a > 0) != (b > 0) {
				return a > 0
			}
			return a < b
		})
	}
}

func (u *UI) profiles(c *ui.Context) {
	t := c.Theme()
	a := u.A

	ui.Row(c).FillWidth().Gap(8).AlignItems(ui.Center).Children(func() {
		ui.Text(c, fmt.Sprintf("%d 个订阅", len(a.Profiles))).FontSize(14).Bold()
		ui.Spacer(c).Grow(1)
		if len(a.Profiles) > 1 {
			ui.Select(c, &u.profSort, profileSortOptions).Width(104)
		}
		if actionButton(c, "全部更新", actRoute).Clicked() {
			a.UpdateAll()
		}
		if actionButton(c, "导入文件", actSystem).Clicked() {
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
		// One click from an existing Verge install: same node list, same rules.
		if app.ClashVergeConfig() != "" {
			if actionButton(c, "从 Clash Verge 导入", actSystem).Clicked() {
				a.ImportFromClashVerge()
			}
		}
		if ui.PrimaryButton(c, "添加订阅").Clicked() {
			u.addOpen = true
			u.addError = ""
		}
	})

	if len(a.Profiles) == 0 {
		card(c, func() {
			ui.Column(c).FillWidth().Center().Gap(7).Padding(26, 0).Children(func() {
				ui.Icon(c, iconLayers).FontSize(38).TextColor(groupTone(c, groupRoute).Base)
				ui.Text(c, "把订阅链接粘进来").FontSize(17).Bold()
				if ui.PrimaryButton(c, "添加第一个订阅").Clicked() {
					u.addOpen = true
				}
			})
		})
		return
	}

	cols := 2
	if u.contentWidth(c) < 680 {
		cols = 1
	}
	list := append([]profile.Profile(nil), a.Profiles...)
	sortProfiles(list, u.profSort)
	ui.Grid(c).FillWidth().Columns(cols).Gap(12).Children(func() {
		for _, p := range list {
			p := p
			active := p.ID == a.ActiveID
			routeTone := groupTone(c, groupRoute)
			systemTone := groupTone(c, groupSystem)
			ownTone := routeTone
			if p.Kind != "remote" {
				ownTone = systemTone
			}
			border := t.Border
			bg := t.Surface
			edge := ownTone.Base.Alpha(0.6)
			if active {
				border = routeTone.Base.Alpha(0.45)
				bg = routeTone.Soft.Alpha(0.5)
				edge = routeTone.Base
			}
			ui.Row(c.Key("profile-"+p.ID)).FillWidth().Background(bg).Border(1, border).Radius(10).Clip().Children(func() {
				rail(c, edge)
				ui.Column(c).Grow(1).Padding(11, 12).Gap(6).Children(func() {
					ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(7).Children(func() {
						ui.Icon(c, iconLayers).FontSize(15).TextColor(ownTone.Base)
						ui.Text(c, p.Name).FontSize(15).Bold().SingleLine().Grow(1)
						if active {
							pill(c, "使用中", routeTone.On, routeTone.Base)
						}
						if p.Kind == "remote" {
							tag(c, "订阅", routeTone)
						} else {
							tag(c, "本地", systemTone)
						}
					})

					ui.Text(c, profileSource(p)).FontSize(11).TextColor(t.TextMuted).SingleLine()

					if p.Kind == "remote" {
						ui.Row(c).FillWidth().Gap(6).AlignItems(ui.Center).Children(func() {
							ui.Icon(c, iconRefresh).FontSize(12).TextColor(systemTone.Base)
							ui.Text(c, "自动更新").FontSize(10).TextColor(t.TextMuted)
							on := p.AutoUpdate
							ui.Switch(c, &on).OnChange(func() {
								a.ConfigureProfile(p.ID, on, p.IntervalHours)
							})
							interval := intervalLabel(p.IntervalHours)
							ui.Select(c, &interval, intervalOptions).Width(92).Disabled(!p.AutoUpdate).OnChange(func() {
								a.ConfigureProfile(p.ID, p.AutoUpdate, parseInterval(interval))
							})
							ui.Spacer(c).Grow(1)

						})
					}

					if p.Total > 0 {
						used := p.Used()
						ratio := float64(used) / float64(p.Total)
						usedTone := usageTone(c, ratio)
						ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
							ui.Icon(c, iconSignal).FontSize(12).TextColor(usedTone.Base)
							ui.Spacer(c).Width(4)
							ui.Text(c, formatBytes(used)+" / "+formatBytes(p.Total)).FontSize(11).TextColor(t.Text)
							ui.Spacer(c).Grow(1)
							pill(c, fmt.Sprintf("%.1f%%", ratio*100), usedTone.Base, usedTone.Soft)
						})
						progressBar(c, ratio, usedTone)
					} else if p.Traffic != "" {
						ui.Row(c).FillWidth().Gap(4).AlignItems(ui.Center).Children(func() {
							ui.Icon(c, iconSignal).FontSize(12).TextColor(t.TextMuted)
							ui.Text(c, p.Traffic).FontSize(11).TextColor(t.TextMuted)
						})
					}

					ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
						ui.Icon(c, iconClock).FontSize(11).TextColor(t.TextMuted)
						ui.Spacer(c).Width(3)
						ui.Text(c, "更新 "+shortTime(p.Updated)).FontSize(10).TextColor(t.TextMuted)
						ui.Spacer(c).Grow(1)
						if p.Expire > 0 {
							ui.Text(c, "到期 "+time.Unix(p.Expire, 0).Format("2006-01-02")).FontSize(10).TextColor(expireColor(c, p.Expire))
						}
					})

					ui.Divider(c)
					ui.Row(c).FillWidth().Gap(6).Children(func() {
						if p.Kind == "remote" {
							if actionButton(c, "更新", actRoute).Clicked() {
								a.UpdateProfile(p.ID)
							}
						} else {
							if ui.Button(c, "打开").Clicked() {
								_ = mygo.Shell.OpenPath(p.Path)
							}
						}
						if !active {
							if ui.PrimaryButton(c, "使用").Clicked() {
								a.UseProfile(p.ID)
							}
						}
						ui.Spacer(c).Grow(1)
						if p.URL != "" {
							if ui.Button(c, "复制").Clicked() {
								c.WriteClipboard(p.URL)
								a.Notify("订阅地址已复制")
							}
						}
						if actionButton(c, "删除", actDanger).Clicked() {
							u.delID = p.ID
							u.delOpen = true
						}
					})
				})
			})
		}
	})
}

var intervalOptions = []string{"6 小时", "12 小时", "24 小时", "3 天", "7 天"}

func intervalLabel(hours int) string {
	switch hours {
	case 6:
		return "6 小时"
	case 12:
		return "12 小时"
	case 72:
		return "3 天"
	case 168:
		return "7 天"
	default:
		return "24 小时"
	}
}

func parseInterval(label string) int {
	switch label {
	case "6 小时":
		return 6
	case "12 小时":
		return 12
	case "3 天":
		return 72
	case "7 天":
		return 168
	default:
		return 24
	}
}
