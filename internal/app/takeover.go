package app

import (
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/neko233-com/vpn233-client/internal/interop"
	"github.com/neko233-com/vpn233-client/internal/settings"
	"github.com/neko233-com/vpn233-client/internal/sysproxy"
)

// The privileged TUN helper cannot read the view state, so the app leaves two
// small notes in the data directory: one asks the helper to clear Clash Verge,
// the other reports back what it ended.
const (
	tunReplaceMarker = "tun.replace"
	tunReplacedNote  = "clash-verge.replaced"
)

// clearTunOwnership makes room for our TUN. Clash Verge keeps a mihomo core
// alive with TUN off; if it is switched on later, both clients route the
// machine and the earlier one silently stops passing packets. Ending Verge
// first keeps exactly one tunnel. When VPN233 is not elevated the helper does
// the killing with the token its scheduled task already holds.
func (a *App) clearTunOwnership(s settings.Settings) {
	marker := filepath.Join(a.DataDir, tunReplaceMarker)
	if !s.Tun || !s.ReplaceClashVerge {
		_ = os.Remove(marker)
		return
	}
	_ = os.WriteFile(marker, []byte("1"), 0o644)
	if !sysproxy.IsElevated() {
		return
	}
	if names := interop.Quit(6 * time.Second); len(names) > 0 {
		_ = os.Remove(marker)
		joined := strings.Join(names, ", ")
		a.enqueueLog("app", "已退出 Clash Verge："+joined)
		a.post(func() { a.Notify("已退出 Clash Verge，VPN233 接管 TUN") })
	}
}

// reportTunOwnership surfaces the helper's note exactly once, then removes it
// so a later takeover with nothing to kill stays quiet.
func (a *App) reportTunOwnership() {
	path := filepath.Join(a.DataDir, tunReplacedNote)
	b, err := os.ReadFile(path)
	if err != nil || len(strings.TrimSpace(string(b))) == 0 {
		return
	}
	_ = os.Remove(path)
	joined := strings.TrimSpace(string(b))
	a.enqueueLog("app", "已退出 Clash Verge："+joined)
	a.post(func() { a.Notify("已退出 Clash Verge，VPN233 接管 TUN") })
}
