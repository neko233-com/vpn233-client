//go:build windows

package core

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/windows"
)

// TUN needs an administrator token. Rather than asking the user to restart
// the whole app elevated, the first TUN start registers a hidden, on-demand
// scheduled task that runs only the core helper as the current user with the
// highest token. Later starts need no UAC prompt.
const tunTaskName = "VPN233Core"

func (m *Manager) taskDataDir() string {
	if m.DataDir != "" {
		return m.DataDir
	}
	return filepath.Dir(m.Dir)
}

func (m *Manager) tunPIDPath() string  { return filepath.Join(m.taskDataDir(), "tun.pid") }
func (m *Manager) tunStopPath() string { return filepath.Join(m.taskDataDir(), "tun.stop") }
func (m *Manager) tunParentPath() string {
	return filepath.Join(m.taskDataDir(), "tun.parent")
}

// ClearStaleTunState drops heartbeat files left by a previous app run and
// ends a helper that still watches a dead parent PID. Without it the helper
// kills a freshly started core within seconds, which looks like a kernel that
// refuses to start. Call before every core start; the elevated launcher writes
// a fresh parent file immediately afterwards.
func (m *Manager) ClearStaleTunState() {
	paths := []string{m.tunParentPath(), m.tunStopPath(), m.tunPIDPath()}
	stale := false
	for _, p := range paths {
		if _, err := os.Stat(p); err == nil {
			stale = true
			break
		}
	}
	// Clean starts are the common case: skip the schtasks round trip when the
	// previous run left no helper state behind.
	if !stale {
		return
	}
	_ = endScheduledTask()
	for _, p := range paths {
		_ = os.Remove(p)
	}
}

// StartElevated starts the core through the hidden TUN task. The task is
// created on first use with one UAC prompt; it is reused afterwards.
func (m *Manager) startElevated(ctx context.Context, configPath string) error {
	if m.ProtectedBin == "" {
		return errors.New("安装包缺少内置内核，请重新安装 VPN233")
	}
	if st, err := os.Stat(m.ProtectedBin); err != nil || st.IsDir() {
		return errors.New("安装包缺少内置内核，请重新安装 VPN233")
	}
	if err := m.ensureTunTask(ctx); err != nil {
		return err
	}
	if err := os.MkdirAll(m.Dir, 0o755); err != nil {
		return err
	}
	_ = os.MkdirAll(m.LogDir, 0o755)
	logPath := filepath.Join(m.LogDir, "core.log")
	if _, err := os.Stat(logPath); os.IsNotExist(err) {
		if err := os.WriteFile(logPath, nil, 0o644); err != nil {
			return fmt.Errorf("准备内核日志：%w", err)
		}
	}
	if err := os.WriteFile(m.tunParentPath(), []byte(strconv.Itoa(os.Getpid())), 0o644); err != nil {
		return fmt.Errorf("记录虚拟网卡父进程：%w", err)
	}
	_ = os.Remove(m.tunStopPath())
	_ = os.Remove(m.tunPIDPath())
	if err := runScheduledTask(); err != nil {
		// A task left by an older install can point at a removed helper.
		// Recreate it once rather than making the user repair it by hand.
		_ = deleteScheduledTask()
		m.tunTaskReady.Store(false)
		if e := m.ensureTunTask(ctx); e != nil {
			return e
		}
		if e := runScheduledTask(); e != nil {
			return fmt.Errorf("启动虚拟网卡内核：%w", e)
		}
	}
	// Task Scheduler occasionally starts the hidden helper but the helper
	// exits before it writes tun.pid (antivirus scan, a stale task token, or
	// a previous helper still winding down). Retry once: a manual retry has
	// always recovered, and this keeps the VPN switch from failing silently.
	if !m.waitTunPID(6 * time.Second) {
		_ = endScheduledTask()
		time.Sleep(400 * time.Millisecond)
		if e := runScheduledTask(); e != nil {
			return fmt.Errorf("重新启动虚拟网卡内核：%w", e)
		}
		if !m.waitTunPID(8 * time.Second) {
			return errors.New("虚拟网卡内核没有启动，请重试")
		}
	}

	m.mu.Lock()
	m.cmd = nil
	m.running = true
	m.tunTask = true
	m.pid = 0
	m.startedAt = time.Now()
	m.lastErr = ""
	m.mu.Unlock()

	go m.tailLog(logPath)
	go m.watchElevated()
	return nil
}

func (m *Manager) watchElevated() {
	start := time.Now()
	hadPID := false
	for {
		m.mu.Lock()
		running, task := m.running, m.tunTask
		m.mu.Unlock()
		if !running || !task {
			return
		}
		pid := readIntFile(m.tunPIDPath())
		if pid > 0 {
			hadPID = true
			m.mu.Lock()
			m.pid = pid
			m.mu.Unlock()
			if !processAlive(uint32(pid)) {
				m.mu.Lock()
				m.running = false
				m.tunTask = false
				m.pid = 0
				m.lastErr = "内核进程已退出"
				stopping := m.stopping
				cb := m.onExit
				m.mu.Unlock()
				if cb != nil && !stopping {
					cb("内核进程已退出")
				}
				return
			}
		} else if hadPID {
			// The helper removes tun.pid as it cleans up, so a vanished pid
			// after one existed is the core exiting, not the helper failing
			// before it started. Tell the app so it can auto-restart.
			m.mu.Lock()
			m.running = false
			m.tunTask = false
			m.pid = 0
			m.lastErr = "内核进程已退出"
			stopping := m.stopping
			cb := m.onExit
			m.mu.Unlock()
			if cb != nil && !stopping {
				cb("内核进程已退出")
			}
			return
		} else if time.Since(start) > 30*time.Second {
			// The helper never wrote a pid: it failed before starting mihomo.
			m.mu.Lock()
			m.running = false
			m.tunTask = false
			m.lastErr = "虚拟网卡内核没有启动"
			m.mu.Unlock()
			return
		}
		time.Sleep(500 * time.Millisecond)
	}
}

func (m *Manager) waitTunPID(timeout time.Duration) bool {
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if readIntFile(m.tunPIDPath()) > 0 {
			return true
		}
		time.Sleep(100 * time.Millisecond)
	}
	return false
}

func (m *Manager) stopElevated() error {
	// The helper polls this flag, kills mihomo, then removes its pid file.
	_ = os.WriteFile(m.tunStopPath(), []byte("1"), 0o644)
	deadline := time.Now().Add(6 * time.Second)
	for time.Now().Before(deadline) {
		pid := readIntFile(m.tunPIDPath())
		if pid == 0 || !processAlive(uint32(pid)) {
			break
		}
		time.Sleep(120 * time.Millisecond)
	}
	if pid := readIntFile(m.tunPIDPath()); pid > 0 && processAlive(uint32(pid)) {
		_ = endScheduledTask()
		// Give the task a moment to terminate the helper.
		for i := 0; i < 20; i++ {
			if !processAlive(uint32(pid)) {
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
	}
	stillAlive := false
	if pid := readIntFile(m.tunPIDPath()); pid > 0 && processAlive(uint32(pid)) {
		stillAlive = true
	}
	m.mu.Lock()
	m.running = false
	m.tunTask = false
	m.pid = 0
	m.stopping = false
	m.mu.Unlock()
	_ = os.Remove(m.tunPIDPath())
	if stillAlive {
		return errors.New("虚拟网卡内核没有停止")
	}
	return nil
}

func (m *Manager) ensureTunTask(ctx context.Context) error {
	if m.tunTaskReady.Load() {
		return nil
	}
	if scheduledTaskExists() {
		m.tunTaskReady.Store(true)
		return nil
	}
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	dataDir := m.taskDataDir()
	sid, err := currentUserSID()
	if err != nil {
		return err
	}
	errFile := filepath.Join(dataDir, "tun-task.err")
	_ = os.Remove(errFile)
	args := fmt.Sprintf(`--install-tun-task --data "%s" --sid "%s"`, dataDir, sid)
	if elevated() {
		cmd := exec.Command(exe, "--install-tun-task", "--data", dataDir, "--sid", sid)
		hideWindow(cmd)
		if out, err := cmd.CombinedOutput(); err != nil {
			return fmt.Errorf("注册虚拟网卡任务：%v %s", err, strings.TrimSpace(string(out)))
		}
	} else {
		if err := shellRunAs(exe, args); err != nil {
			return fmt.Errorf("请求管理员权限：%w", err)
		}
	}
	deadline := time.Now().Add(90 * time.Second)
	for time.Now().Before(deadline) {
		if scheduledTaskExists() {
			_ = os.Remove(errFile)
			m.tunTaskReady.Store(true)
			return nil
		}
		if b, err := os.ReadFile(errFile); err == nil && len(b) > 0 {
			return errors.New(strings.TrimSpace(string(b)))
		}
		if ctx.Err() != nil {
			return ctx.Err()
		}
		time.Sleep(250 * time.Millisecond)
	}
	return errors.New("虚拟网卡授权没有完成")
}

func scheduledTaskExists() bool {
	cmd := exec.Command("schtasks.exe", "/Query", "/TN", tunTaskName)
	hideWindow(cmd)
	return cmd.Run() == nil
}

func runScheduledTask() error {
	cmd := exec.Command("schtasks.exe", "/Run", "/TN", tunTaskName)
	hideWindow(cmd)
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("%v %s", err, strings.TrimSpace(string(out)))
	}
	return nil
}

func endScheduledTask() error {
	cmd := exec.Command("schtasks.exe", "/End", "/TN", tunTaskName)
	hideWindow(cmd)
	return cmd.Run()
}

func deleteScheduledTask() error {
	cmd := exec.Command("schtasks.exe", "/Delete", "/TN", tunTaskName, "/F")
	hideWindow(cmd)
	return cmd.Run()
}

func shellRunAs(exe, args string) error {
	verb, err := windows.UTF16PtrFromString("runas")
	if err != nil {
		return err
	}
	file, err := windows.UTF16PtrFromString(exe)
	if err != nil {
		return err
	}
	argp, err := windows.UTF16PtrFromString(args)
	if err != nil {
		return err
	}
	cwd, err := windows.UTF16PtrFromString(filepath.Dir(exe))
	if err != nil {
		return err
	}
	if err := windows.ShellExecute(0, verb, file, argp, cwd, windows.SW_HIDE); err != nil {
		return err
	}
	return nil
}

func currentUserSID() (string, error) {
	u, err := windows.GetCurrentProcessToken().GetTokenUser()
	if err != nil {
		return "", err
	}
	if u.User.Sid == nil {
		return "", errors.New("无法读取当前用户 SID")
	}
	return u.User.Sid.String(), nil
}

func elevated() bool {
	return windows.GetCurrentProcessToken().IsElevated()
}

func readIntFile(path string) int {
	b, err := os.ReadFile(path)
	if err != nil {
		return 0
	}
	n, _ := strconv.Atoi(strings.TrimSpace(string(b)))
	return n
}

func processAlive(pid uint32) bool {
	if pid == 0 {
		return false
	}
	h, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(h)
	var code uint32
	if err := windows.GetExitCodeProcess(h, &code); err != nil {
		return false
	}
	return code == 259 // STILL_ACTIVE
}
