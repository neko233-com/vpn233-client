package main

import (
	"bytes"
	"fmt"
	"image"
	"image/color"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/egoist/mygo"
	"github.com/egoist/mygo/plugins/updater"
	"github.com/egoist/mygo/plugins/updater/native"
	"github.com/egoist/mygo/ui"
	"github.com/neko233-com/vpn233-client/internal/app"
	"github.com/neko233-com/vpn233-client/internal/core"
	"github.com/neko233-com/vpn233-client/internal/startup"
	appui "github.com/neko233-com/vpn233-client/internal/ui"
)

// hideOnClose reports whether clicking the window close button should hide to
// the tray. A real quit must not be intercepted by the same hide path.
func hideOnClose(hasTray, quitRequested bool) bool {
	return hasTray && !quitRequested
}

func main() {
	// The elevated TUN helper and task installer run before any GUI or
	// single-instance machinery; they are not a second app instance.
	if core.HandleTunArgs(os.Args[1:]) {
		return
	}
	// Check for a new build every ten minutes while the app is open. The
	// plugin defaults to once a day, which is too slow for a small tool that
	// people keep running all day.
	mygo.Use(native.New(updater.Options{Interval: 10 * time.Minute}))
	mygo.App.SetName("VPN233")
	if mygo.IsDev() {
		mygo.App.SetVersion("0.1.0")
	}
	// Headless commands run before the single-instance lock, otherwise they
	// would silently do nothing while the window is open.
	if len(os.Args) > 2 && os.Args[1] == "--cli" {
		dataDir, err := mygo.App.Path(mygo.PathUserData)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
		os.Exit(runCLI(dataDir, os.Args[2:]))
	}
	if !acquireSingleInstance() {
		return
	}
	if !mygo.App.RequestSingleInstanceLock() {
		return
	}

	dataDir, err := mygo.App.Path(mygo.PathUserData)
	if err != nil {
		log.Fatal(err)
	}
	startHidden := false
	for _, arg := range os.Args[1:] {
		if arg == "--hidden" {
			startHidden = true
		}
	}
	a, err := app.New(dataDir)
	if err != nil {
		log.Fatal(err)
	}
	// Autostart is a default, not a one-time choice: a reinstall to a new path
	// or a cleaned Run key heals on the next launch. A dev run must not write
	// the throwaway binary into the login item.
	if !mygo.IsDev() && a.Settings.LaunchAtLogin {
		if err := startup.Set(true); err != nil {
			log.Print("startup item: ", err)
		}
	}
	if dir, err := mygo.App.Path(mygo.PathResources); err == nil {
		a.UseBundledCore(dir)
	} else if exe, err := os.Executable(); err == nil {
		// A plain `go build` preview has no app bundle to query; look next to
		// the binary so the staged core and rule databases are still found.
		a.UseBundledCore(filepath.Join(filepath.Dir(exe), "resources"))
	}
	u := appui.New(a)
	u.UpdateCheck = updater.CheckForUpdates
	u.UpdateAuto = updater.AutomaticChecks
	u.UpdateSetAuto = updater.SetAutomaticChecks
	u.UpdateAutoDownload = updater.AutomaticDownloads
	u.UpdateSetAutoDownload = updater.SetAutomaticDownloads
	u.UpdateAvailable = updater.AvailableVersion
	u.Page = appui.StartPage(a.Settings.StartPage)
	if mygo.IsDev() {
		// Handy when developing visual changes: start on another page.
		if p := os.Getenv("VPN233_PAGE"); p != "" {
			u.Page = appui.StartPage(p)
		}
	}

	var (
		win           *mygo.Window
		tray          *mygo.Tray
		quitRequested bool
	)

	mygo.App.OnSecondInstance(func([]string, string) {
		if win == nil {
			return
		}
		if win.IsMinimized() {
			win.Restore()
		}
		a.SetBackground(false)
		win.Show()
		win.Focus()
	})
	mygo.App.OnWindowAllClosed(func() {
		if tray == nil {
			mygo.App.Quit()
		}
	}) // a live tray keeps the app alive
	mygo.App.OnBeforeQuit(func(*mygo.QuitEvent) {
		quitRequested = true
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
			MinWidth:  1000,
			MinHeight: 660,
			StateKey:  "main",
			Content:   ui.View(u.View),
		})
		win.SetAlwaysOnTop(false)
		if err := win.SetIcon(trayIcon()); err != nil {
			log.Print("window icon: ", err)
		}
		a.Post = win.Update
		u.Attach(win)
		// The main window opens in the foreground by default: a normal launch
		// must not leave the app sitting as a background-only process.
		win.Show()
		win.Focus()
		win.OnClose(func(e *mygo.CloseEvent) {
			if !hideOnClose(tray != nil, quitRequested) {
				return
			}
			e.PreventDefault()
			win.Hide()
			a.SetBackground(true)
		})
		tray = newTray(a, func() *mygo.Window { return win })
		if startHidden && tray != nil {
			win.Hide()
			a.SetBackground(true)
		}
		a.ScheduleUpdates()
		// First launch on a machine still running Clash Verge: adopt its
		// config automatically so the switch is seamless, no manual import.
		// The import adopts the tunnel and starts the core when it finishes.
		if a.ActiveID == "" && app.ClashVergeConfig() != "" {
			a.ImportFromClashVerge()
		}
		// Keep the core warm like Clash Verge: opening the app makes nodes,
		// rules and logs readable without a connect step. Traffic takeover
		// still follows the user's own switches.
		if a.ActiveID != "" && (a.Settings.CoreAutostart || a.Settings.AutoConnect) {
			// System proxy is a real takeover too: it must start the core so
			// the proxy is actually applied after a restart.
			if a.Settings.Tun || a.Settings.SystemProxy {
				a.Start()
			} else {
				a.WarmCore()
			}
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
				a.SetBackground(false)
				w.Show()
				w.Focus()
			}
		}},
		mygo.Separator(),
		{Label: "开启 VPN", Type: mygo.MenuItemCheckbox, Checked: a.Settings.Tun || a.Settings.SystemProxy,
			Click: func(*mygo.MenuItem, *mygo.Window) {
				if a.Settings.Tun {
					a.SetTun(false)
				} else if a.Settings.SystemProxy {
					a.SetSystemProxy(false)
				} else {
					// System proxy keeps direct networking (and this agent)
					// online; TUN is only for users who explicitly ask for it.
					a.SetSystemProxy(true)
				}
			}},
		mygo.Separator(),
		updater.MenuItem(),
		mygo.Separator(),
		{Role: mygo.RoleQuit},
	})
	t.SetMenu(menu)
	return t
}

// trayIcon draws the new V mark: black rounded tile, white V and a thin
// white rim so it stays visible on both light and dark taskbars.
func trayIcon() []byte {
	img := image.NewNRGBA(image.Rect(0, 0, 32, 32))
	black := color.NRGBA{R: 0, G: 0, B: 0, A: 255}
	white := color.NRGBA{R: 245, G: 245, B: 245, A: 255}
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			if !insideRounded(x, y, 1, 1, 30, 30, 7) {
				continue
			}
			if !insideRounded(x, y, 3, 3, 26, 26, 5) {
				img.Set(x, y, white)
				continue
			}
			img.Set(x, y, black)
		}
	}
	// A sharp V, optically centered in the tile.
	v := [][2]int{{7, 9}, {12, 9}, {16, 20}, {20, 9}, {25, 9}, {19, 26}, {13, 26}}
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			if inside(v, x, y) {
				img.Set(x, y, white)
			}
		}
	}
	var b bytes.Buffer
	_ = png.Encode(&b, img)
	return b.Bytes()
}

func insideRounded(x, y, rx, ry, w, h, r int) bool {
	if x < rx || y < ry || x >= rx+w || y >= ry+h {
		return false
	}
	left, top := rx+r, ry+r
	right, bottom := rx+w-r, ry+h-r
	switch {
	case x < left && y < top:
		return (x-left)*(x-left)+(y-top)*(y-top) <= r*r
	case x >= right && y < top:
		return (x-right)*(x-right)+(y-top)*(y-top) <= r*r
	case x < left && y >= bottom:
		return (x-left)*(x-left)+(y-bottom)*(y-bottom) <= r*r
	case x >= right && y >= bottom:
		return (x-right)*(x-right)+(y-bottom)*(y-bottom) <= r*r
	}
	return true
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
