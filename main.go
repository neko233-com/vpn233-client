package main

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"log"
	"os"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/ui"
	"github.com/neko233-com/vpn233-client/internal/app"
	appui "github.com/neko233-com/vpn233-client/internal/ui"
)

func main() {
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}
	mygo.App.SetName("VPN233")
	if mygo.IsDev() {
		mygo.App.SetVersion("0.1.0")
	}

	dataDir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		log.Fatal(err)
	}
	a, err := app.New(dataDir)
	if err != nil {
		log.Fatal(err)
	}
	u := appui.New(a)
	u.Page = appui.StartPage(a.Settings.StartPage)
	if mygo.IsDev() {
		// Handy when developing visual changes: start on another page.
		if p := os.Getenv("VPN233_PAGE"); p != "" {
			u.Page = appui.StartPage(p)
		}
	}

	var (
		win  *mygo.Window
		tray *mygo.Tray
	)

	mygo.App.OnSecondInstance(func([]string, string) {
		if win != nil {
			win.Show()
			win.Focus()
		}
	})
	mygo.App.OnWindowAllClosed(func() {}) // the tray keeps the app alive
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) {
		a.Shutdown()
		if tray != nil {
			tray.Destroy()
		}
	})

	mygo.App.WhenReady(func() {
		win = mygo.NewWindow(mygo.WindowOptions{
			Title:     "VPN233",
			Width:     1160,
			Height:    780,
			MinWidth:  980,
			MinHeight: 640,
			StateKey:  "main",
			Content:   ui.View(u.View),
		})
		a.Post = win.Update
		u.Attach(win)
		win.OnClose(func(e *mygo.CloseEvent) {
			if tray == nil {
				return
			}
			e.PreventDefault()
			win.Hide()
		})
		tray = newTray(a, func() *mygo.Window { return win })
		a.ScheduleUpdates()
		if a.Settings.AutoConnect && a.ActiveID != "" {
			a.Start()
		}
	})
	if err := mygo.App.Run(); err != nil {
		log.Fatal(err)
	}
}

func newTray(a *app.App, win func() *mygo.Window) *mygo.Tray {
	t, err := mygo.NewTray(mygo.TrayOptions{Icon: trayIcon(), ToolTip: "VPN233"})
	if err != nil {
		log.Print("no tray icon: ", err)
		return nil
	}
	menu := mygo.NewMenu([]*mygo.MenuItem{
		{Label: "显示 VPN233", Click: func(*mygo.MenuItem, *mygo.Window) {
			if w := win(); w != nil {
				w.Show()
				w.Focus()
			}
		}},
		mygo.Separator(),
		{Label: "系统代理", Type: mygo.MenuItemCheckbox, Checked: a.Settings.SystemProxy,
			Click: func(it *mygo.MenuItem, _ *mygo.Window) { a.SetSystemProxy(it.Checked) }},
		mygo.Separator(),
		{Role: mygo.RoleQuit},
	})
	t.SetMenu(menu)
	return t
}

// trayIcon draws the app's bolt, lime on transparent.
func trayIcon() []byte {
	img := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	ink := color.NRGBA{R: 200, G: 247, B: 90, A: 255}
	// A lightning bolt as a polygon, scaled onto the 32px canvas.
	pts := [][2]int{{18, 2}, {7, 18}, {15, 18}, {13, 30}, {25, 13}, {17, 13}}
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			if inside(pts, x, y) {
				img.Set(x, y, ink)
			}
		}
	}
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}

func inside(poly [][2]int, x, y int) bool {
	inside := false
	j := len(poly) - 1
	for i := 0; i < len(poly); i++ {
		xi, yi := poly[i][0], poly[i][1]
		xj, yj := poly[j][0], poly[j][1]
		if (yi > y) != (yj > y) && x < (xj-xi)*(y-yi)/(yj-yi)+xi {
			inside = !inside
		}
		j = i
	}
	return inside
}
