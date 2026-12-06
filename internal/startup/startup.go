package startup

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
)

// Set installs or removes the per-user login item. It never requires admin:
// Windows uses HKCU Run, macOS a LaunchAgent, Linux XDG autostart.
func Set(on bool) error {
	exe, err := os.Executable()
	if err != nil {
		return fmt.Errorf("定位可执行文件失败: %w", err)
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	switch runtime.GOOS {
	case "windows", "darwin", "linux":
		return set(exe, on)
	default:
		return fmt.Errorf("当前系统不支持开机启动: %s", runtime.GOOS)
	}
}

func errIfMissing(err error) error {
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}
