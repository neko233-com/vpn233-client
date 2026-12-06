package ui

import (
	"fmt"
	"sort"

	"github.com/egoist/mygo/ui"
	"github.com/neko233-com/vpn233-client/internal/app"
	"github.com/neko233-com/vpn233-client/internal/geo"
)

const (
	mapCols   = 120
	mapRows   = 47
	mapLatTop = 82.5
	mapLatBot = -55.5
)

type mapCluster struct {
	Place   geo.Place
	Nodes   []app.NodeInfo
	Best    int
	Current bool
}

func (cl mapCluster) bestNode() app.NodeInfo {
	best := cl.Nodes[0]
	for _, n := range cl.Nodes[1:] {
		if n.Delay > 0 && (best.Delay <= 0 || n.Delay < best.Delay) {
			best = n
		}
	}
	return best
}

func (u *UI) mapClusters() ([]mapCluster, int, int) {
	nodes := u.A.Nodes()
	byKey := map[string]*mapCluster{}
	located, unknown := 0, 0
	for _, n := range nodes {
		if geo.IsSynthetic(n.Name) {
			continue
		}
		p, ok := geo.Locate(n.Name)
		if !ok {
			unknown++
			continue
		}
		located++
		cl := byKey[p.Key]
		if cl == nil {
			cl = &mapCluster{Place: p}
			byKey[p.Key] = cl
		}
		cl.Nodes = append(cl.Nodes, n)
		if n.Current {
			cl.Current = true
		}
	}
	out := make([]mapCluster, 0, len(byKey))
	for _, cl := range byKey {
		for _, n := range cl.Nodes {
			if n.Delay > 0 && (cl.Best <= 0 || n.Delay < cl.Best) {
				cl.Best = n.Delay
			}
		}
		out = append(out, *cl)
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Current != out[j].Current {
			return out[i].Current
		}
		if len(out[i].Nodes) != len(out[j].Nodes) {
			return len(out[i].Nodes) > len(out[j].Nodes)
		}
		return out[i].Place.City < out[j].Place.City
	})
	return out, located, unknown
}

func (u *UI) worldMap(c *ui.Context) {
	t := c.Theme()
	a := u.A
	m := mapColors(c)
	clusters, located, unknown := u.mapClusters()
	if u.mapRegion == "" && len(clusters) > 0 {
		u.mapRegion = clusters[0].Place.Key
	}
	var selected *mapCluster
	for i := range clusters {
		if clusters[i].Place.Key == u.mapRegion {
			selected = &clusters[i]
			break
		}
	}

	ui.Row(c).Fill().Gap(14).Children(func() {
		ui.Column(c).Grow(1).FillHeight().Gap(10).Children(func() {
			mapCard := ui.Column(c).Grow(1).FillWidth().Background(m.Background).Border(1, m.Border).Radius(10).Clip().Children(func() {
				ui.Row(c).FillWidth().Padding(14, 12).Gap(8).AlignItems(ui.Center).Children(func() {
					ui.Column(c).Gap(0).Children(func() {
						ui.Text(c, "全球节点").FontSize(13).Bold().TextColor(m.Text)
						ui.Text(c, "节点位置按名称与地区编码解析，未识别的节点归入其他").FontSize(9).TextColor(m.Muted)
					})
					ui.Spacer(c).Grow(1)
					darkPill(c, fmt.Sprintf("%d 个地区", len(clusters)), m.Accent)
					darkPill(c, fmt.Sprintf("%d 个节点", located), m.Text)
				})
				ui.Column(c).Grow(1).FillWidth().Draw(func(p *ui.Painter, r ui.Rect) {
					drawWorld(p, r, clusters, u.mapRegion, m)
				})
				ui.Row(c).FillWidth().Padding(14, 10).Gap(12).AlignItems(ui.Center).Children(func() {
					mapLegend(c, m)
					ui.Spacer(c).Grow(1)
					ui.Text(c, "再次点击地区切换最快节点").FontSize(8).TextColor(m.Faint)
				})
			})
			mapCard.Grow(1)

			ui.Row(c).FillWidth().Gap(8).Children(func() {
				statTile(c, iconGlobe, "覆盖地区", fmt.Sprintf("%d", len(clusters)), "按城市聚合", t.Accent)
				statTile(c, iconServer, "已定位节点", fmt.Sprintf("%d", located), "来自订阅", t.TextMuted)
				statTile(c, iconPin, "未定位节点", fmt.Sprintf("%d", unknown), "名称没有城市信息", t.TextMuted)
			})
		})

		ui.Column(c).Width(286).FillHeight().Gap(10).Children(func() {
			panel := ui.Column(c).Grow(1).FillWidth().Background(t.Surface).Border(1, t.Border).Radius(10).Padding(12).Gap(8).Children(func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
					ui.Column(c).Gap(0).Children(func() {
						ui.Text(c, "节点分布").FontSize(13).Bold()
						ui.Text(c, "点一次预览，再点一次切换").FontSize(9).TextColor(t.TextMuted)
					})
					ui.Spacer(c).Grow(1)
					ui.Text(c, fmt.Sprintf("%d", located)).FontSize(11).Bold().TextColor(t.Accent)
				})
				ui.Divider(c)
				if len(clusters) == 0 {
					ui.Column(c).Fill().Center().Gap(5).Children(func() {
						ui.Icon(c, iconGlobe).FontSize(28).TextColor(t.TextMuted)
						ui.Text(c, "还没有可定位的节点").FontSize(11).Bold()
						ui.Text(c, "连接后，名称里带城市或国家的节点会出现在这里").FontSize(9).TextColor(t.TextMuted)
						if ui.PrimaryButton(c, "去添加订阅").Clicked() {
							u.Page = PageProfiles
						}
					})
					return
				}
				ui.Scroll(c).Grow(1).Children(func() {
					ui.Column(c).Gap(3).FillWidth().Children(func() {
						for _, cl := range clusters {
							cl := cl
							active := cl.Place.Key == u.mapRegion
							bg := ui.Transparent
							border := ui.Transparent
							if active {
								bg = t.Accent.Alpha(0.10)
								border = t.Accent.Alpha(0.35)
							}
							row := ui.Column(c.Key("map-"+cl.Place.Key)).FillWidth().Background(bg).Border(1, border).Radius(8).Padding(7, 8).Gap(2).Children(func() {
								ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(7).Children(func() {
									codeBadge(c, cl.Place.Code, active)
									ui.Column(c).Grow(1).Gap(0).Children(func() {
										ui.Text(c, cl.Place.City).FontSize(11).Bold().SingleLine()
										ui.Text(c, cl.Place.Country).FontSize(8).TextColor(t.TextMuted).SingleLine()
									})
									if cl.Current {
										pill(c, "当前", t.AccentText, t.Accent)
									} else {
										ui.Text(c, fmt.Sprintf("%d", len(cl.Nodes))).FontSize(9).TextColor(t.TextMuted)
									}
									ui.Text(c, delayText(cl.Best)).FontSize(9).TextColor(delayColor(c, cl.Best)).Width(48).TextAlign(ui.End)
								})
							})
							if !active && row.Hovered() {
								row.Background(t.SurfaceHover)
							}
							if row.Clicked() {
								if u.mapRegion == cl.Place.Key && len(cl.Nodes) > 0 {
									a.SelectNodeAnywhere(cl.bestNode().Name)
								} else {
									u.mapRegion = cl.Place.Key
								}
							}
						}
					})
				})
				if unknown > 0 {
					ui.Divider(c)
					ui.Text(c, fmt.Sprintf("%d 个节点没有可识别的位置", unknown)).FontSize(9).TextColor(t.TextMuted)
				}
			})
			panel.Grow(1)

			card(c, func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
					ui.Text(c, "当前出口").FontSize(10).TextColor(t.TextMuted)
					ui.Spacer(c).Grow(1)
					if selected != nil && selected.Current {
						pill(c, "地图已定位", t.Success, t.Success.Alpha(0.12))
					}
				})
				ui.Text(c, firstNonEmpty(a.Node, "未选择节点")).FontSize(13).Bold().SingleLine()
				ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
					ui.Text(c, firstNonEmpty(a.PrimaryGroup, "—")).FontSize(9).TextColor(t.TextMuted).SingleLine()
					ui.Spacer(c).Grow(1)
					ui.Text(c, delayText(a.NodeDelay)).FontSize(10).TextColor(delayColor(c, a.NodeDelay))
				})
			})
		})
	})
}

func codeBadge(c *ui.Context, code string, active bool) {
	t := c.Theme()
	bg := t.SurfaceHover
	fg := t.TextMuted
	if active {
		bg = t.Accent
		fg = t.AccentText
	}
	ui.Column(c).Width(30).Height(22).Radius(5).Background(bg).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
		ui.Text(c, code).FontSize(8).Bold().TextColor(fg).LetterSpacing(0.4)
	})
}

func darkPill(c *ui.Context, label string, color ui.Color) {
	ui.Text(c, label).FontSize(9).TextColor(color).Background(color.Alpha(0.12)).Padding(3, 8).Radius(20).SingleLine()
}

func mapLegend(c *ui.Context, m mapPalette) {
	items := []struct {
		label string
		color ui.Color
	}{
		{"<150ms", m.Fast},
		{"<350ms", m.Warning},
		{">350ms", m.Slow},
		{"未测速", m.Unknown},
	}
	for _, it := range items {
		ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
			dot(c, it.color, 5)
			ui.Text(c, it.label).FontSize(8).TextColor(m.LegendText)
		})
	}
}

func drawWorld(p *ui.Painter, r ui.Rect, clusters []mapCluster, selectedKey string, m mapPalette) {
	grid := m.Grid.Alpha(m.GridAlpha)
	for lon := -150.0; lon < 180; lon += 30 {
		x := mapX(r, lon)
		p.Line(x, r.Y, x, r.Y+r.H, 1, grid)
	}
	for lat := -30.0; lat <= 60; lat += 30 {
		y := mapY(r, lat)
		p.Line(r.X, y, r.X+r.W, y, 1, grid)
	}

	// Land dots.
	base := m.Land.Alpha(m.LandAlpha)
	cellW := r.W / mapCols
	cellH := r.H / mapRows
	radius := cellW * 0.20
	if cellH*0.20 < radius {
		radius = cellH * 0.20
	}
	if radius < 1 {
		radius = 1
	}
	for row := 0; row < mapRows && row < len(worldLand); row++ {
		for col := 0; col < mapCols; col++ {
			word := 0
			if col >= 64 {
				word = 1
			}
			if worldLand[row][word]&(1<<uint(col%64)) == 0 {
				continue
			}
			x := r.X + (float32(col)+0.5)*cellW
			y := r.Y + (float32(row)+0.5)*cellH
			p.Fill(ui.Rect{X: x - radius, Y: y - radius, W: radius * 2, H: radius * 2}, base, radius)
		}
	}

	// Markers, one per city.
	for _, cl := range clusters {
		x := mapX(r, cl.Place.Lon)
		y := mapY(r, cl.Place.Lat)
		col := delayForMap(cl.Best, m)
		active := cl.Place.Key == selectedKey
		if active {
			p.Fill(ui.Rect{X: x - 16, Y: y - 16, W: 32, H: 32}, col.Alpha(0.07), 16)
			p.Fill(ui.Rect{X: x - 10, Y: y - 10, W: 20, H: 20}, col.Alpha(0.12), 10)
			p.Stroke(ui.Rect{X: x - 13, Y: y - 13, W: 26, H: 26}, m.Selection.Alpha(0.55), 13, 1)
		}
		if cl.Current {
			p.Fill(ui.Rect{X: x - 9, Y: y - 9, W: 18, H: 18}, col.Alpha(0.15), 9)
			p.Stroke(ui.Rect{X: x - 8, Y: y - 8, W: 16, H: 16}, m.White.Alpha(0.85), 8, 1.2)
		}
		p.Fill(ui.Rect{X: x - 3.4, Y: y - 3.4, W: 6.8, H: 6.8}, col, 3.4)
		if len(cl.Nodes) > 1 {
			p.Text(x+6, y-6, fmt.Sprintf("%d", len(cl.Nodes)), 8, m.White.Alpha(0.55))
		}
		if active {
			p.Text(x+8, y+12, cl.Place.City, 9, m.Selection)
		}
	}
}

func delayForMap(ms int, m mapPalette) ui.Color {
	switch {
	case ms <= 0:
		return m.Unknown
	case ms < 150:
		return m.Fast
	case ms < 350:
		return m.Warning
	default:
		return m.Slow
	}
}

func mapX(r ui.Rect, lon float64) float32 {
	return r.X + float32((lon+180)/360)*r.W
}

func mapY(r ui.Rect, lat float64) float32 {
	return r.Y + float32((mapLatTop-lat)/(mapLatTop-mapLatBot))*r.H
}
