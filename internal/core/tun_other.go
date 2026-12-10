//go:build !windows

package core

import (
	"context"
	"errors"
)

// ClearStaleTunState is a no-op off Windows: there is no elevated helper.
func (m *Manager) ClearStaleTunState() {}

func (m *Manager) startElevated(ctx context.Context, configPath string) error {
	return errors.New("虚拟网卡需要管理员权限；请在具备相应权限的会话中运行")
}

func (m *Manager) stopElevated() error {
	m.mu.Lock()
	m.running = false
	m.tunTask = false
	m.pid = 0
	m.mu.Unlock()
	return nil
}

// HandleTunArgs is Windows-only.
func HandleTunArgs(args []string) bool { return false }
