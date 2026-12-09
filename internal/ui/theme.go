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
			Border:     ui.Hex("#262626"),
			Text:       ui.Hex("#EDEDED"),
			Muted:      ui.Hex("#8F8F8F"),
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
			Idle:       ui.Hex("#7FA6E0"),
			Fast:       ui.Hex("#45D483"),
			Warning:    ui.Hex("#F5A623"),
			Slow:       ui.Hex("#FF5C5C"),
		}
	}
	return mapPalette{
		Background: ui.Hex("#FFFFFF"),
		Border:     ui.Hex("#E5E5E5"),
		Text:       ui.Hex("#0A0A0A"),
		Muted:      ui.Hex("#666666"),
		LegendText: ui.Hex("#737373"),
		Faint:      ui.Hex("#A3A3A3"),
		Accent:     ui.Hex("#0A0A0A"),
		Land:       ui.Hex("#525252"),
		LandAlpha:  0.40,
		OceanNear:  ui.Hex("#FFFFFF"),
		OceanFar:   ui.Hex("#F1F1F1"),
		Rim:        ui.Hex("#D4D4D4"),
		Grid:       ui.Hex("#000000"),
		GridAlpha:  0.08,
		Selection:  ui.Hex("#0A0A0A"),
		White:      ui.Hex("#FFFFFF"),
		Unknown:    ui.Hex("#D4D4D4"),
		Idle:       ui.Hex("#3E56A0"),
		Fast:       ui.Hex("#0F7B3F"),
		Warning:    ui.Hex("#B45309"),
		Slow:       ui.Hex("#D93025"),
	}
}

// Functional groups. Colour is identity, not decoration: every surface
// belongs to one group, and the group owns one low-chroma hue. Users find a
// page by colour before they finish reading its label, and status colours
// (green/amber/red) stay reserved for state.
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
	case PageSettings:
		return groupSystem
	}
	return groupHome
}

// accentTone is one group's colour: Base for icons, rails and chart series,
// Soft for the tint behind them, On for text sitting on Base.
type accentTone struct {
	Base ui.Color
	Soft ui.Color
	On   ui.Color
}

func tone(base, soft, on ui.Color) accentTone {
	return accentTone{Base: base, Soft: soft, On: on}
}

// groupTone returns the group's hue. All six sit at similar lightness so no
// single group shouts; saturation stays low enough to read as "muted ink"
// rather than a dashboard rainbow.
func groupTone(c *ui.Context, group string) accentTone {
	if c.Theme().Dark {
		switch group {
		case groupRoute:
			return tone(ui.Hex("#9CB3E8"), ui.Hex("#9CB3E8").Alpha(0.20), ui.Hex("#0A0A0A"))
		case groupFlow:
			return tone(ui.Hex("#5FD0BC"), ui.Hex("#5FD0BC").Alpha(0.20), ui.Hex("#0A0A0A"))
		case groupPolicy:
			return tone(ui.Hex("#B3A2F0"), ui.Hex("#B3A2F0").Alpha(0.20), ui.Hex("#0A0A0A"))
		case groupDiag:
			return tone(ui.Hex("#DE9FBA"), ui.Hex("#DE9FBA").Alpha(0.20), ui.Hex("#0A0A0A"))
		case groupSystem:
			return tone(ui.Hex("#B7C2D4"), ui.Hex("#B7C2D4").Alpha(0.20), ui.Hex("#0A0A0A"))
		case groupTraffic:
			return tone(ui.Hex("#E0AE6A"), ui.Hex("#E0AE6A").Alpha(0.20), ui.Hex("#0A0A0A"))
		}
		return tone(ui.Hex("#ADC7E6"), ui.Hex("#ADC7E6").Alpha(0.20), ui.Hex("#0A0A0A"))
	}
	switch group {
	case groupRoute:
		return tone(ui.Hex("#3E56A0"), ui.Hex("#3E56A0").Alpha(0.16), ui.Hex("#FFFFFF"))
	case groupFlow:
		return tone(ui.Hex("#0F6F66"), ui.Hex("#0F6F66").Alpha(0.16), ui.Hex("#FFFFFF"))
	case groupPolicy:
		return tone(ui.Hex("#5F4AAE"), ui.Hex("#5F4AAE").Alpha(0.16), ui.Hex("#FFFFFF"))
	case groupDiag:
		return tone(ui.Hex("#8C3F5E"), ui.Hex("#8C3F5E").Alpha(0.16), ui.Hex("#FFFFFF"))
	case groupSystem:
		return tone(ui.Hex("#4B5A75"), ui.Hex("#4B5A75").Alpha(0.16), ui.Hex("#FFFFFF"))
	case groupTraffic:
		return tone(ui.Hex("#8A5A12"), ui.Hex("#8A5A12").Alpha(0.16), ui.Hex("#FFFFFF"))
	}
	return tone(ui.Hex("#3D5678"), ui.Hex("#3D5678").Alpha(0.16), ui.Hex("#FFFFFF"))
}

// seriesPalette is the ordered colour run used by multi-series charts and
// ranking bars. It borrows every group hue so a ranking reads like the sidebar:
// adjacent rows never share a colour, and the whole set still sits at one
// low-chroma level instead of glowing.
func seriesPalette(c *ui.Context) []ui.Color {
	return []ui.Color{
		groupTone(c, groupTraffic).Base,
		groupTone(c, groupRoute).Base,
		groupTone(c, groupFlow).Base,
		groupTone(c, groupPolicy).Base,
		groupTone(c, groupDiag).Base,
		groupTone(c, groupSystem).Base,
		groupTone(c, groupHome).Base,
	}
}

// seriesColor picks a stable colour per rank so the bar keeps its hue while the
// numbers change between polls.
func seriesColor(c *ui.Context, rank int) ui.Color {
	p := seriesPalette(c)
	if len(p) == 0 {
		return c.Theme().Text
	}
	if rank < 0 {
		rank = 0
	}
	return p[rank%len(p)]
}

// trafficTones are the two series colours used by every traffic chart, so
// the legend, sidebar mini chart and home chart never disagree.
func trafficTones(c *ui.Context) (down, up accentTone) {
	return groupTone(c, groupFlow), groupTone(c, groupPolicy)
}

// colorDown and colorUp are the same two series colours for call sites that
// only need one of them.
func colorDown(c *ui.Context) ui.Color { return groupTone(c, groupFlow).Base }
func colorUp(c *ui.Context) ui.Color   { return groupTone(c, groupPolicy).Base }

// theme returns the app's look: Vercel-style black and white skeleton,
// crisp neutral borders, plus six muted group hues. Primary buttons stay
// black/white; only group identity and state carry colour.
func theme(c *ui.Context) *ui.Theme {
	t := *c.Theme()
	if t.Dark {
		t.Background = ui.Hex("#000000")
		t.Surface = ui.Hex("#0A0A0A")
		t.SurfaceHover = ui.Hex("#141414")
		t.SurfacePressed = ui.Hex("#1F1F1F")
		t.Border = ui.Hex("#262626")
		t.Text = ui.Hex("#EDEDED")
		t.TextMuted = ui.Hex("#8F8F8F")
		t.Accent = ui.Hex("#EDEDED")
		t.AccentHover = ui.Hex("#FFFFFF")
		t.AccentPressed = ui.Hex("#D4D4D4")
		t.AccentText = ui.Hex("#000000")
		t.InactiveAccent = ui.Hex("#333333")
		t.Danger = ui.Hex("#FF5C5C")
		t.Warning = ui.Hex("#F5A623")
		t.Success = ui.Hex("#45D483")
		t.Inverse = ui.Hex("#EDEDED")
		t.InverseText = ui.Hex("#000000")
	} else {
		t.Background = ui.Hex("#FAFAFA")
		t.Surface = ui.Hex("#FFFFFF")
		t.SurfaceHover = ui.Hex("#F2F2F2")
		t.SurfacePressed = ui.Hex("#E5E5E5")
		t.Border = ui.Hex("#E5E5E5")
		t.Text = ui.Hex("#0A0A0A")
		t.TextMuted = ui.Hex("#666666")
		t.Accent = ui.Hex("#0A0A0A")
		t.AccentHover = ui.Hex("#333333")
		t.AccentPressed = ui.Hex("#000000")
		t.AccentText = ui.Hex("#FFFFFF")
		t.InactiveAccent = ui.Hex("#D4D4D4")
		t.Danger = ui.Hex("#D93025")
		t.Warning = ui.Hex("#B45309")
		t.Success = ui.Hex("#0F7B3F")
		t.Inverse = ui.Hex("#0A0A0A")
		t.InverseText = ui.Hex("#FFFFFF")
	}
	t.Radius = 6
	t.Spacing = 4
	return &t
}
