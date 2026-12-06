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
		Fast:       ui.Hex("#0F7B3F"),
		Warning:    ui.Hex("#B45309"),
		Slow:       ui.Hex("#D93025"),
	}
}

// theme returns the app's look: Vercel-style black and white, crisp
// neutral borders, no decorative brand blue. Status colors are the only
// saturated colors, so green/amber/red always mean state, not decoration.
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
