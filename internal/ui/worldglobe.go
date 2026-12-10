package ui

import (
	"fmt"
	"math"

	"github.com/egoist/mygo/ui"
)

// The globe is an orthographic projection: only the near hemisphere draws,
// so a horizontal drag reads as turning a real globe rather than sliding a
// flat map. Longitudes wrap at 180, which is what lets the whole world fit
// in a card that is narrower than an equirectangular map.
type globePoint struct {
	X float32
	Y float32
	Z float64
}

func projectGlobe(lat, lon, yaw float64, cx, cy, radius float32) globePoint {
	phi := lat * math.Pi / 180
	lambda := (lon - yaw) * math.Pi / 180
	cosPhi := math.Cos(phi)
	x := cosPhi * math.Sin(lambda)
	y := math.Sin(phi)
	z := cosPhi * math.Cos(lambda)
	return globePoint{
		X: cx + float32(x)*radius,
		Y: cy - float32(y)*radius,
		Z: z,
	}
}

func wrapYaw(lon float64) float64 {
	for lon > 180 {
		lon -= 360
	}
	for lon < -180 {
		lon += 360
	}
	return lon
}

func yawLabel(lon float64) string {
	if lon < 0 {
		return fmt.Sprintf("%.0f°W", -lon)
	}
	return fmt.Sprintf("%.0f°E", lon)
}

// globeGeometry is the one place that decides where the sphere sits and how
// big it is, so the drawing and the pointer hit test can never drift apart.
func globeGeometry(r ui.Rect) (cx, cy, radius float32, ok bool) {
	if r.W < 120 || r.H < 110 {
		return 0, 0, 0, false
	}
	radius = r.W * 0.43
	if h := r.H * 0.45; h < radius {
		radius = h
	}
	if radius < 56 {
		return 0, 0, 0, false
	}
	return r.X + r.W/2, r.Y + r.H/2, radius, true
}

// mapMarkerAt finds the region marker under a point of the globe's box.
// pointer coordinates are relative to the element, so the box origin is added
// here. Only the near hemisphere can be picked: a marker behind the sphere is
// invisible and must not steal the click.
func mapMarkerAt(clusters []mapCluster, yaw float64, r ui.Rect, px, py float32) (string, bool) {
	cx, cy, radius, ok := globeGeometry(r)
	if !ok {
		return "", false
	}
	px += r.X
	py += r.Y
	bestKey := ""
	best := float32(17)
	for _, cl := range clusters {
		q := projectGlobe(cl.Place.Lat, cl.Place.Lon, yaw, cx, cy, radius)
		if q.Z <= 0.03 {
			continue
		}
		dx := float64(q.X - px)
		dy := float64(q.Y - py)
		if d := float32(math.Hypot(dx, dy)); d <= best {
			best = d
			bestKey = cl.Place.Key
		}
	}
	return bestKey, bestKey != ""
}

func drawGlobe(p *ui.Painter, r ui.Rect, clusters []mapCluster, selectedKey, hoverKey string, m mapPalette, yaw float64) {
	cx, cy, radius, ok := globeGeometry(r)
	if !ok {
		return
	}
	globe := ui.Rect{X: cx - radius, Y: cy - radius, W: radius * 2, H: radius * 2}

	// A quiet halo separates the sphere from the card without a hard shadow.
	p.Fill(ui.Rect{X: globe.X - 8, Y: globe.Y - 8, W: globe.W + 16, H: globe.H + 16}, m.Rim.Alpha(0.10), radius+8)
	p.FillRadialGradient(globe, ui.RadialGradient{
		Center: ui.Point{X: 0.38, Y: 0.30},
		Radius: radius * 1.30,
		Stops: []ui.GradientStop{
			{Color: m.OceanNear, At: 0},
			{Color: m.OceanFar, At: 1},
		},
	}, radius)

	p.Clip(globe, radius, func() {
		drawGraticule(p, cx, cy, radius, yaw, m)
		drawLand(p, cx, cy, radius, yaw, m)
		drawCoast(p, cx, cy, radius, yaw, m)

		// A soft limb fade gives the flat projection a sphere's volume and
		// recedes land that is only a sliver at the horizon.
		p.FillRadialGradient(globe, ui.RadialGradient{
			Center: ui.Point{X: 0.5, Y: 0.5},
			Radius: radius,
			Stops: []ui.GradientStop{
				{Color: ui.Transparent, At: 0.52},
				{Color: m.Background.Alpha(0.78), At: 1},
			},
		}, radius)

		drawMarkers(p, clusters, selectedKey, hoverKey, m, yaw, cx, cy, radius)
	})

	p.Stroke(globe, m.Rim.Alpha(0.85), radius, 1)
}

func drawGraticule(p *ui.Painter, cx, cy, radius float32, yaw float64, m mapPalette) {
	grid := m.Grid.Alpha(m.GridAlpha)
	// Meridians curve as they turn over the sphere.
	for lon := -180.0; lon < 180; lon += 30 {
		pts := make([][2]float32, 0, 94)
		for lat := -90.0; lat <= 90; lat += 2 {
			q := projectGlobe(lat, lon, yaw, cx, cy, radius)
			if q.Z <= 0.01 {
				pts = append(pts, [2]float32{float32(math.NaN()), float32(math.NaN())})
				continue
			}
			pts = append(pts, [2]float32{q.X, q.Y})
		}
		p.StrokePolyline(pts, 0.8, grid)
	}
	// Parallels stay horizontal in an orthographic view but bend near the limb.
	for lat := -60.0; lat <= 60; lat += 30 {
		pts := make([][2]float32, 0, 184)
		for lon := -180.0; lon <= 180; lon += 2 {
			q := projectGlobe(lat, lon, yaw, cx, cy, radius)
			if q.Z <= 0.01 {
				pts = append(pts, [2]float32{float32(math.NaN()), float32(math.NaN())})
				continue
			}
			pts = append(pts, [2]float32{q.X, q.Y})
		}
		p.StrokePolyline(pts, 0.8, grid)
	}
}

func drawLand(p *ui.Painter, cx, cy, radius float32, yaw float64, m mapPalette) {
	fill := m.Land.Mix(m.Background, 0.80)
	for _, ring := range worldCoast {
		path := landPath(ring, cx, cy, radius, yaw)
		if path != nil {
			p.FillPath(path, fill)
		}
	}
}

// spherePoint is a unit vector on the globe, before the orthographic
// projection. Clipping rings against z=0 cuts them at the visible limb, so a
// continent crossing the horizon fills to the edge instead of wrapping over
// the front of the sphere.
type spherePoint struct{ x, y, z float64 }

func landPoint(lat, lon, yaw float64) spherePoint {
	phi := lat * math.Pi / 180
	lambda := (lon - yaw) * math.Pi / 180
	cosPhi := math.Cos(phi)
	return spherePoint{
		x: cosPhi * math.Sin(lambda),
		y: math.Sin(phi),
		z: cosPhi * math.Cos(lambda),
	}
}

func clipVisible(poly []spherePoint) []spherePoint {
	if len(poly) < 3 {
		return nil
	}
	out := make([]spherePoint, 0, len(poly)+4)
	for i := range poly {
		cur := poly[i]
		prev := poly[(i+len(poly)-1)%len(poly)]
		curIn := cur.z >= 0
		prevIn := prev.z >= 0
		if curIn != prevIn {
			t := prev.z / (prev.z - cur.z)
			out = append(out, spherePoint{
				x: prev.x + (cur.x-prev.x)*t,
				y: prev.y + (cur.y-prev.y)*t,
				z: 0,
			})
		}
		if curIn {
			out = append(out, cur)
		}
	}
	if len(out) < 3 {
		return nil
	}
	return out
}

func landPath(ring [][2]float32, cx, cy, radius float32, yaw float64) *ui.Path {
	poly := make([]spherePoint, 0, len(ring))
	prevLon := 0.0
	for i, pt := range ring {
		lon := float64(pt[0])
		lat := float64(pt[1])
		if i > 0 {
			// Natural Earth rings can jump across the antimeridian. Unwrap
			// them onto one continuous longitude so the fill does not close a
			// false chord through the middle of the globe.
			for lon-prevLon > 180 {
				lon -= 360
			}
			for lon-prevLon < -180 {
				lon += 360
			}
		}
		prevLon = lon
		poly = append(poly, landPoint(lat, lon, yaw))
	}
	clipped := clipVisible(poly)
	if len(clipped) < 3 {
		return nil
	}
	path := &ui.Path{}
	for i, pt := range clipped {
		x := cx + float32(pt.x)*radius
		y := cy - float32(pt.y)*radius
		if i == 0 {
			path.MoveTo(x, y)
		} else {
			path.LineTo(x, y)
		}
	}
	path.Close()
	return path
}

func drawCoast(p *ui.Painter, cx, cy, radius float32, yaw float64, m mapPalette) {
	width := float32(1.05)
	if radius > 260 {
		width = 1.25
	}
	for _, ring := range worldCoast {
		pts := make([][2]float32, 0, len(ring))
		prevLon := 0.0
		for i, pt := range ring {
			lon := float64(pt[0])
			lat := float64(pt[1])
			if i > 0 && math.Abs(lon-prevLon) > 180 {
				pts = append(pts, [2]float32{float32(math.NaN()), float32(math.NaN())})
			}
			prevLon = lon
			q := projectGlobe(lat, lon, yaw, cx, cy, radius)
			if q.Z <= 0.01 {
				pts = append(pts, [2]float32{float32(math.NaN()), float32(math.NaN())})
				continue
			}
			pts = append(pts, [2]float32{q.X, q.Y})
		}
		p.StrokePolyline(pts, width, m.Land.Alpha(0.88))
	}
}

func drawMarkers(p *ui.Painter, clusters []mapCluster, selectedKey, hoverKey string, m mapPalette, yaw float64, cx, cy, radius float32) {
	for _, cl := range clusters {
		q := projectGlobe(cl.Place.Lat, cl.Place.Lon, yaw, cx, cy, radius)
		if q.Z <= 0.03 {
			continue
		}
		x, y := q.X, q.Y
		col := delayForMap(cl.Best, m)
		active := cl.Place.Key == selectedKey
		// The pointer ring is the promise that the dot can be clicked; without
		// it a 5pt marker reads as decoration rather than a target.
		hovered := !active && cl.Place.Key == hoverKey
		if active {
			// The picked region gets a bright ring and a wide halo so it reads
			// at a glance against the untested dots.
			p.Fill(ui.Rect{X: x - 20, Y: y - 20, W: 40, H: 40}, m.Selection.Alpha(0.10), 20)
			p.Fill(ui.Rect{X: x - 12, Y: y - 12, W: 24, H: 24}, m.Selection.Alpha(0.22), 12)
			p.Stroke(ui.Rect{X: x - 13, Y: y - 13, W: 26, H: 26}, m.Selection.Alpha(0.95), 13, 1.6)
			p.Fill(ui.Rect{X: x - 5.4, Y: y - 5.4, W: 10.8, H: 10.8}, m.Idle, 5.4)
		} else if hovered {
			p.Fill(ui.Rect{X: x - 14, Y: y - 14, W: 28, H: 28}, m.Selection.Alpha(0.12), 14)
			p.Stroke(ui.Rect{X: x - 9, Y: y - 9, W: 18, H: 18}, m.Selection.Alpha(0.72), 9, 1.3)
			p.Fill(ui.Rect{X: x - 4, Y: y - 4, W: 8, H: 8}, col, 4)
		} else if cl.Current {
			p.Fill(ui.Rect{X: x - 8.5, Y: y - 8.5, W: 17, H: 17}, col.Alpha(0.14), 8.5)
			p.Stroke(ui.Rect{X: x - 7.5, Y: y - 7.5, W: 15, H: 15}, m.Selection.Alpha(0.92), 7.5, 1.2)
			p.Fill(ui.Rect{X: x - 3.2, Y: y - 3.2, W: 6.4, H: 6.4}, col, 3.2)
		} else {
			p.Fill(ui.Rect{X: x - 2.8, Y: y - 2.8, W: 5.6, H: 5.6}, col, 2.8)
		}
		if len(cl.Nodes) > 1 {
			p.Text(x+6, y-7, fmt.Sprintf("%d", len(cl.Nodes)), 8, m.Selection.Alpha(0.58))
		}
		if active || hovered {
			label := cl.Place.City
			tw, _ := p.MeasureText(0, ui.Span{Text: label, Size: 9})
			lx := x + 8
			ly := y + 7
			if lx+tw+8 > cx+radius {
				lx = x - tw - 8
			}
			p.Fill(ui.Rect{X: lx - 3, Y: ly - 1, W: tw + 6, H: 14}, m.Background.Alpha(0.78), 4)
			p.Text(lx, ly, label, 9, m.Selection)
		}
	}
}

func delayForMap(ms int, m mapPalette) ui.Color {
	switch {
	case ms <= 0:
		// Untested but located: give it the route hue instead of dead grey,
		// otherwise a fresh profile reads as one flat grey map.
		return m.Idle
	case ms < 150:
		return m.Fast
	case ms < 350:
		return m.Warning
	default:
		return m.Slow
	}
}
