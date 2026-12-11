package ui

import "github.com/egoist/mygo/ui"

// mapPalette keeps the world map dark in both themes. The map is a data
// surface, not a page surface, so it owns a separate semantic palette.
type mapPalette struct {
	Background ui.Color
	Border     ui.Color
	Text       ui.Color
	Muted      ui.Color
	LegendText ui.Color
	Faint      ui.Color
	Accent     ui.Color
	Land       ui.Color
	LandAlpha  float32
	OceanNear  ui.Color
	OceanFar   ui.Color
	Rim        ui.Color
	Grid       ui.Color
	GridAlpha  float32
	Selection  ui.Color
	White      ui.Color
	Unknown    ui.Color
	Idle       ui.Color
	Fast       ui.Color
	Warning    ui.Color
	Slow       ui.Color
}

func mapColors(c *ui.Context) mapPalette {
	if c.Theme().Dark {
		return mapPalette{
			Background: ui.Hex("#000000"),
			Border:     ui.Hex("#2A2B2E"),
			Text:       ui.Hex("#EDEDED"),
			Muted:      ui.Hex("#949AA4"),
			LegendText: ui.Hex("#A3A3A3"),
			Faint:      ui.Hex("#666666"),
			Accent:     ui.Hex("#EDEDED"),
			Land:       ui.Hex("#8F8F8F"),
			LandAlpha:  0.30,
			OceanNear:  ui.Hex("#111111"),
			OceanFar:   ui.Hex("#040404"),
			Rim:        ui.Hex("#3A3A3A"),
			Grid:       ui.Hex("#FFFFFF"),
			GridAlpha:  0.07,
			Selection:  ui.Hex("#EDEDED"),
			White:      ui.Hex("#FFFFFF"),
			Unknown:    ui.Hex("#525252"),
			Idle:       ui.Hex("#60A5FA"),
			Fast:       ui.Hex("#4ADE80"),
			Warning:    ui.Hex("#FBBF24"),
			Slow:       ui.Hex("#F87171"),
		}
	}
	return mapPalette{
		Background: ui.Hex("#FFFFFF"),
		Border:     ui.Hex("#E3E6EA"),
		Text:       ui.Hex("#111827"),
		Muted:      ui.Hex("#5B6472"),
		LegendText: ui.Hex("#5B6472"),
		Faint:      ui.Hex("#9AA1AC"),
		Accent:     ui.Hex("#111827"),
		Land:       ui.Hex("#525252"),
		LandAlpha:  0.40,
		OceanNear:  ui.Hex("#FFFFFF"),
		OceanFar:   ui.Hex("#F4F6F8"),
		Rim:        ui.Hex("#D4D8DE"),
		Grid:       ui.Hex("#111827"),
		GridAlpha:  0.08,
		Selection:  ui.Hex("#111827"),
		White:      ui.Hex("#FFFFFF"),
		Unknown:    ui.Hex("#D4D8DE"),
		Idle:       ui.Hex("#2563EB"),
		Fast:       ui.Hex("#15803D"),
		Warning:    ui.Hex("#B45309"),
		Slow:       ui.Hex("#B91C1C"),
	}
}

// Functional groups are kept as an API so pages keep one place to ask for
// colour. Their meaning changed in 0.9.20: a group no longer owns a hue of its
// own. Most groups are neutral; only selection/route, downloads and uploads
// keep a distinct, high-contrast ink. This is deliberate: a user should read
// the label, not decode a six-colour legend, to understand a row.
const (
	groupHome    = "home"
	groupRoute   = "route"
	groupFlow    = "flow"
	groupPolicy  = "policy"
	groupDiag    = "diag"
	groupSystem  = "system"
	groupTraffic = "traffic"
)

// pageGroup maps a sidebar page onto its group.
func pageGroup(page string) string {
	switch page {
	case PageProfiles, PageProxies, PageTests, PageMap:
		return groupRoute
	case PageConnections:
		return groupFlow
	case PageTraffic:
		return groupTraffic
	case PageRules:
		return groupPolicy
	case PageLogs, PageProcesses:
		return groupDiag
	case PageDNS, PageSettings:
		return groupSystem
	}
	return groupHome
}

// accentTone is one ink: Base for icons, rails and chart series, Soft for the
// tint behind it, On for text sitting on Base.
type accentTone struct {
	Base ui.Color
	Soft ui.Color
	On   ui.Color
}

func tone(base, soft, on ui.Color) accentTone {
	return accentTone{Base: base, Soft: soft, On: on}
}

// ink builds a restrained tone from a base hue.
func ink(base ui.Color) accentTone {
	return tone(base, base.Alpha(0.12), ui.Hex("#FFFFFF"))
}

// blueInk is the app's single accent: selection, current item, links,
// progress and the download series.
func blueInk(c *ui.Context) accentTone {
	if c.Theme().Dark {
		return ink(ui.Hex("#60A5FA"))
	}
	return ink(ui.Hex("#2563EB"))
}

// violetInk is the upload series and nothing else.
func violetInk(c *ui.Context) accentTone {
	if c.Theme().Dark {
		return ink(ui.Hex("#A78BFA"))
	}
	return ink(ui.Hex("#7C3AED"))
}

// tealInk is the third chart series, used only in rankings.
func tealInk(c *ui.Context) accentTone {
	if c.Theme().Dark {
		return ink(ui.Hex("#5EEAD4"))
	}
	return ink(ui.Hex("#0F766E"))
}

// neutralInk carries ordinary identity labels: protocol, group type, log
// level, card icon. It never competes with a status or selection colour.
func neutralInk(c *ui.Context) accentTone {
	t := c.Theme()
	return tone(t.TextMuted, t.SurfaceHover, t.Surface)
}

// groupTone returns the group's ink. Only three groups carry a hue; the rest
// stay neutral. Call sites never need to know the difference.
func groupTone(c *ui.Context, group string) accentTone {
	switch group {
	case groupRoute, groupFlow:
		return blueInk(c)
	case groupPolicy:
		return violetInk(c)
	}
	return neutralInk(c)
}

// seriesPalette is the ordered colour run used by charts and ranking bars.
// Adjacent ranks never share a hue and the set stays at one brightness level.
func seriesPalette(c *ui.Context) []ui.Color {
	return []ui.Color{
		blueInk(c).Base,
		violetInk(c).Base,
		tealInk(c).Base,
		c.Theme().TextMuted,
	}
}

// seriesColor picks a stable colour per rank so a bar keeps its hue while the
// numbers change between polls.
func seriesColor(c *ui.Context, rank int) ui.Color {
	p := seriesPalette(c)
	if rank < 0 {
		rank = 0
	}
	return p[rank%len(p)]
}

// trafficTones are the two series colours used by every traffic chart, so
// the legend, sidebar mini chart and home chart never disagree.
func trafficTones(c *ui.Context) (down, up accentTone) {
	return blueInk(c), violetInk(c)
}

// colorDown and colorUp are the same two series colours for call sites that
// only need one of them.
func colorDown(c *ui.Context) ui.Color { return blueInk(c).Base }
func colorUp(c *ui.Context) ui.Color   { return violetInk(c).Base }

// actRole says what a control does. The role no longer paints the control:
// secondary actions are all neutral so a row of buttons reads as one family,
// and only destructive actions keep a red outline.
type actRole int

const (
	actNeutral actRole = iota
	actRoute
	actFlow
	actPolicy
	actDiag
	actSystem
	actTraffic
	actDanger
)

// actionPaint is the face set of a secondary control.
type actionPaint struct {
	Fg     ui.Color
	Bg     ui.Color
	Hover  ui.Color
	Press  ui.Color
	Border ui.Color
}

func actionFaces(c *ui.Context, role actRole) actionPaint {
	t := c.Theme()
	if role == actDanger {
		return actionPaint{
			Fg:     t.Danger,
			Bg:     t.Danger.Alpha(0.05),
			Hover:  t.Danger.Alpha(0.10),
			Press:  t.Danger.Alpha(0.16),
			Border: t.Danger.Alpha(0.32),
		}
	}
	return actionPaint{Fg: t.Text, Bg: t.Surface, Hover: t.SurfaceHover, Press: t.SurfacePressed, Border: t.Border}
}

// protocolTone leaves protocol labels neutral. SS and VLESS look alike
// because they are the same kind of information: a technical detail.
func protocolTone(c *ui.Context, proto string) accentTone {
	_ = proto
	return neutralInk(c)
}

// kindTone colours only real outcomes. How a group picks a node is a fact
// written in its subtitle, not a colour to memorise.
func kindTone(c *ui.Context, kind string) accentTone {
	t := c.Theme()
	switch kind {
	case "Direct":
		return accentTone{Base: t.Success, Soft: t.Success.Alpha(0.12), On: t.Background}
	case "Reject":
		return accentTone{Base: t.Danger, Soft: t.Danger.Alpha(0.12), On: t.Background}
	}
	return neutralInk(c)
}

// usageTone turns a quota ratio into a bar hue: accent while there is room,
// warning near the cap, danger at it. The number is still printed next to it.
func usageTone(c *ui.Context, fraction float64) accentTone {
	t := c.Theme()
	switch {
	case fraction >= 0.9:
		return accentTone{Base: t.Danger, Soft: t.Danger.Alpha(0.12), On: t.Background}
	case fraction >= 0.7:
		return accentTone{Base: t.Warning, Soft: t.Warning.Alpha(0.12), On: t.Background}
	}
	return blueInk(c)
}

// theme returns the app's look: a quiet black-and-white skeleton, one blue
// accent, and reserved status colours. Text is larger than in earlier
// versions so a non-technical user can read it without leaning in.
func theme(c *ui.Context) *ui.Theme {
	t := *c.Theme()
	if t.Dark {
		t.Background = ui.Hex("#000000")
		t.Surface = ui.Hex("#0B0B0C")
		t.SurfaceHover = ui.Hex("#17181A")
		t.SurfacePressed = ui.Hex("#222326")
		t.Border = ui.Hex("#2A2B2E")
		t.Text = ui.Hex("#ECECEE")
		t.TextMuted = ui.Hex("#9AA1AC")
		t.Accent = ui.Hex("#ECECEE")
		t.AccentHover = ui.Hex("#FFFFFF")
		t.AccentPressed = ui.Hex("#D4D4D8")
		t.AccentText = ui.Hex("#0B0B0C")
		t.InactiveAccent = ui.Hex("#3F4044")
		t.Danger = ui.Hex("#F87171")
		t.Warning = ui.Hex("#FBBF24")
		t.Success = ui.Hex("#4ADE80")
		t.Inverse = ui.Hex("#ECECEE")
		t.InverseText = ui.Hex("#0B0B0C")
		t.Focus = ui.Hex("#60A5FA")
	} else {
		t.Background = ui.Hex("#F7F8FA")
		t.Surface = ui.Hex("#FFFFFF")
		t.SurfaceHover = ui.Hex("#F1F3F6")
		t.SurfacePressed = ui.Hex("#E6E9EE")
		t.Border = ui.Hex("#E3E6EA")
		t.Text = ui.Hex("#111827")
		t.TextMuted = ui.Hex("#5B6472")
		t.Accent = ui.Hex("#111827")
		t.AccentHover = ui.Hex("#2D3543")
		t.AccentPressed = ui.Hex("#000000")
		t.AccentText = ui.Hex("#FFFFFF")
		t.InactiveAccent = ui.Hex("#C9CED6")
		t.Danger = ui.Hex("#B91C1C")
		t.Warning = ui.Hex("#B45309")
		t.Success = ui.Hex("#15803D")
		t.Inverse = ui.Hex("#111827")
		t.InverseText = ui.Hex("#FFFFFF")
		t.Focus = ui.Hex("#2563EB")
	}
	t.Font = "Segoe UI, Microsoft YaHei UI, PingFang SC, system-ui"
	t.FontSize = 13
	t.Radius = 8
	t.Spacing = 4
	return &t
}
