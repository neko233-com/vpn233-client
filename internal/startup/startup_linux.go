//go:build linux

package startup

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func set(exe string, on bool) error {
	dir, err := os.UserConfigDir()
	if err != nil {
		return fmt.Errorf("定位配置目录失败: %w", err)
	}
	path := filepath.Join(dir, "autostart", "vpn233.desktop")
	if !on {
		return errIfMissing(os.Remove(path))
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("创建 autostart 目录失败: %w", err)
	}
	exec := `"` + strings.ReplaceAll(exe, `"`, `\"`) + `" --hidden`
	desktop := "[Desktop Entry]\n" +
		"Type=Application\n" +
		"Name=VPN233\n" +
		"Comment=VPN233 desktop client\n" +
		"Exec=" + exec + "\n" +
		"Terminal=false\n" +
		"X-GNOME-Autostart-enabled=true\n"
	if err := os.WriteFile(path, []byte(desktop), 0o644); err != nil {
		return fmt.Errorf("写入 autostart 项失败: %w", err)
	}
	return nil
}
