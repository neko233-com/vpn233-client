package ui

import (
	"fmt"
	"sort"

	"github.com/egoist/mygo/ui"
	"github.com/neko233-com/vpn233-client/internal/app"
	"github.com/neko233-com/vpn233-client/internal/geo"
)

const mapGlobeDefaultYaw = 105.0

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
	sortMapClusters(out, u.mapSort)
	return out, located, unknown
}

// clusterOf returns the cluster for a region key, or nil.
func clusterOf(cs []mapCluster, key string) *mapCluster {
	for i := range cs {
		if cs[i].Place.Key == key {
			return &cs[i]
		}
	}
	return nil
}

// mapSortOptions are the orders the region list offers. "延迟" puts untested
// regions last so measured places lead even after a fresh subscription import.
var mapSortOptions = []string{"默认", "延迟", "地区", "节点数"}

func sortMapClusters(cs []mapCluster, mode string) {
	switch mode {
	case "延迟":
		sort.SliceStable(cs, func(i, j int) bool {
			di, dj := cs[i].Best, cs[j].Best
			switch {
			case di <= 0 && dj <= 0:
				return len(cs[i].Nodes) > len(cs[j].Nodes)
			case di <= 0:
				return false
			case dj <= 0:
				return true
			case di == dj:
				return len(cs[i].Nodes) > len(cs[j].Nodes)
			default:
				return di < dj
			}
		})
	case "地区":
		sort.SliceStable(cs, func(i, j int) bool {
			return cs[i].Place.City < cs[j].Place.City
		})
	case "节点数":
		sort.SliceStable(cs, func(i, j int) bool {
			if len(cs[i].Nodes) != len(cs[j].Nodes) {
				return len(cs[i].Nodes) > len(cs[j].Nodes)
			}
			return cs[i].Place.City < cs[j].Place.City
		})
	default:
		sort.SliceStable(cs, func(i, j int) bool {
			if cs[i].Current != cs[j].Current {
				return cs[i].Current
			}
			if len(cs[i].Nodes) != len(cs[j].Nodes) {
				return len(cs[i].Nodes) > len(cs[j].Nodes)
			}
			return cs[i].Place.City < cs[j].Place.City
		})
	}
}

func (u *UI) worldMap(c *ui.Context) {
	t := c.Theme()
	a := u.A
	m := mapColors(c)
	clusters, located, unknown := u.mapClusters()
	if u.mapRegion == "" && len(clusters) > 0 {
		u.mapRegion = clusters[0].Place.Key
	}
	if !u.mapYawSet && len(clusters) > 0 {
		u.mapYaw = clusters[0].Place.Lon
		for _, cl := range clusters {
			if cl.Current {
				u.mapYaw = cl.Place.Lon
				break
			}
		}
		u.mapYawSet = true
	}
	if !u.mapYawSet {
		u.mapYaw = mapGlobeDefaultYaw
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
					ui.Text(c, "全球节点").FontSize(15).Bold().TextColor(m.Text)
					ui.Spacer(c).Grow(1)
					darkPill(c, fmt.Sprintf("%d 个地区", len(clusters)), m.Accent)
					darkPill(c, fmt.Sprintf("%d 个节点", located), m.Text)
				})
				hoverKey := ""
				globe := ui.Column(c).Grow(1).FillWidth().Cursor(ui.CursorGrab).Clip().Draw(func(p *ui.Painter, r ui.Rect) {
					drawGlobe(p, r, clusters, u.mapRegion, hoverKey, m, u.mapYaw)
				})
				px, py, over := globe.PointerPosition()
				if over {
					if key, hit := mapMarkerAt(clusters, u.mapYaw, globe.Bounds(), px, py); hit {
						hoverKey = key
						globe.Cursor(ui.CursorPointer)
					}
				}
				dx, _, held := globe.Dragged()
				if held {
					globe.Cursor(ui.CursorGrabbing)
					if dx != 0 {
						u.mapDragged = true
					}
				}
				if dx != 0 {
					w := globe.Bounds().W
					if w < 1 {
						w = 640
					}
					u.mapYaw = wrapYaw(u.mapYaw - float64(dx)/float64(w)*220)
					u.mapYawSet = true
				}
				// A dot under the pointer is the map's own place picker: one
				// click moves the yaw to that region and selects it, exactly
				// like the row on the right, without leaving the globe.
				if globe.Clicked() {
					if !u.mapDragged && over {
						if key, hit := mapMarkerAt(clusters, u.mapYaw, globe.Bounds(), px, py); hit {
							// First click picks the region, the second takes its
							// fastest node, the same two-step as the list row.
							if u.mapRegion == key {
								if cl := clusterOf(clusters, key); cl != nil && len(cl.Nodes) > 0 {
									a.SelectNodeAnywhere(cl.bestNode().Name)
								}
							} else {
								u.mapRegion = key
							}
							u.mapYaw = wrapYaw(mapFocusYaw(clusters, key))
							u.mapYawSet = true
							hoverKey = key
						}
					}
					u.mapDragged = false
				} else if !held {
					// A drag that ended away from a dot still resets the flag,
					// or the next plain click would be swallowed.
					u.mapDragged = false
				}
				if globe.DoubleClicked() {
					u.mapYaw = mapFocusYaw(clusters, u.mapRegion)
					u.mapYawSet = true
				}
				ui.Row(c).FillWidth().Padding(14, 10).Gap(12).AlignItems(ui.Center).Children(func() {
					mapLegend(c, m)
					ui.Spacer(c).Grow(1)
					ui.Text(c, yawLabel(u.mapYaw)).FontSize(10).TextColor(m.Faint)
				})
			})
			mapCard.Grow(1)

			ui.Row(c).FillWidth().Gap(8).Children(func() {
				statTile(c, iconGlobe, "覆盖地区", fmt.Sprintf("%d", len(clusters)), "", groupTone(c, groupRoute).Base)
				statTile(c, iconServer, "已定位节点", fmt.Sprintf("%d", located), "", t.TextMuted)
				statTile(c, iconPin, "未定位节点", fmt.Sprintf("%d", unknown), "", t.TextMuted)
			})
		})

		ui.Column(c).Width(286).FillHeight().Gap(10).Children(func() {
			panel := ui.Column(c).Grow(1).FillWidth().Background(t.Surface).Border(1, t.Border).Radius(10).Padding(12).Gap(8).Children(func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
					ui.Text(c, "节点分布").FontSize(15).Bold()
					ui.Spacer(c).Grow(1)
					ui.Text(c, fmt.Sprintf("%d", located)).FontSize(13).Bold().TextColor(groupTone(c, groupRoute).Base)
				})
				ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(6).Children(func() {
					ui.Text(c, "排序").FontSize(11).TextColor(t.TextMuted)
					ui.Select(c, &u.mapSort, mapSortOptions).Width(92)
				})
				ui.Divider(c)
				if len(clusters) == 0 {
					ui.Column(c).Fill().Center().Gap(5).Children(func() {
						ui.Icon(c, iconGlobe).FontSize(30).TextColor(groupTone(c, groupRoute).Base)
						ui.Text(c, "还没有可定位的节点").FontSize(13).Bold()
						ui.Text(c, "开启 VPN 后显示节点位置").FontSize(11).TextColor(t.TextMuted)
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
								bg = groupTone(c, groupRoute).Soft
								border = groupTone(c, groupRoute).Base.Alpha(0.35)
							}
							row := ui.Column(c.Key("map-"+cl.Place.Key)).FillWidth().Background(bg).Border(1, border).Radius(8).Padding(7, 8).Gap(2).Children(func() {
								ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(7).Children(func() {
									codeBadge(c, cl.Place.Code, active)
									ui.Column(c).Grow(1).Gap(0).Children(func() {
										ui.Text(c, cl.Place.City).FontSize(13).Bold().SingleLine()
										ui.Text(c, cl.Place.Country).FontSize(10).TextColor(t.TextMuted).SingleLine()
									})
									if cl.Current {
										mapTone := groupTone(c, groupRoute)
										pill(c, "当前", mapTone.On, mapTone.Base)
									} else {
										ui.Text(c, fmt.Sprintf("%d", len(cl.Nodes))).FontSize(11).TextColor(t.TextMuted)
									}
									ui.Text(c, delayText(cl.Best)).FontSize(11).TextColor(delayColor(c, cl.Best)).Width(48).TextAlign(ui.End)
								})
							})
							if !active && row.Hovered() {
								row.Background(t.SurfaceHover)
							}
							if row.Clicked() {
								u.mapYaw = cl.Place.Lon
								u.mapYawSet = true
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
				}
			})
			panel.Grow(1)

			card(c, func() {
				ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
					ui.Text(c, "当前出口").FontSize(12).TextColor(t.TextMuted)
					ui.Spacer(c).Grow(1)
					if selected != nil && selected.Current {
						pill(c, "地图已定位", t.Success, t.Success.Alpha(0.12))
					}
				})
				ui.Text(c, firstNonEmpty(a.Node, "未选择节点")).FontSize(15).Bold().SingleLine()
				ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
					ui.Text(c, firstNonEmpty(a.PrimaryGroup, "—")).FontSize(11).TextColor(t.TextMuted).SingleLine()
					ui.Spacer(c).Grow(1)
					ui.Text(c, delayText(a.NodeDelay)).FontSize(12).TextColor(delayColor(c, a.NodeDelay))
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
		mapTone := groupTone(c, groupRoute)
		bg = mapTone.Base
		fg = mapTone.On
	}
	ui.Column(c).Width(30).Height(22).Radius(5).Background(bg).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
		ui.Text(c, code).FontSize(10).Bold().TextColor(fg).LetterSpacing(0.4)
	})
}

func darkPill(c *ui.Context, label string, color ui.Color) {
	ui.Text(c, label).FontSize(11).TextColor(color).Background(color.Alpha(0.12)).Padding(3, 8).Radius(20).SingleLine()
}

func mapLegend(c *ui.Context, m mapPalette) {
	items := []struct {
		label string
		color ui.Color
	}{
		{"<150ms", m.Fast},
		{"<350ms", m.Warning},
		{">350ms", m.Slow},
		{"未测速", m.Idle},
	}
	for _, it := range items {
		ui.Row(c).Gap(4).AlignItems(ui.Center).Children(func() {
			dot(c, it.color, 5)
			ui.Text(c, it.label).FontSize(10).TextColor(m.LegendText)
		})
	}
}

func mapFocusYaw(clusters []mapCluster, selected string) float64 {
	for _, cl := range clusters {
		if cl.Place.Key == selected {
			return cl.Place.Lon
		}
	}
	for _, cl := range clusters {
		if cl.Current {
			return cl.Place.Lon
		}
	}
	if len(clusters) > 0 {
		return clusters[0].Place.Lon
	}
	return mapGlobeDefaultYaw
}
