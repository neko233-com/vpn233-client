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
	Grid       ui.Color
	Selection  ui.Color
	White      ui.Color
	Unknown    ui.Color
	Fast       ui.Color
	Warning    ui.Color
	Slow       ui.Color
}

func mapColors() mapPalette {
	return mapPalette{
		Background: ui.Hex("#0A0D12"),
		Border:     ui.Hex("#1C2430"),
		Text:       ui.Hex("#F2F5FA"),
		Muted:      ui.Hex("#8792A5"),
		LegendText: ui.Hex("#9AA6B8"),
		Faint:      ui.Hex("#6F7B8D"),
		Accent:     ui.Hex("#6EA3FF"),
		Land:       ui.Hex("#B9C6DA"),
		Grid:       ui.Hex("#FFFFFF"),
		Selection:  ui.Hex("#F2F4EC"),
		White:      ui.Hex("#FFFFFF"),
		Unknown:    ui.Hex("#7C899C"),
		Fast:       ui.Hex("#57D98A"),
		Warning:    ui.Hex("#F5B94A"),
		Slow:       ui.Hex("#FF6B6B"),
	}
}

// theme returns the app's look: near-black surfaces with a bright blue
// accent in the dark, cool grey paper and Clash Verge blue in the light.
// Only theme tokens are overridden, so every widget follows.
func theme(c *ui.Context) *ui.Theme {
	t := *c.Theme()
	if t.Dark {
		t.Background = ui.Hex("#0C0D0F")
		t.Surface = ui.Hex("#15171A")
		t.SurfaceHover = ui.Hex("#1C1F24")
		t.SurfacePressed = ui.Hex("#24282E")
		t.Border = ui.Hex("#272B31")
		t.Text = ui.Hex("#F3F4F6")
		t.TextMuted = ui.Hex("#8B929B")
		t.Accent = ui.Hex("#4C8DFF")
		t.AccentHover = ui.Hex("#6EA3FF")
		t.AccentPressed = ui.Hex("#3B7AE0")
		t.AccentText = ui.Hex("#06111F")
		t.InactiveAccent = ui.Hex("#1E3A5F")
		t.Danger = ui.Hex("#FF6B6B")
		t.Warning = ui.Hex("#F5B94A")
		t.Success = ui.Hex("#57D98A")
		t.Inverse = ui.Hex("#F3F4F6")
		t.InverseText = ui.Hex("#0C0D0F")
	} else {
		t.Background = ui.Hex("#F5F6F8")
		t.Surface = ui.Hex("#FFFFFF")
		t.SurfaceHover = ui.Hex("#F0F2F5")
		t.SurfacePressed = ui.Hex("#E7EAF0")
		t.Border = ui.Hex("#E3E6EB")
		t.Text = ui.Hex("#1F2329")
		t.TextMuted = ui.Hex("#6B7280")
		t.Accent = ui.Hex("#2563EB")
		t.AccentHover = ui.Hex("#1D4ED8")
		t.AccentPressed = ui.Hex("#1E40AF")
		t.AccentText = ui.Hex("#FFFFFF")
		t.InactiveAccent = ui.Hex("#BFDBFE")
		t.Danger = ui.Hex("#D93F3F")
		t.Warning = ui.Hex("#B47700")
		t.Success = ui.Hex("#1F8A4C")
		t.Inverse = ui.Hex("#1F2329")
		t.InverseText = ui.Hex("#F5F6F8")
	}
	t.Radius = 8
	return &t
}
