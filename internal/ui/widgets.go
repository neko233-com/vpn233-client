package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/egoist/mygo/ui"
	"github.com/neko233-com/vpn233-client/internal/app"
)

// icons are 24x24 stroke icons; currentColor lets the theme tint them.
var (
	iconLogo     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor"><path d="M3 4h5.2L12 14.1 15.8 4H21l-7 16h-4L3 4z"/></svg>`))
	iconBolt     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M13 2 4 14h7l-1 8 9-12h-7l1-8z"/></svg>`))
	iconHome     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M3 10.5 12 3l9 7.5"/><path d="M5 9.5V21h14V9.5"/><path d="M9.5 21v-6h5v6"/></svg>`))
	iconNodes    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="6" cy="6" r="2.5"/><circle cx="18" cy="6" r="2.5"/><circle cx="12" cy="18" r="2.5"/><path d="M8.5 6h7M7.2 8.2l3.6 7.6M16.8 8.2l-3.6 7.6"/></svg>`))
	iconLayers   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="m12 3 9 5-9 5-9-5 9-5z"/><path d="m3 13 9 5 9-5"/><path d="m3 17 9 5 9-5"/></svg>`))
	iconRules    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M4 6h16M4 12h10M4 18h7"/><circle cx="18" cy="15" r="2.2"/><path d="M18 17.2V20"/></svg>`))
	iconLogs     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="4" width="18" height="16" rx="2"/><path d="m7 9 3 3-3 3M13 15h4"/></svg>`))
	iconTest     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M9 3h6M10 3v6l-5.2 8.4A2.2 2.2 0 0 0 6.7 21h10.6a2.2 2.2 0 0 0 1.9-3.6L14 9V3"/><path d="M7.2 15h9.6"/></svg>`))
	iconGear     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="3.2"/><path d="M19.4 15a1.7 1.7 0 0 0 .34 1.87l.06.06a2 2 0 1 1-2.83 2.83l-.06-.06a1.7 1.7 0 0 0-1.87-.34 1.7 1.7 0 0 0-1 1.55V21a2 2 0 1 1-4 0v-.09a1.7 1.7 0 0 0-1-1.55 1.7 1.7 0 0 0-1.87.34l-.06.06a2 2 0 1 1-2.83-2.83l.06-.06a1.7 1.7 0 0 0 .34-1.87 1.7 1.7 0 0 0-1.55-1H3a2 2 0 1 1 0-4h.09a1.7 1.7 0 0 0 1.55-1 1.7 1.7 0 0 0-.34-1.87l-.06-.06a2 2 0 1 1 2.83-2.83l.06.06a1.7 1.7 0 0 0 1.87.34H9a1.7 1.7 0 0 0 1-1.55V3a2 2 0 1 1 4 0v.09a1.7 1.7 0 0 0 1 1.55 1.7 1.7 0 0 0 1.87-.34l.06-.06a2 2 0 1 1 2.83 2.83l-.06.06a1.7 1.7 0 0 0-.34 1.87V9a1.7 1.7 0 0 0 1.55 1H21a2 2 0 1 1 0 4h-.09a1.7 1.7 0 0 0-1.55 1z"/></svg>`))
	iconPower    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3v9"/><path d="M6.4 6.4a8 8 0 1 0 11.2 0"/></svg>`))
	iconPlus     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M12 5v14M5 12h14"/></svg>`))
	iconSearch   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><circle cx="11" cy="11" r="7"/><path d="m20 20-3.5-3.5"/></svg>`))
	iconCheck    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2.4" stroke-linecap="round" stroke-linejoin="round"><path d="m4 12 5 5L20 6"/></svg>`))
	iconTrash    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M4 7h16M9 7V4h6v3M6 7l1 13h10l1-13"/></svg>`))
	iconGitHub   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="currentColor"><path d="M12 .8a11.2 11.2 0 0 0-3.54 21.83c.56.1.77-.24.77-.54v-1.9c-3.12.68-3.78-1.5-3.78-1.5-.51-1.3-1.25-1.64-1.25-1.64-1.02-.7.08-.69.08-.69 1.13.08 1.72 1.16 1.72 1.16 1 1.72 2.63 1.22 3.27.93.1-.73.39-1.22.71-1.5-2.49-.28-5.1-1.25-5.1-5.55 0-1.23.44-2.23 1.16-3.02-.12-.28-.5-1.43.11-2.98 0 0 .94-.3 3.09 1.15a10.7 10.7 0 0 1 5.62 0c2.14-1.45 3.08-1.15 3.08-1.15.61 1.55.23 2.7.11 2.98.72.79 1.16 1.79 1.16 3.02 0 4.31-2.62 5.26-5.11 5.54.4.35.76 1.03.76 2.08v3.09c0 .3.2.65.78.54A11.2 11.2 0 0 0 12 .8z"/></svg>`))
	iconGlobe    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="9"/><path d="M3 12h18M12 3c2.5 2.4 3.8 5.4 3.8 9S14.5 18.6 12 21c-2.5-2.4-3.8-5.4-3.8-9S9.5 5.4 12 3z"/></svg>`))
	iconLink     = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M10 13a5 5 0 0 0 7.1.1l2-2a5 5 0 0 0-7.1-7.1L10.7 5.3"/><path d="M14 11a5 5 0 0 0-7.1-.1l-2 2A5 5 0 0 0 12 20l1.3-1.3"/></svg>`))
	iconUpload   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 19V5M6 11l6-6 6 6"/></svg>`))
	iconDownload = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="M12 5v14M6 13l6 6 6-6"/></svg>`))
	iconChevron  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"><path d="m9 5 7 7-7 7"/></svg>`))
	iconRefresh  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M20 11a8 8 0 0 0-14.8-4M4 5v6h6"/><path d="M4 13a8 8 0 0 0 14.8 4M20 19v-6h-6"/></svg>`))
	iconExternal = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.9" stroke-linecap="round" stroke-linejoin="round"><path d="M14 4h6v6M20 4l-9 9"/><path d="M18 14v5a1 1 0 0 1-1 1H5a1 1 0 0 1-1-1V7a1 1 0 0 1 1-1h5"/></svg>`))
	iconClock    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><circle cx="12" cy="12" r="9"/><path d="M12 7v5l3 2"/></svg>`))
	iconSignal   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M4 20v-3M9 20v-6M14 20v-9M19 20V5"/></svg>`))
	iconPin      = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M12 21s7-5.4 7-12a7 7 0 1 0-14 0c0 6.6 7 12 7 12z"/><circle cx="12" cy="9" r="2.4"/></svg>`))
	iconServer   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="4" width="18" height="7" rx="2"/><rect x="3" y="13" width="18" height="7" rx="2"/><path d="M7 7.5h.01M7 16.5h.01"/></svg>`))
	iconProcess  = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><rect x="3" y="3" width="7" height="7" rx="1.6"/><rect x="14" y="14" width="7" height="7" rx="1.6"/><path d="M10 6.5h4a3 3 0 0 1 3 3V14"/><path d="m14 11 3 3 3-3"/></svg>`))
	iconShield   = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="1.8" stroke-linecap="round" stroke-linejoin="round"><path d="M12 3 4.5 6v5.5c0 4.7 3.2 7.8 7.5 9.5 4.3-1.7 7.5-4.8 7.5-9.5V6L12 3z"/><path d="m8.5 12 2.4 2.4 4.6-4.8"/></svg>`))
	iconClose    = ui.MustParseSVG([]byte(`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="currentColor" stroke-width="2" stroke-linecap="round"><path d="M6 6l12 12M18 6 6 18"/></svg>`))
)

func card(c *ui.Context, fn func()) ui.Element {
	t := c.Theme()
	return ui.Column(c).FillWidth().Background(t.Surface).Border(1, t.Border).Radius(12).Padding(16).Gap(12).Children(fn)
}

func cardHeader(c *ui.Context, group string, icon *ui.SVG, title, sub string) {
	t := c.Theme()
	tone := groupTone(c, group)
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(9).Children(func() {
		ui.Column(c).Size(28, 28).Radius(9).Background(tone.Soft).AlignItems(ui.Center).Justify(ui.Center).Children(func() {
			ui.Icon(c, icon).FontSize(15).TextColor(tone.Base)
		})
		ui.Column(c).Gap(0).Children(func() {
			ui.Text(c, title).FontSize(14).Bold()
			if sub != "" {
				ui.Text(c, sub).FontSize(9).TextColor(t.TextMuted)
			}
		})
	})
}

func panelTitle(c *ui.Context, title, sub string) {
	t := c.Theme()
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(8).Children(func() {
		ui.Text(c, title).FontSize(14).Bold()
		if sub != "" {
			ui.Text(c, sub).FontSize(11).TextColor(t.TextMuted)
		}
	})
}

func dot(c *ui.Context, color ui.Color, size float32) ui.Element {
	return ui.Column(c).Size(size, size).Radius(size / 2).Background(color)
}

func pill(c *ui.Context, label string, fg, bg ui.Color) ui.Element {
	return pillS(c, label, fg, bg, 10)
}

// pillS is pill at another type size, for dense rows like the log tail.
func pillS(c *ui.Context, label string, fg, bg ui.Color, size float32) ui.Element {
	return ui.Text(c, label).FontSize(size).TextColor(fg).Background(bg).Padding(4, 10).Radius(20).SingleLine()
}

// tag is a pill in a group's own ink: Base text on a Soft ground. Use it for
// identity ("订阅", "VMess"), never for state.
func tag(c *ui.Context, label string, tone accentTone) ui.Element {
	return pill(c, label, tone.Base, tone.Soft)
}

// actionButton paints a button with the hue of its job. mygo's own hover face
// only applies to buttons that kept their build colour, so the hover and press
// steps are set here while the view is built; reading Hovered() rebuilds the
// view, the same way a nav row does.
func actionButton(c *ui.Context, label string, role actRole) ui.Element {
	if role == actNeutral {
		return ui.Button(c, label)
	}
	p := actionFaces(c, role)
	btn := ui.Button(c, label).Background(p.Bg).TextColor(p.Fg).Border(1, p.Border)
	switch {
	case btn.Pressed():
		btn.Background(p.Press)
	case btn.Hovered():
		btn.Background(p.Hover)
	}
	return btn
}

// rail is the 3px colour edge that tags a card with its state or group before
// the title is read. It sits flush against the card's left border.
func rail(c *ui.Context, color ui.Color) ui.Element {
	return ui.Column(c).Width(3).FillHeight().Background(color)
}

// delayTone is a delay's state ink plus a 12% ground for the chip it sits in.
func delayTone(c *ui.Context, ms int) (ui.Color, ui.Color) {
	fg := delayColor(c, ms)
	return fg, fg.Alpha(0.12)
}

func muted(c *ui.Context, s string) ui.Element {
	return ui.Text(c, s).FontSize(11).TextColor(c.Theme().TextMuted)
}

// segmented renders a radio-group control whose chosen segment reads clearly:
// the active one takes the group tint with bold group-hue ink, inactive ones
// stay muted. mygo's default look barely separates the two on light surfaces,
// so a selection was hard to tell apart from an unselected one.
func segmented(c *ui.Context, group string, selected *int, labels ...string) ui.Element {
	t := c.Theme()
	tone := groupTone(c, group)
	parts := ui.SegmentedBase(c, selected, len(labels))
	parts.Track.Background(t.Surface).Border(1, t.Border).Radius(t.Radius).
		Padding(t.Space(0.5)).Gap(t.Space(0.5)).AlignItems(ui.Stretch)
	parts.Track.Children(func() {
		for i, label := range labels {
			seg := parts.Segment(i).Radius(t.Radius).Padding(7, 12).Center()
			if i == *selected {
				seg.Background(tone.Soft)
				seg.Children(func() { ui.Text(c, label).Bold().TextColor(tone.Base).SingleLine() })
			} else {
				seg.Children(func() { ui.Text(c, label).TextColor(t.TextMuted).SingleLine() })
			}
		}
	})
	return parts.Track
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

func kvRow(c *ui.Context, label, value string) {
	t := c.Theme()
	ui.Row(c).FillWidth().AlignItems(ui.Center).Children(func() {
		ui.Text(c, label).FontSize(12).TextColor(t.TextMuted)
		ui.Spacer(c).Grow(1)
		ui.Text(c, value).FontSize(12).SingleLine()
	})
}

func settingRow(c *ui.Context, title, desc string, control func()) {
	t := c.Theme()
	ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(16).PaddingY(4).Children(func() {
		ui.Column(c).Grow(1).Gap(2).Children(func() {
			ui.Text(c, title).FontSize(13)
			if desc != "" {
				ui.Text(c, desc).FontSize(11).TextColor(t.TextMuted)
			}
		})
		control()
	})
}

func delayColor(c *ui.Context, ms int) ui.Color {
	t := c.Theme()
	switch {
	case ms <= 0:
		return t.TextMuted
	case ms < 150:
		return t.Success
	case ms < 350:
		return t.Warning
	default:
		return t.Danger
	}
}

func delayText(ms int) string {
	if ms <= 0 {
		return "—"
	}
	return fmt.Sprintf("%d ms", ms)
}

func formatBytes(n int64) string {
	const unit = 1024
	if n < unit {
		return fmt.Sprintf("%d B", n)
	}
	div, exp := int64(unit), 0
	for m := n / unit; m >= unit; m /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(n)/float64(div), "KMGTPE"[exp])
}

func formatSpeed(n int64) string { return formatBytes(n) + "/s" }

func formatDuration(d time.Duration) string {
	if d < time.Minute {
		return fmt.Sprintf("%d 秒", int(d.Seconds()))
	}
	if d < time.Hour {
		return fmt.Sprintf("%d 分 %d 秒", int(d.Minutes()), int(d.Seconds())%60)
	}
	return fmt.Sprintf("%d 时 %d 分", int(d.Hours()), int(d.Minutes())%60)
}

func shortTime(t time.Time) string {
	if t.IsZero() {
		return "从未"
	}
	return t.Format("01-02 15:04")
}

// statTile is one quiet metric tile: neutral surface, colour only on the
// icon. Numbers stay high-contrast like a system-settings summary card.
func statTile(c *ui.Context, icon *ui.SVG, label, value, sub string, color ui.Color) {
	t := c.Theme()
	ui.Column(c).Grow(1).Background(t.SurfaceHover.Alpha(0.55)).Border(1, t.Border).Radius(11).Padding(12).Gap(2).Children(func() {
		ui.Row(c).FillWidth().AlignItems(ui.Center).Gap(5).Children(func() {
			ui.Icon(c, icon).FontSize(11).TextColor(color)
			ui.Text(c, label).FontSize(9).TextColor(t.TextMuted)
		})
		ui.Text(c, value).FontSize(18).Bold().TextColor(t.Text).SingleLine()
		if sub != "" {
			ui.Text(c, sub).FontSize(9).TextColor(t.TextMuted).SingleLine()
		}
	})
}

// progressBar draws a thin usage bar in the given group tone.
func progressBar(c *ui.Context, fraction float64, tone accentTone) {
	if fraction < 0 {
		fraction = 0
	}
	if fraction > 1 {
		fraction = 1
	}
	ui.Column(c).FillWidth().Height(7).Radius(4).Background(c.Theme().SurfaceHover).Draw(func(p *ui.Painter, r ui.Rect) {
		p.Fill(r, c.Theme().SurfaceHover, 4)
		if fraction > 0 {
			p.Fill(ui.Rect{X: r.X, Y: r.Y, W: r.W * float32(fraction), H: r.H}, tone.Base, 4)
		}
	})
}

// miniTraffic is the small live chart in the sidebar footer. Like the home
// chart, it draws one polyline per direction: Painter.Line cannot draw a
// slanted segment and turned this into a row of disconnected bars.
func miniTraffic(c *ui.Context, history []app.TrafficPoint) {
	t := c.Theme()
	downTone, upTone := trafficTones(c)
	ui.Column(c).FillWidth().Height(30).Draw(func(p *ui.Painter, r ui.Rect) {
		p.Line(r.X, r.Y+r.H-0.5, r.X+r.W, r.Y+r.H-0.5, 1, t.Border)
		if len(history) < 2 {
			p.Line(r.X+2, r.Y+r.H*0.55, r.X+r.W-2, r.Y+r.H*0.55, 1.2, t.TextMuted.Alpha(0.45))
			return
		}
		n := len(history)
		if n > 40 {
			history = history[n-40:]
			n = 40
		}
		var maxV int64 = 1
		for _, pt := range history {
			if pt.Down > maxV {
				maxV = pt.Down
			}
			if pt.Up > maxV {
				maxV = pt.Up
			}
		}
		scale := float64(maxV) * 1.10
		xAt := func(i int) float32 { return r.X + r.W*float32(i)/float32(n-1) }
		yAt := func(v int64) float32 {
			return r.Y + r.H - float32(float64(v)/scale)*r.H*0.92
		}
		down := make([][2]float32, n)
		up := make([][2]float32, n)
		for i, pt := range history {
			down[i] = [2]float32{xAt(i), yAt(pt.Down)}
			up[i] = [2]float32{xAt(i), yAt(pt.Up)}
		}
		area := &ui.Path{}
		area.MoveTo(down[0][0], r.Y+r.H)
		for _, pt := range down {
			area.LineTo(pt[0], pt[1])
		}
		area.LineTo(down[n-1][0], r.Y+r.H)
		area.Close()
		p.FillPathGradient(area, ui.LinearGradient{
			Angle: 90,
			Stops: []ui.GradientStop{
				{Color: downTone.Base.Alpha(0.12), At: 0},
				{Color: downTone.Base.Alpha(0), At: 1},
			},
		})
		p.StrokePolyline(up, 1, upTone.Base.Alpha(0.85))
		p.StrokePolyline(down, 1.3, downTone.Base)
	})
}

// durationText formats a connection age from an RFC3339 timestamp.
func connectionAge(start string) string {
	if start == "" {
		return "—"
	}
	t, err := time.Parse(time.RFC3339, start)
	if err != nil {
		t, err = time.Parse(time.RFC3339Nano, start)
	}
	if err != nil {
		return "—"
	}
	return formatDuration(time.Since(t))
}

// sparklineChart draws the last two minutes of throughput. It uses one
// polyline per direction: Painter.Line only draws axis-aligned segments, so
// drawing a chart segment-by-segment with it made the curve look broken.
func sparklineChart(c *ui.Context, history []app.TrafficPoint) {
	t := c.Theme()
	downTone, upTone := trafficTones(c)
	ui.Column(c).FillWidth().Height(96).Draw(func(p *ui.Painter, r ui.Rect) {
		plot := ui.Rect{X: r.X, Y: r.Y + 10, W: r.W, H: r.H - 24}
		for i := 1; i <= 3; i++ {
			y := plot.Y + plot.H*float32(i)/3
			p.Line(plot.X, y, plot.X+plot.W, y, 1, t.Border.Alpha(0.55))
		}
		p.Line(plot.X, plot.Y+plot.H, plot.X+plot.W, plot.Y+plot.H, 1, t.Border)

		p.Text(r.X, r.Y+r.H-11, "2 分钟前", 8, t.TextMuted)
		nowW, _ := p.MeasureText(0, ui.Span{Text: "现在", Size: 8})
		p.Text(r.X+r.W-nowW, r.Y+r.H-11, "现在", 8, t.TextMuted)

		const slots = 120
		if len(history) > slots {
			history = history[len(history)-slots:]
		}
		n := len(history)
		if n < 2 {
			return
		}

		var maxV int64 = 1
		for _, pt := range history {
			if pt.Down > maxV {
				maxV = pt.Down
			}
			if pt.Up > maxV {
				maxV = pt.Up
			}
		}
		peak := "峰值 " + formatSpeed(maxV)
		peakW, _ := p.MeasureText(0, ui.Span{Text: peak, Size: 8})
		p.Text(r.X+r.W-peakW, r.Y, peak, 8, t.TextMuted)

		// Use the whole card for a short history: a right-anchored 120-slot
		// window left the first half minute as an empty rectangle, which read
		// as a broken chart. A full history still fills the same width, one
		// sample per second.
		scale := float64(maxV) * 1.18
		if scale < 1 {
			scale = 1
		}
		xAt := func(i int) float32 {
			return plot.X + plot.W*float32(i)/float32(n-1)
		}
		yAt := func(v int64) float32 {
			y := plot.Y + plot.H - float32(float64(v)/scale)*plot.H
			if y < plot.Y {
				return plot.Y
			}
			if y > plot.Y+plot.H {
				return plot.Y + plot.H
			}
			return y
		}

		down := make([][2]float32, n)
		up := make([][2]float32, n)
		for i, pt := range history {
			down[i] = [2]float32{xAt(i), yAt(pt.Down)}
			up[i] = [2]float32{xAt(i), yAt(pt.Up)}
		}

		area := &ui.Path{}
		area.MoveTo(down[0][0], plot.Y+plot.H)
		for _, pt := range down {
			area.LineTo(pt[0], pt[1])
		}
		area.LineTo(down[n-1][0], plot.Y+plot.H)
		area.Close()
		p.FillPathGradient(area, ui.LinearGradient{
			Angle: 90,
			Stops: []ui.GradientStop{
				{Color: downTone.Base.Alpha(0.14), At: 0},
				{Color: downTone.Base.Alpha(0), At: 1},
			},
		})

		p.StrokePolyline(up, 1.5, upTone.Base)
		p.StrokePolyline(down, 5, downTone.Base.Alpha(0.07))
		p.StrokePolyline(down, 2.2, downTone.Base)
		p.Fill(ui.Rect{X: down[n-1][0] - 2.4, Y: down[n-1][1] - 2.4, W: 4.8, H: 4.8}, downTone.Base, 2.4)
		p.Fill(ui.Rect{X: up[n-1][0] - 1.9, Y: up[n-1][1] - 1.9, W: 3.8, H: 3.8}, upTone.Base, 1.9)
	})
}

// trim shortens a string for a single-line cell.
func trim(s string, n int) string {
	s = strings.ReplaceAll(s, "\n", " ")
	if len(s) <= n {
		return s
	}
	return s[:n-1] + "…"
}
