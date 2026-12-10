package ui

import (
	"strings"

	"github.com/egoist/mygo/ui"
)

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

// actRole says what a control does, and the job owns the hue. A row of grey
// buttons all read the same until you finished the label; a tinted one reads
// as "refresh" or "delete" from the corner of the eye, and the label confirms
// it. Primary CTAs stay black and white, so colour never competes with them.
type actRole int

const (
	actNeutral actRole = iota // 复制、打开、取消：不改状态
	actRoute                  // 线路：更新订阅、切换节点、测速
	actFlow                   // 流量：测速、连接
	actPolicy                 // 策略：规则
	actDiag                   // 诊断：日志、进程
	actSystem                 // 系统：导入、应用、安装
	actTraffic                // 流量：清空统计
	actDanger                 // 删除、结束、退出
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

// actionPaint is the face set of a role-painted control: Foreground and
// Border carry the hue, Background is the same hue at 10%, and hover/press
// step it up without changing the identity.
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
		Bg:     base.Alpha(0.14),
		Hover:  base.Alpha(0.24),
		Press:  base.Alpha(0.32),
		Border: base.Alpha(0.34),
	}
}

// protocolTone gives each protocol family its own hue, so a node list is
// scannable by "what is this" before the name is read. Families reuse the
// six group inks instead of inventing new ones.
func protocolTone(c *ui.Context, proto string) accentTone {
	switch strings.ToLower(proto) {
	case "shadowsocks", "ss", "ssr":
		return groupTone(c, groupFlow)
	case "vmess":
		return groupTone(c, groupRoute)
	case "vless", "socks5":
		return groupTone(c, groupPolicy)
	case "trojan":
		return groupTone(c, groupDiag)
	case "hysteria", "hysteria2":
		return groupTone(c, groupTraffic)
	case "tuic", "http":
		return groupTone(c, groupSystem)
	}
	return groupTone(c, groupHome)
}

// kindTone colours a strategy group by how it picks a node. Direct/Reject are
// real outcomes, so they borrow the status inks; the rest take group hues.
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
		return groupTone(c, groupDiag)
	case "Direct":
		return accentTone{Base: th.Success, Soft: th.Success.Alpha(0.14), On: th.Background}
	case "Reject":
		return accentTone{Base: th.Danger, Soft: th.Danger.Alpha(0.14), On: th.Background}
	}
	return groupTone(c, groupSystem)
}

// usageTone turns a quota ratio into a bar hue: identity while there is room,
// warning near the cap, danger at it. The number is still printed next to it.
func usageTone(c *ui.Context, fraction float64) accentTone {
	t := c.Theme()
	switch {
	case fraction >= 0.9:
		return accentTone{Base: t.Danger, Soft: t.Danger.Alpha(0.14), On: t.Background}
	case fraction >= 0.7:
		return accentTone{Base: t.Warning, Soft: t.Warning.Alpha(0.14), On: t.Background}
	}
	return groupTone(c, groupRoute)
}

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
