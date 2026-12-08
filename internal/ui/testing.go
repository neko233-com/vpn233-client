package ui

import (
	"context"
	"fmt"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/neko233-com/vpn233-client/internal/app"
)

type serviceState struct {
	Target  app.ServiceTarget
	Result  app.ServiceResult
	Testing bool
}

func newServiceStates() map[string]*serviceState {
	m := make(map[string]*serviceState, len(app.ServiceTargets))
	for _, target := range app.ServiceTargets {
		m[target.ID] = &serviceState{Target: target}
	}
	return m
}

func (u *UI) serviceTests(c *ui.Context) {
	t := c.Theme()
	a := u.A

	if a.Running && !u.testStarted && !u.anyTesting() {
		u.testStarted = true
		u.runServiceTests(nil)
	}

	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
		ui.Text(c, fmt.Sprintf("%d 个服务", len(app.ServiceTargets))).FontSize(12).Bold()
		if a.Running {
			pill(c, "经当前节点", t.Success, t.Success.Alpha(0.13))
		} else {
			pill(c, "内核未就绪", t.TextMuted, t.SurfaceHover)
		}
		if a.Node != "" {
			routeTone := groupTone(c, groupRoute)
			pill(c, a.Node, routeTone.Base, routeTone.Soft)
		}
		ui.Spacer(c).Grow(1)
		label := "全部测试"
		if u.testingAll {
			label = "测试中…"
		}
		if ui.PrimaryButton(c, label).Disabled(!a.Running || u.anyTesting()).Clicked() {
			u.runServiceTests(nil)
		}
	})

	if !a.Running {
		card(c, func() {
			ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(9).Children(func() {
				ui.Icon(c, iconTest).FontSize(18).TextColor(groupTone(c, groupRoute).Base)
				ui.Column(c).Grow(1).Gap(1).Children(func() {
					ui.Text(c, "先选一个节点").FontSize(12).Bold()
					ui.Text(c, "测试会经当前混合端口发出；没有节点时不会请求任何服务").FontSize(9).TextColor(t.TextMuted)
				})
				if ui.Button(c, "去节点页").Clicked() {
					u.Page = PageProxies
				}
			})
		})
	}

	ui.Grid(c).FillWidth().Columns(u.columns(c, 900, 640)).Gap(12).Children(func() {
		for _, target := range app.ServiceTargets {
			s := u.testStates[target.ID]
			if s == nil {
				continue
			}
			border := t.Border
			if s.Testing {
				border = groupTone(c, groupRoute).Base.Alpha(0.45)
			} else if s.Result.Reachable() {
				border = t.Success.Alpha(0.28)
			}
			ui.Column(c.Key("service-"+target.ID)).FillWidth().Background(t.Surface).Border(1, border).Radius(10).Padding(12).Gap(8).Children(func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
					ui.Column(c).Size(30, 30).Radius(8).Background(groupTone(c, groupRoute).Soft).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
						ui.Text(c, serviceInitial(target.Name)).FontSize(12).Bold().TextColor(groupTone(c, groupRoute).Base)
					})
					ui.Column(c).Grow(1).Gap(0).Children(func() {
						ui.Text(c, target.Name).FontSize(13).Bold().SingleLine()
						ui.Text(c, app.ServiceHost(target)).FontSize(9).TextColor(t.TextMuted).SingleLine()
					})
					servicePill(c, s)
				})

				ui.Row(c).FillWidth().AlignItems(ui.End).Children(func() {
					if s.Testing {
						ui.Text(c, "正在请求…").FontSize(11).TextColor(t.TextMuted)
					} else if s.Result.CheckedAt.IsZero() {
						ui.Text(c, "尚未测试").FontSize(11).TextColor(t.TextMuted)
					} else {
						ui.Text(c, fmt.Sprintf("%d", s.Result.Latency.Milliseconds())).FontSize(19).Bold().TextColor(serviceColor(c, s))
						ui.Text(c, " ms").FontSize(9).TextColor(t.TextMuted)
						ui.Spacer(c).Grow(1)
						ui.Text(c, serviceCode(s)).FontSize(9).TextColor(t.TextMuted)
					}
				})

				ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
					label := "—"
					if !s.Result.CheckedAt.IsZero() {
						label = s.Result.CheckedAt.Format("15:04:05")
					}
					ui.Text(c, "上次测试 "+label).FontSize(8).TextColor(t.TextMuted).SingleLine()
					ui.Spacer(c).Grow(1)
					if ui.Button(c, "重测").Disabled(!a.Running || s.Testing).Clicked() {
						u.runServiceTests([]string{target.ID})
					}
				})
			})
		}
	})
}

func (u *UI) anyTesting() bool {
	if u.testingAll {
		return true
	}
	for _, s := range u.testStates {
		if s.Testing {
			return true
		}
	}
	return false
}

func (u *UI) runServiceTests(ids []string) {
	if !u.A.Running || u.A.Post == nil {
		return
	}
	all := len(ids) == 0
	if all {
		if u.testingAll {
			return
		}
		u.testingAll = true
	}
	targets := make([]app.ServiceTarget, 0, len(ids))
	for _, target := range app.ServiceTargets {
		if all || containsID(ids, target.ID) {
			s := u.testStates[target.ID]
			if s == nil || s.Testing {
				continue
			}
			s.Testing = true
			s.Result = app.ServiceResult{}
			targets = append(targets, target)
		}
	}
	if len(targets) == 0 {
		if all {
			u.testingAll = false
		}
		return
	}
	port := u.A.Settings.MixedPort
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
		defer cancel()
		_ = app.ProbeAllStream(ctx, port, targets, func(result app.ServiceResult) {
			u.A.Post(func() {
				if s := u.testStates[result.Target.ID]; s != nil {
					s.Result = result
					s.Testing = false
				}
			})
		})
		u.A.Post(func() {
			if all {
				u.testingAll = false
			}
		})
	}()
}

func containsID(ids []string, id string) bool {
	for _, v := range ids {
		if v == id {
			return true
		}
	}
	return false
}

func serviceInitial(name string) string {
	if name == "" {
		return "?"
	}
	return name[:1]
}

func servicePill(c *ui.Context, s *serviceState) {
	t := c.Theme()
	switch {
	case s.Testing:
		pill(c, "测试中", t.Warning, t.Warning.Alpha(0.13))
	case s.Result.CheckedAt.IsZero():
		pill(c, "待测试", t.TextMuted, t.SurfaceHover)
	case s.Result.Reachable():
		if s.Result.StatusCode >= 400 {
			pill(c, "有响应", t.Warning, t.Warning.Alpha(0.13))
			return
		}
		pill(c, "可访问", t.Success, t.Success.Alpha(0.13))
	default:
		pill(c, "失败", t.Danger, t.Danger.Alpha(0.13))
	}
}

func serviceColor(c *ui.Context, s *serviceState) ui.Color {
	t := c.Theme()
	if s.Result.Reachable() {
		if s.Result.Latency > 1200*time.Millisecond {
			return t.Warning
		}
		return t.Success
	}
	return t.Danger
}

func serviceCode(s *serviceState) string {
	if s.Result.StatusCode > 0 {
		return fmt.Sprintf("HTTP %d", s.Result.StatusCode)
	}
	if s.Result.Err != "" {
		return s.Result.Err
	}
	return "—"
}
