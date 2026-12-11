package ui

import "github.com/egoist/mygo/ui"

// contentWidth is the usable width right of the 216 DIP sidebar. c.Size()
// is the whole window, so subtract the rail before choosing a layout.
func (u *UI) contentWidth(c *ui.Context) float32 {
	w, _ := c.Size()
	if w > 216 {
		w -= 216
	}
	return w
}

func (u *UI) columns(c *ui.Context, three, two float32) int {
	w := u.contentWidth(c)
	if w < two {
		return 1
	}
	if w < three {
		return 2
	}
	return 3
}
