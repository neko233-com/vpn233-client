package ui

import "github.com/egoist/mygo/ui"

// theme returns the app's look: near-black surfaces with an acid lime
// accent in the dark, paper and ink with a deep green accent in the light.
// Only theme tokens are overridden, so every widget follows.
func theme(c *ui.Context) *ui.Theme {
	t := *c.Theme()
	if t.Dark {
		t.Background = ui.Hex("#0C0D0F")
		t.Surface = ui.Hex("#15171A")
		t.SurfaceHover = ui.Hex("#1C1F24")
		t.SurfacePressed = ui.Hex("#24282E")
		t.Border = ui.Hex("#272B31")
		t.Text = ui.Hex("#F3F4F1")
		t.TextMuted = ui.Hex("#8B929B")
		t.Accent = ui.Hex("#C8F75A")
		t.AccentHover = ui.Hex("#D6FF77")
		t.AccentPressed = ui.Hex("#B4E23A")
		t.AccentText = ui.Hex("#0D1002")
		t.InactiveAccent = ui.Hex("#4B5228")
		t.Danger = ui.Hex("#FF6B6B")
		t.Warning = ui.Hex("#F5B94A")
		t.Success = ui.Hex("#57D98A")
		t.Inverse = ui.Hex("#F3F4F1")
		t.InverseText = ui.Hex("#0C0D0F")
	} else {
		t.Background = ui.Hex("#F4F4EF")
		t.Surface = ui.Hex("#FFFFFF")
		t.SurfaceHover = ui.Hex("#F1F1EA")
		t.SurfacePressed = ui.Hex("#E9E9E0")
		t.Border = ui.Hex("#E2E2D8")
		t.Text = ui.Hex("#12130F")
		t.TextMuted = ui.Hex("#6B6F66")
		t.Accent = ui.Hex("#3F6B0A")
		t.AccentHover = ui.Hex("#4C800C")
		t.AccentPressed = ui.Hex("#335707")
		t.AccentText = ui.Hex("#FFFFFF")
		t.InactiveAccent = ui.Hex("#C9D6B8")
		t.Danger = ui.Hex("#C23B3B")
		t.Warning = ui.Hex("#B47700")
		t.Success = ui.Hex("#1F8A4C")
		t.Inverse = ui.Hex("#12130F")
		t.InverseText = ui.Hex("#F4F4EF")
	}
	t.Radius = 10
	return &t
}
