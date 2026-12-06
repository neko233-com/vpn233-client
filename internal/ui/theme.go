package ui

import "github.com/egoist/mygo/ui"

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
