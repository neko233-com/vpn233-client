//go:build windows

package startup

import (
	"errors"
	"fmt"

	"golang.org/x/sys/windows/registry"
)

const (
	runKey  = `Software\Microsoft\Windows\CurrentVersion\Run`
	runName = "VPN233"
)

func set(exe string, on bool) error {
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE|registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("打开启动项注册表失败: %w", err)
	}
	defer k.Close()
	if !on {
		if err := k.DeleteValue(runName); err != nil && !errors.Is(err, registry.ErrNotExist) {
			return fmt.Errorf("删除启动项失败: %w", err)
		}
		return nil
	}
	cmd := windowsRunCommand(exe)
	if err := k.SetStringValue(runName, cmd); err != nil {
		return fmt.Errorf("写入启动项失败: %w", err)
	}
	return nil
}

func windowsRunCommand(exe string) string {
	// Login launch shows the main window in the foreground, same as a normal
	// double click; --hidden stays available for callers that really want a
	// tray-only start.
	return `"` + exe + `"`
}
