//go:build windows

package sysproxy

import (
	"fmt"
	"strconv"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const settingsPath = `Software\Microsoft\Windows\CurrentVersion\Internet Settings`

// IsElevated reports whether the process can create a TUN adapter.
func IsElevated() bool {
	return windows.GetCurrentProcessToken().IsElevated()
}

func enable(port int) error {
	key, _, err := registry.CreateKey(registry.CURRENT_USER, settingsPath, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	addr := "127.0.0.1:" + strconv.Itoa(port)
	if err := key.SetStringValue("ProxyServer", addr); err != nil {
		return err
	}
	if err := key.SetStringValue("ProxyOverride", "<local>;127.*;10.*;172.16.*;192.168.*"); err != nil {
		return err
	}
	if err := key.SetDWordValue("ProxyEnable", 1); err != nil {
		return err
	}
	return refresh()
}

func disable() error {
	key, err := registry.OpenKey(registry.CURRENT_USER, settingsPath, registry.SET_VALUE)
	if err != nil {
		return err
	}
	defer key.Close()
	if err := key.SetDWordValue("ProxyEnable", 0); err != nil {
		return err
	}
	return refresh()
}

func enabled() bool {
	key, err := registry.OpenKey(registry.CURRENT_USER, settingsPath, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	defer key.Close()
	v, _, err := key.GetIntegerValue("ProxyEnable")
	return err == nil && v == 1
}

// refresh tells WinINet (IE, Edge, most desktop apps) to reread the settings.
func refresh() error {
	const (
		internetOptionRefresh         = 37
		internetOptionSettingsChanged = 39
	)
	wininet := windows.NewLazySystemDLL("wininet.dll")
	setOption := wininet.NewProc("InternetSetOptionW")
	for _, opt := range []uintptr{internetOptionSettingsChanged, internetOptionRefresh} {
		r, _, err := setOption.Call(0, opt, 0, 0)
		if r == 0 {
			return fmt.Errorf("InternetSetOption(%d): %w", opt, err)
		}
	}
	return nil
}
