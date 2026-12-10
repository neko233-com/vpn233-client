package ui

import (
	"strings"
	"sync"

	"github.com/egoist/mygo/ui"
)

// mapPalette keeps the world map as a calm data surface: it never competes
// with the page around it, and it follows the system light/dark appearance.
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
			Background: ui.Hex("#141416"),
			Border:     ui.Hex("#38383A"),
			Text:       ui.Hex("#F5F5F7"),
			Muted:      ui.Hex("#98989D"),
			LegendText: ui.Hex("#A1A1A6"),
			Faint:      ui.Hex("#6E6E73"),
			Accent:     ui.Hex("#0A84FF"),
			Land:       ui.Hex("#98989D"),
			LandAlpha:  0.32,
			OceanNear:  ui.Hex("#242426"),
			OceanFar:   ui.Hex("#131315"),
			Rim:        ui.Hex("#48484A"),
			Grid:       ui.Hex("#FFFFFF"),
			GridAlpha:  0.07,
			Selection:  ui.Hex("#0A84FF"),
			White:      ui.Hex("#FFFFFF"),
			Unknown:    ui.Hex("#5A5A5E"),
			Idle:       ui.Hex("#64D2FF"),
			Fast:       ui.Hex("#30D158"),
			Warning:    ui.Hex("#FF9F0A"),
			Slow:       ui.Hex("#FF453A"),
		}
	}
	return mapPalette{
		Background: ui.Hex("#F5F5F7"),
		Border:     ui.Hex("#E5E5EA"),
		Text:       ui.Hex("#1D1D1F"),
		Muted:      ui.Hex("#6E6E73"),
		LegendText: ui.Hex("#6E6E73"),
		Faint:      ui.Hex("#AEAEB2"),
		Accent:     ui.Hex("#007AFF"),
		Land:       ui.Hex("#8E8E93"),
		LandAlpha:  0.38,
		OceanNear:  ui.Hex("#FFFFFF"),
		OceanFar:   ui.Hex("#F2F2F7"),
		Rim:        ui.Hex("#D1D1D6"),
		Grid:       ui.Hex("#000000"),
		GridAlpha:  0.06,
		Selection:  ui.Hex("#007AFF"),
		White:      ui.Hex("#FFFFFF"),
		Unknown:    ui.Hex("#C7C7CC"),
		Idle:       ui.Hex("#007AFF"),
		Fast:       ui.Hex("#34C759"),
		Warning:    ui.Hex("#FF9500"),
		Slow:       ui.Hex("#FF3B30"),
	}
}

// Semantic groups. Each page owns a hue, and each hue is reusable as an
// identity in tags, charts and action buttons. The palette follows the
// system-era Apple system colours: clear, bright, but never neon.
const (
	groupHome    = "home"
	groupRoute   = "route"
	groupNode    = "node"
	groupTest    = "test"
	groupMap     = "map"
	groupFlow    = "flow"
	groupTraffic = "traffic"
	groupPolicy  = "policy"
	groupDiag    = "diag"
	groupProcess = "process"
	groupSystem  = "system"
)

func pageGroup(page string) string {
	switch page {
	case PageProfiles:
		return groupRoute
	case PageProxies:
		return groupNode
	case PageTests:
		return groupTest
	case PageMap:
		return groupMap
	case PageConnections:
		return groupFlow
	case PageTraffic:
		return groupTraffic
	case PageRules:
		return groupPolicy
	case PageLogs:
		return groupDiag
	case PageProcesses:
		return groupProcess
	case PageSettings:
		return groupSystem
	}
	return groupHome
}

// groupHex is the single source of truth for a group's hue. Light and dark
// share the same hue family; dark lifts lightness and lowers saturation so
// text on a tinted surface stays readable.
func groupHex(group string, dark bool) string {
	if dark {
		switch group {
		case groupRoute:
			return "#7D7AFF"
		case groupNode:
			return "#64D2FF"
		case groupTest:
			return "#30D158"
		case groupMap:
			return "#BF5AF2"
		case groupFlow:
			return "#40C8C8"
		case groupTraffic:
			return "#FF9F0A"
		case groupPolicy:
			return "#A78BFA"
		case groupDiag:
			return "#FF6482"
		case groupProcess:
			return "#D9A87A"
		case groupSystem:
			return "#AEAEB2"
		}
		return "#0A84FF"
	}
	switch group {
	case groupRoute:
		return "#5856D6"
	case groupNode:
		return "#007AFF"
	case groupTest:
		return "#248A3D"
	case groupMap:
		return "#AF52DE"
	case groupFlow:
		return "#008A94"
	case groupTraffic:
		return "#C27400"
	case groupPolicy:
		return "#7D4ADB"
	case groupDiag:
		return "#D6104A"
	case groupProcess:
		return "#8A6642"
	case groupSystem:
		return "#636366"
	}
	return "#0071E3"
}

// groupOn returns the text colour that sits on a solid group fill.
func groupOn(group string, dark bool) ui.Color {
	if dark {
		return ui.Hex("#141416")
	}
	switch group {
	case groupTest, groupTraffic, groupNode, groupFlow:
		return ui.Hex("#FFFFFF")
	}
	return ui.Hex("#FFFFFF")
}

type accentTone struct {
	Base ui.Color
	Soft ui.Color
	On   ui.Color
}

func tone(base, soft, on ui.Color) accentTone {
	return accentTone{Base: base, Soft: soft, On: on}
}

func groupTone(c *ui.Context, group string) accentTone {
	dark := c.Theme().Dark
	base := ui.Hex(groupHex(group, dark))
	alpha := float32(0.11)
	if dark {
		alpha = 0.18
	}
	return tone(base, base.Alpha(alpha), groupOn(group, dark))
}

var (
	seriesOnce   sync.Once
	seriesLight  []ui.Color
	seriesDark   []ui.Color
	seriesGroups = []string{
		groupHome, groupRoute, groupNode, groupTest, groupMap,
		groupFlow, groupTraffic, groupPolicy, groupDiag,
		groupProcess, groupSystem,
	}
)

func buildSeries(dark bool) []ui.Color {
	out := make([]ui.Color, 0, len(seriesGroups))
	for _, g := range seriesGroups {
		out = append(out, ui.Hex(groupHex(g, dark)))
	}
	return out
}

// seriesPalette is cached: ranking tables call it for every row on every
// poll, and rebuilding eleven colours each time was pure allocation churn.
func seriesPalette(c *ui.Context) []ui.Color {
	seriesOnce.Do(func() {
		seriesLight = buildSeries(false)
		seriesDark = buildSeries(true)
	})
	if c.Theme().Dark {
		return seriesDark
	}
	return seriesLight
}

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

func trafficTones(c *ui.Context) (down, up accentTone) {
	return groupTone(c, groupFlow), groupTone(c, groupPolicy)
}

func colorDown(c *ui.Context) ui.Color { return groupTone(c, groupFlow).Base }
func colorUp(c *ui.Context) ui.Color   { return groupTone(c, groupPolicy).Base }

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

func (r actRole) group() string {
	switch r {
	case actRoute:
		return groupRoute
	case actFlow:
		return groupFlow
	case actPolicy:
		return groupPolicy
	case actDiag:
		return groupDiag
	case actSystem:
		return groupSystem
	case actTraffic:
		return groupTraffic
	}
	return ""
}

type actionPaint struct {
	Fg     ui.Color
	Bg     ui.Color
	Hover  ui.Color
	Press  ui.Color
	Border ui.Color
}

func actionFaces(c *ui.Context, role actRole) actionPaint {
	t := c.Theme()
	if role == actNeutral || role.group() == "" {
		return actionPaint{Fg: t.Text, Bg: t.Surface, Hover: t.SurfaceHover, Press: t.SurfacePressed, Border: t.Border}
	}
	base := t.Danger
	if role != actDanger {
		base = groupTone(c, role.group()).Base
	}
	return actionPaint{
		Fg:     base,
		Bg:     base.Alpha(0.12),
		Hover:  base.Alpha(0.20),
		Press:  base.Alpha(0.28),
		Border: base.Alpha(0.30),
	}
}

// protocolTone gives every protocol family its own identity. More families
// now have a distinct hue: a long node list reads like a legend, not a wall
// of identical tags.
func protocolTone(c *ui.Context, proto string) accentTone {
	switch strings.ToLower(proto) {
	case "shadowsocks", "ss":
		return groupTone(c, groupTest)
	case "ssr":
		return groupTone(c, groupMap)
	case "vmess":
		return groupTone(c, groupRoute)
	case "vless":
		return groupTone(c, groupNode)
	case "socks5", "http":
		return groupTone(c, groupSystem)
	case "trojan":
		return groupTone(c, groupDiag)
	case "hysteria", "hysteria2":
		return groupTone(c, groupTraffic)
	case "tuic":
		return groupTone(c, groupFlow)
	case "wireguard":
		return groupTone(c, groupProcess)
	}
	return groupTone(c, groupHome)
}

func kindTone(c *ui.Context, kind string) accentTone {
	th := c.Theme()
	switch kind {
	case "Selector":
		return groupTone(c, groupRoute)
	case "URLTest":
		return groupTone(c, groupFlow)
	case "Fallback":
		return groupTone(c, groupTraffic)
	case "LoadBalance":
		return groupTone(c, groupPolicy)
	case "Relay":
		return groupTone(c, groupMap)
	case "Direct":
		return accentTone{Base: th.Success, Soft: th.Success.Alpha(0.14), On: th.Background}
	case "Reject":
		return accentTone{Base: th.Danger, Soft: th.Danger.Alpha(0.14), On: th.Background}
	}
	return groupTone(c, groupSystem)
}

func usageTone(c *ui.Context, fraction float64) accentTone {
	t := c.Theme()
	switch {
	case fraction >= 0.9:
		return accentTone{Base: t.Danger, Soft: t.Danger.Alpha(0.14), On: t.Background}
	case fraction >= 0.7:
		return accentTone{Base: t.Warning, Soft: t.Warning.Alpha(0.14), On: t.Background}
	}
	return groupTone(c, groupTest)
}

// theme follows the system appearance. Light is the default face: warm
// neutral surfaces, white cards, system-blue accent and layered separators.
// Dark uses the same hues at higher lightness. Primary actions use Accent.
func theme(c *ui.Context) *ui.Theme {
	t := *c.Theme()
	if t.Dark {
		t.Background = ui.Hex("#141416")
		t.Surface = ui.Hex("#1E1E20")
		t.SurfaceHover = ui.Hex("#2A2A2C")
		t.SurfacePressed = ui.Hex("#353537")
		t.Border = ui.Hex("#3A3A3C")
		t.Text = ui.Hex("#F5F5F7")
		t.TextMuted = ui.Hex("#98989D")
		t.Accent = ui.Hex("#0A84FF")
		t.AccentHover = ui.Hex("#3B9BFF")
		t.AccentPressed = ui.Hex("#0062CC")
		t.AccentText = ui.Hex("#FFFFFF")
		t.InactiveAccent = ui.Hex("#55555A")
		t.Danger = ui.Hex("#FF453A")
		t.Warning = ui.Hex("#FF9F0A")
		t.Success = ui.Hex("#30D158")
		t.Inverse = ui.Hex("#F5F5F7")
		t.InverseText = ui.Hex("#141416")
		t.Focus = ui.Hex("#0A84FF")
		t.FocusRingWidth = 2
		t.FocusRingOffset = 2
	} else {
		t.Background = ui.Hex("#F5F5F7")
		t.Surface = ui.Hex("#FFFFFF")
		t.SurfaceHover = ui.Hex("#F2F2F7")
		t.SurfacePressed = ui.Hex("#E9E9EE")
		t.Border = ui.Hex("#E5E5EA")
		t.Text = ui.Hex("#1D1D1F")
		t.TextMuted = ui.Hex("#6E6E73")
		t.Accent = ui.Hex("#0071E3")
		t.AccentHover = ui.Hex("#007AFF")
		t.AccentPressed = ui.Hex("#0056B3")
		t.AccentText = ui.Hex("#FFFFFF")
		t.InactiveAccent = ui.Hex("#C7C7CC")
		t.Danger = ui.Hex("#FF3B30")
		t.Warning = ui.Hex("#FF9500")
		t.Success = ui.Hex("#34C759")
		t.Inverse = ui.Hex("#1D1D1F")
		t.InverseText = ui.Hex("#FFFFFF")
		t.Focus = ui.Hex("#0071E3")
		t.FocusRingWidth = 2
		t.FocusRingOffset = 2
	}
	t.Radius = 11
	t.Spacing = 4
	return &t
}
