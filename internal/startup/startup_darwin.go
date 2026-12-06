//go:build darwin

package startup

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func set(exe string, on bool) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("定位用户目录失败: %w", err)
	}
	path := filepath.Join(home, "Library", "LaunchAgents", "com.vpn233.client.plist")
	if !on {
		return errIfMissing(os.Remove(path))
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("创建 LaunchAgents 目录失败: %w", err)
	}
	escaped := xmlEscape(exe)
	plist := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key><string>com.vpn233.client</string>
	<key>ProgramArguments</key>
	<array><string>%s</string><string>--hidden</string></array>
	<key>RunAtLoad</key><true/>
</dict>
</plist>
`, escaped)
	if err := os.WriteFile(path, []byte(plist), 0o644); err != nil {
		return fmt.Errorf("写入 LaunchAgent 失败: %w", err)
	}
	return nil
}

func xmlEscape(s string) string {
	return strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;").Replace(s)
}
