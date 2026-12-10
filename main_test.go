package main

import (
	"bytes"
	"image/png"
	"strings"
	"testing"

	"github.com/egoist/mygo/ui"
	"github.com/neko233-com/vpn233-client/internal/app"
	appui "github.com/neko233-com/vpn233-client/internal/ui"
)

func TestWindowRendersAndNavigates(t *testing.T) {
	a, err := app.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	u := appui.New(a)
	tt := ui.NewTester(u.View, 1160, 780)

	if !tt.HasText("VPN233") {
		t.Fatalf("brand missing from %q", tt.Texts())
	}
	if !tt.HasText("VPN 未开启") {
		t.Fatalf("core state missing from %q", tt.Texts())
	}
	if !tt.HasText("开启 VPN") {
		t.Fatalf("vpn switch missing from %q", tt.Texts())
	}
	if bareTUN(tt.Texts()) {
		t.Fatalf("TUN must always be named 虚拟网卡 TUN: %q", tt.Texts())
	}
	if err := tt.Click("连接"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("暂无连接") {
		t.Fatalf("connections page did not render: %q", tt.Texts())
	}
	if err := tt.Click("订阅"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("把订阅链接粘进来") {
		t.Fatalf("empty profile hint missing: %q", tt.Texts())
	}
	if err := tt.Click("测试"); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"Google", "ChatGPT", "Claude", "Gemini"} {
		if !tt.HasText(name) {
			t.Fatalf("test page missing %s: %q", name, tt.Texts())
		}
	}
	if err := tt.Click("进程"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("后台进程") || !tt.HasText("mihomo") {
		t.Fatalf("process page did not render: %q", tt.Texts())
	}
	if err := tt.Click("设置"); err != nil {
		t.Fatal(err)
	}
	if !tt.HasText("网络") || !tt.HasText("内核") {
		t.Fatalf("settings page did not render: %q", tt.Texts())
	}
	if !tt.HasText("虚拟网卡 TUN") || bareTUN(tt.Texts()) {
		t.Fatalf("settings must name the switch 虚拟网卡 TUN: %q", tt.Texts())
	}
}

// bareTUN reports any TUN mention the user can see that is not spelled out as
// 虚拟网卡 TUN, the only name the app is allowed to show.
func bareTUN(texts []string) bool {
	return strings.Contains(strings.ReplaceAll(strings.Join(texts, "\n"), "虚拟网卡 TUN", ""), "TUN")
}

func TestSidebarUsesDailyOrder(t *testing.T) {
	a, err := app.New(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	u := appui.New(a)
	tt := ui.NewTester(u.View, 1160, 780)
	text := strings.Join(tt.Texts(), "\n")
	last := -1
	for _, label := range []string{"首页", "订阅", "节点", "测试", "地图", "连接", "规则", "日志", "进程", "设置"} {
		at := strings.Index(text, label)
		if at < 0 {
			t.Fatalf("sidebar label %q missing", label)
		}
		if at <= last {
			t.Fatalf("sidebar label %q is out of order", label)
		}
		last = at
	}
}

func TestHideOnClose(t *testing.T) {
	if !hideOnClose(true, false) {
		t.Fatal("window close should hide while the tray is alive")
	}
	if hideOnClose(false, false) {
		t.Fatal("window close should exit when there is no tray")
	}
	if hideOnClose(true, true) {
		t.Fatal("quit must not be intercepted by the hide path")
	}
}

func TestTrayIconIsA32pxPNG(t *testing.T) {
	img, err := png.Decode(bytes.NewReader(trayIcon()))
	if err != nil {
		t.Fatal(err)
	}
	if b := img.Bounds(); b.Dx() != 32 || b.Dy() != 32 {
		t.Fatalf("tray icon size %dx%d", b.Dx(), b.Dy())
	}
}
