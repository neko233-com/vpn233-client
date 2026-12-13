// Package app is the state and behaviour of VPN233: the core process,
// profiles, polling and the actions the interface triggers.
package app

import (
	"context"
	"encoding/json"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/neko233-com/vpn233-client/internal/core"
	"github.com/neko233-com/vpn233-client/internal/profile"
	"github.com/neko233-com/vpn233-client/internal/settings"
	"github.com/neko233-com/vpn233-client/internal/startup"
	"github.com/neko233-com/vpn233-client/internal/sysproxy"
)

// LogEntry is one line shown on the logs page.
type LogEntry struct {
	Time    time.Time
	Level   string
	Message string
}

// TrafficPoint is one second of throughput for the dashboard chart.
type TrafficPoint struct {
	Up   int64
	Down int64
}

// NodeInfo is one real node from the active configuration.
type NodeInfo struct {
	Name    string
	Type    string
	UDP     bool
	Delay   int
	Current bool
}

// ConnRate is the current speed of one connection, in bytes per second.
type ConnRate struct {
	Up   int64
	Down int64
}

// App is the whole application state. Its fields are read by the view on
// the main thread; background work publishes changes through Post.
type App struct {
	DataDir  string
	Settings settings.Settings
	Store    *profile.Store
	Core     *core.Manager

	Profiles   []profile.Profile
	ActiveID   string
	ActiveName string

	Running       bool
	Busy          bool
	CoreInstalled bool
	// runtimeMixedPort and runtimeControllerPort are what the running core
	// actually bound after pickPort moved off a busy port. Settings keeps the
	// user's request; every API call must use these instead, or a busy launch
	// leaves the UI polling a port the core never opened.
	runtimeMixedPort      int
	runtimeControllerPort int
	CoreVersion           string
	Installing            bool
	InstallProgress       float64
	LastError             string

	Groups       []core.Proxy
	Proxies      map[string]core.Proxy
	PrimaryGroup string
	Rules        []core.Rule
	RulesLoaded  bool
	Logs         []LogEntry
	UpSpeed      int64
	DownSpeed    int64
	UpTotal      int64
	DownTotal    int64
	SessionUp    int64
	SessionDown  int64
	StartedAt    time.Time
	Node         string
	NodeDelay    int
	Connections  int
	Delays       map[string]int
	History      []TrafficPoint

	ActiveConnections []core.Connection
	ConnRates         map[string]ConnRate
	ClosedConnections []ClosedConnection

	// TrafficApps and TrafficHosts are the session's traffic ranking, rolled
	// up from per-connection deltas. They answer "who used the bandwidth".
	TrafficApps   []TrafficStat
	TrafficHosts  []TrafficStat
	TrafficSince  time.Time
	TrafficClosed int
	trafficApp    map[string]*trafficAgg
	trafficHost   map[string]*trafficAgg
	trafficKey    map[string]trafficPair

	// CoreError is set after repeated controller polling failures or when the
	// core process exits. A successful poll clears it.
	CoreError    string
	PollFailures int

	// coreRestarts counts consecutive crash restarts, reset on a clean start.
	coreRestarts int

	// Toast is the last one-line message; ToastSeq lets the view show each
	// message once.
	Toast    string
	ToastSeq int

	// Post runs fn on the main thread, through Window.Update. It is set by
	// main once the window exists.
	Post func(func())

	mu       sync.Mutex
	pollStop context.CancelFunc
	logStop  context.CancelFunc
	closed   bool
	proxySet bool
	lastUp   int64
	lastDown int64
	lastAt   time.Time

	connPrev   map[string]core.Connection
	connPrevAt time.Time
	logQueue   *logQueue
	updateMu   sync.Mutex

	// autoPicked remembers groups where the default node was already
	// applied, so a failing API call is not retried every poll.
	autoPicked map[string]bool

	// background is true while the window is hidden to the tray. Poll loops
	// slow down so a resident client stays near idle.
	background atomic.Bool
}

// New loads settings and profiles from dataDir.
func New(dataDir string) (*App, error) {
	s, err := settings.Load(dataDir)
	if err != nil {
		return nil, err
	}
	store, err := profile.Open(filepath.Join(dataDir, "profiles"))
	if err != nil {
		return nil, err
	}
	bin := s.CorePath
	if bin == "" {
		bin = filepath.Join(dataDir, "core", exeName())
	}
	a := &App{
		DataDir:    dataDir,
		Settings:   s,
		Store:      store,
		Profiles:   store.List(),
		Delays:     map[string]int{},
		Proxies:    map[string]core.Proxy{},
		ConnRates:  map[string]ConnRate{},
		autoPicked: map[string]bool{},
	}
	a.logQueue = newLogQueue()
	go a.logQueue.run(a)
	// Persist generated defaults (the controller secret in particular).
	_ = s.Save(dataDir)
	a.ActiveID = s.ActiveProfile
	a.Core = core.New(filepath.Join(dataDir, "core"), filepath.Join(dataDir, "logs"), bin)
	a.Core.DataDir = dataDir
	if a.ActiveID == "" && len(a.Profiles) > 0 {
		a.ActiveID = a.Profiles[0].ID
	}
	a.ActiveName = a.activeName()
	a.CoreInstalled = a.Core.BinExists()
	a.Core.OnLine(func(line string) {
		a.enqueueLog("core", line)
	})
	a.Core.OnExit(func(reason string) {
		a.post(func() { a.onCoreExit(reason) })
	})
	go func() {
		v, err := a.Core.Version()
		if err == nil {
			a.post(func() { a.CoreVersion = cleanVersion(v); a.CoreInstalled = true })
		}
	}()
	return a, nil
}

func exeName() string {
	if filepath.Separator == '\\' {
		return "vpn233-engine.exe"
	}
	return "vpn233-engine"
}

// UseBundledCore releases the mihomo build shipped in the app's resources
// into the writable data directory. A release install therefore has a working
// core on first launch without downloading anything.
func (a *App) UseBundledCore(resourceDir string) {
	// Rule databases first: without them the core tries to download a MMDB
	// before its API listens, which fails on networks that cannot reach it.
	if err := a.Core.EnsureGeo(resourceDir); err != nil {
		a.enqueueLog("app", "规则库释放失败："+firstLine(err.Error()))
	}
	if a.Settings.CorePath != "" {
		return
	}
	src := core.BundledCorePath(resourceDir)
	if src == "" {
		return
	}
	a.Core.ProtectedBin = src
	if err := a.Core.InstallBundled(src); err != nil {
		a.enqueueLog("app", "内置内核释放失败："+firstLine(err.Error()))
		return
	}
	a.CoreInstalled = a.Core.BinExists()
}

func cleanVersion(v string) string {
	v = strings.TrimSpace(v)
	v = strings.TrimPrefix(v, "Mihomo ")
	v = strings.TrimPrefix(v, "vpn233-engine ")
	v = strings.TrimSuffix(v, " (clash-lib)")
	return v
}

func (a *App) post(fn func()) {
	a.mu.Lock()
	closed := a.closed
	a.mu.Unlock()
	if closed || a.Post == nil {
		return
	}
	a.Post(fn)
}

// Notify shows a toast, on the main thread.
func (a *App) Notify(msg string) {
	a.Toast = msg
	a.ToastSeq++
}

func (a *App) activeName() string {
	for _, p := range a.Profiles {
		if p.ID == a.ActiveID {
			return p.Name
		}
	}
	return ""
}

func (a *App) activeProfile() (profile.Profile, bool) {
	for _, p := range a.Profiles {
		if p.ID == a.ActiveID {
			return p, true
		}
	}
	return profile.Profile{}, false
}

// MixedPort is the port the running core actually listens on, falling back
// to the configured value before the first start.
func (a *App) MixedPort() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.runtimeMixedPort > 0 {
		return a.runtimeMixedPort
	}
	return a.Settings.MixedPort
}

// ControllerPort is the controller port the running core actually listens on.
func (a *App) ControllerPort() int {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.runtimeControllerPort > 0 {
		return a.runtimeControllerPort
	}
	return a.Settings.ControllerPort
}

func (a *App) setRuntimePorts(mixed, controller int) {
	a.mu.Lock()
	a.runtimeMixedPort = mixed
	a.runtimeControllerPort = controller
	a.mu.Unlock()
}

// writeRuntimePorts leaves the ports the running core actually bound next to
// the settings, so headless commands in another process can find the
// controller even after a busy port moved it.
func (a *App) writeRuntimePorts(mixed, controller int) {
	data, err := json.Marshal(struct {
		Mixed      int `json:"mixed"`
		Controller int `json:"controller"`
	}{mixed, controller})
	if err != nil {
		return
	}
	_ = os.WriteFile(filepath.Join(a.DataDir, "runtime-ports.json"), data, 0o600)
}

func (a *App) client() *core.Client {
	return core.NewClient(fmt.Sprintf("127.0.0.1:%d", a.ControllerPort()), a.Settings.Secret)
}

func (a *App) dnsPatch() core.DNSPatch {
	d := a.Settings.DNS
	return core.DNSPatch{
		Mode:               d.Mode,
		IPv6:               d.IPv6,
		Nameservers:        d.Nameservers,
		Fallback:           d.Fallback,
		DefaultNameservers: d.DefaultNameservers,
		Hosts:              d.Hosts,
	}
}

func (a *App) configOptions() core.ConfigOptions {
	return core.ConfigOptions{
		MixedPort:      a.MixedPort(),
		ControllerAddr: fmt.Sprintf("127.0.0.1:%d", a.ControllerPort()),
		Secret:         a.Settings.Secret,
		Mode:           a.Settings.Mode,
		LogLevel:       a.Settings.LogLevel,
		AllowLAN:       a.Settings.AllowLAN,
		IPv6:           a.Settings.IPv6,
		Tun:            a.Settings.Tun,
		DNS:            a.dnsPatch(),
	}
}

// saveSettings writes the settings and remembers the active profile.
func (a *App) saveSettings() {
	a.Settings.ActiveProfile = a.ActiveID
	if err := a.Settings.Save(a.DataDir); err != nil {
		a.Notify("保存设置失败：" + err.Error())
	}
}

// prepareCore releases the bundled core or, as a fallback, downloads it. It
// then starts the core the user asked for; no manual install step is needed.
func (a *App) prepareCore() {
	if a.Installing {
		return
	}
	a.Installing = true
	a.InstallProgress = 0
	go func() {
		var err error
		if a.Core.ProtectedBin != "" {
			err = a.Core.InstallBundled(a.Core.ProtectedBin)
		}
		if err != nil || !a.Core.BinExists() {
			err = fmt.Errorf("安装包缺少内置 vpn233-engine，请重新安装 VPN233")
		}
		a.post(func() {
			a.Installing = false
			if err != nil {
				a.LastError = err.Error()
				a.Notify("内核准备失败：" + firstLine(err.Error()))
				return
			}
			a.CoreInstalled = true
			a.Start()
		})
		if err == nil {
			if v, verr := a.Core.Version(); verr == nil {
				a.post(func() { a.CoreVersion = cleanVersion(v) })
			}
		}
	}()
}

// Start launches the core with the active profile.
func (a *App) Start() {
	if a.Running || a.Busy || a.Installing {
		return
	}
	p, ok := a.activeProfile()
	if !ok {
		a.Notify("先添加一个订阅或配置文件")
		return
	}
	if !a.Core.BinExists() {
		a.prepareCore()
		return
	}
	s := a.Settings
	a.Busy = true
	a.LastError = ""
	a.CoreError = ""
	a.PollFailures = 0
	go func() {
		version, err := a.bootCore(s, p)
		a.post(func() {
			a.Busy = false
			if err != nil {
				a.LastError = err.Error()
				a.Notify("启动失败：" + firstLine(err.Error()))
				a.enqueueLog("app", "内核启动失败："+firstLine(err.Error()))
				return
			}
			a.Running = true
			a.coreRestarts = 0
			a.CoreVersion = version
			a.StartedAt = time.Now()
			a.resetLiveState(false)
			a.Rules, a.RulesLoaded = nil, false
			a.startPolling()
			a.autoPickNode()
			if s.SystemProxy {
				a.SetSystemProxy(true)
			}
		})
	}()
}

// checkPort reports whether the port can be bound on loopback.
func checkPort(port int) error {
	l, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return fmt.Errorf("端口 %d 已被占用", port)
	}
	return l.Close()
}

// reservedPort marks the ports other proxy clients take by default (Clash
// Verge and mihomo): 7890/7891/7897 mixed and http, 9090/9097 controller,
// 5335/5353 DNS. VPN233 never claims them, so both can run side by side.
func reservedPort(port int) bool {
	switch port {
	case 7890, 7891, 7897, 9090, 9097, 5335, 5353:
		return true
	}
	return false
}

// pickPort returns want when it is free, else the next free port within 20
// tries. A port owned by Clash Verge or any other tool must not leave the
// core dead, so the app quietly moves instead of asking the user to edit
// settings. avoid keeps the controller off the proxy port.
func pickPort(want int, avoid int) int {
	for p := want; p < want+20 && p <= 65535; p++ {
		if p == avoid || reservedPort(p) {
			continue
		}
		if checkPort(p) == nil {
			return p
		}
	}
	return want
}

// bootCore prepares the runtime config and starts the process, waiting for
// its API. It runs off the main thread and touches no UI state.
func (a *App) bootCore(s settings.Settings, p profile.Profile) (string, error) {
	// A restart can reach here while the old process is still shutting down;
	// starting a second core on the same config would fail with a busy port.
	if a.Core.Running() {
		_ = a.Core.Stop()
	}
	wantMixed, wantCtrl := s.MixedPort, s.ControllerPort
	// Ports other proxy clients own by default are never taken, even when they
	// happen to be free right now: Clash Verge can start later and would then
	// collide with us. Meeting the user's 7770/7771 instead.
	if reservedPort(wantMixed) {
		wantMixed = 7770
	}
	if reservedPort(wantCtrl) || wantCtrl == wantMixed {
		wantCtrl = 7771
	}
	// Older builds saved whatever port they managed to grab, so a single busy
	// launch could pin the app to 7773/7774 for good. Anything inside our own
	// block that is not the default is drift: bring it back to 7770/7771.
	if wantMixed > 7771 && wantMixed <= 7789 {
		wantMixed = 7770
	}
	if wantCtrl > 7771 && wantCtrl <= 7789 {
		wantCtrl = 7771
	}
	// Clear a core left over from an earlier run before probing: that process
	// is the only thing that can hold 7770/7771, and probing first would send
	// us to 7773/7774 for no reason.
	// Reaping orphans runs tasklist/taskkill, which can take seconds on this
	// machine. Skip it when the expected ports are already free.
	if checkPort(7770) != nil || checkPort(7771) != nil {
		a.Core.ReapOrphans()
	}
	// A previous app run may have left tun.parent pointing at a dead PID. Its
	// elevated helper would kill this fresh core seconds after it starts.
	a.Core.ClearStaleTunState()
	// Reserve the controller first so the proxy port can never steal it.
	s.ControllerPort = pickPort(wantCtrl, wantMixed)
	s.MixedPort = pickPort(wantMixed, s.ControllerPort)
	body, err := os.ReadFile(p.Path)
	if err != nil {
		return "", fmt.Errorf("读取配置：%w", err)
	}
	if !profile.HasNodes(body) && p.Kind == "remote" && p.URL != "" {
		// The periodic refresh may not have run yet. A cached profile with an
		// empty proxies block kills the core before it can answer the API, so
		// fetch the node list now instead of starting a doomed kernel.
		a.updateMu.Lock()
		updated, uerr := a.Store.Update(p.ID)
		a.updateMu.Unlock()
		if uerr != nil {
			return "", fmt.Errorf("订阅没有节点且刷新失败：%w", uerr)
		}
		body, err = os.ReadFile(updated.Path)
		if err != nil {
			return "", err
		}
		a.post(func() { a.reloadProfiles() })
	}
	if !profile.HasNodes(body) {
		return "", fmt.Errorf("订阅 %s 没有可用节点", p.Name)
	}
	opts := core.ConfigOptions{
		MixedPort:      s.MixedPort,
		ControllerAddr: fmt.Sprintf("127.0.0.1:%d", s.ControllerPort),
		Secret:         s.Secret,
		Mode:           s.Mode,
		LogLevel:       s.LogLevel,
		AllowLAN:       s.AllowLAN,
		IPv6:           s.IPv6,
		Tun:            s.Tun,
		DNS:            a.dnsPatch(),
	}
	patched, err := core.PatchConfig(body, opts)
	if err != nil {
		return "", err
	}
	runtimePath := filepath.Join(a.Store.Dir(), "runtime.yaml")
	if err := os.WriteFile(runtimePath, patched, 0o600); err != nil {
		return "", err
	}
	a.clearTunOwnership(s)
	var startErr error
	if s.Tun && !sysproxy.IsElevated() {
		// The first TUN start registers a hidden high-token task; later
		// starts reuse it and need no UAC prompt.
		taskCtx, taskCancel := context.WithTimeout(context.Background(), 2*time.Minute)
		startErr = a.Core.StartElevated(taskCtx, runtimePath)
		taskCancel()
	} else {
		startErr = a.Core.Start(context.Background(), runtimePath)
	}
	if startErr != nil {
		if s.Tun {
			return "", fmt.Errorf("VPN 启动失败（需要管理员授权）：%w", startErr)
		}
		return "", startErr
	}
	c := core.NewClient(fmt.Sprintf("127.0.0.1:%d", s.ControllerPort), s.Secret)
	// Publish the chosen ports as soon as the process is launched. TUN can
	// take minutes to come up; other tooling must not read stale 7773/7772
	// values while the controller is still initializing.
	a.setRuntimePorts(s.MixedPort, s.ControllerPort)
	a.writeRuntimePorts(s.MixedPort, s.ControllerPort)
	// A warm core answers in tens of milliseconds. TUN goes through the
	// elevated task and the first launch also copies/validates the engine, so
	// it can take minutes on machines where the antivirus scans every new
	// binary. Wait for the API instead of declaring failure after 25 s and
	// killing a core that is still starting.
	waitFor := 12 * time.Second
	if s.Tun {
		waitFor = 300 * time.Second
	}
	ctx, cancel := context.WithTimeout(context.Background(), waitFor)
	defer cancel()
	var version string
	started := time.Now()
	// Poll fast at first: a warm core answers in tens of milliseconds, and a
	// 250ms tick made every takeover feel like a second of nothing.
	wait := 30 * time.Millisecond
	for {
		v, err := c.Version(ctx)
		if err == nil {
			version = cleanVersion(v)
			break
		}
		if ctx.Err() != nil {
			// TUN startup can cross the deadline by a few seconds. One last
			// probe avoids killing a core that is actually answering.
			retryCtx, retryCancel := context.WithTimeout(context.Background(), 10*time.Second)
			v2, err2 := c.Version(retryCtx)
			retryCancel()
			if err2 == nil {
				version = cleanVersion(v2)
				break
			}
			_ = a.Core.Stop()
			if detail := firstLine(a.Core.LastError()); detail != "" {
				return "", fmt.Errorf("内核没有响应（%s）：%w", detail, err)
			}
			return "", fmt.Errorf("内核没有响应：%w", err)
		}
		// A normal core that already exited cannot answer later; surface the
		// real reason now instead of burning the whole timeout.
		if !s.Tun && time.Since(started) > 500*time.Millisecond && !a.Core.Running() {
			if le := firstLine(a.Core.LastError()); le != "" {
				return "", fmt.Errorf("内核启动失败：%s", le)
			}
			return "", fmt.Errorf("内核进程已退出")
		}
		time.Sleep(wait)
		if wait < 120*time.Millisecond {
			wait += 20 * time.Millisecond
		}
	}
	a.reportTunOwnership()
	a.setRuntimePorts(s.MixedPort, s.ControllerPort)
	a.writeRuntimePorts(s.MixedPort, s.ControllerPort)
	if s.MixedPort != wantMixed || s.ControllerPort != wantCtrl {
		// Tell the user once, but never persist the temporary ports: writing
		// them back would make one busy moment permanent, and the app would
		// keep drifting away from 7770/7771 forever.
		a.post(func() {
			a.Notify(fmt.Sprintf("端口被占用，本次改用 %d / %d", s.MixedPort, s.ControllerPort))
		})
	}
	return version, nil
}

// WarmCore starts the core without taking over traffic, so nodes, rules and
// logs are available right after launch. System proxy and TUN stay under the
// user's switches, exactly like Clash Verge's always-on core.
func (a *App) WarmCore() {
	if a.Running || a.Busy || a.Installing || a.ActiveID == "" {
		return
	}
	p, ok := a.activeProfile()
	if !ok || !a.Core.BinExists() {
		return
	}
	s := a.Settings
	s.SystemProxy = false
	s.Tun = false
	a.Busy = true
	a.CoreError = ""
	go func() {
		version, err := a.bootCore(s, p)
		a.post(func() {
			a.Busy = false
			if err != nil {
				// Stay quiet: a failed warm start must not nag on every launch.
				a.LastError = err.Error()
				return
			}
			a.Running = true
			a.coreRestarts = 0
			a.CoreVersion = version
			a.StartedAt = time.Now()
			a.resetLiveState(false)
			a.Rules, a.RulesLoaded = nil, false
			a.startPolling()
			a.autoPickNode()
		})
	}()
}

// onCoreExit runs on the UI thread when the core dies without being asked.
// One automatic restart keeps the "always on" promise; repeated failures stop
// the loop and surface the real reason instead of restarting forever.
func (a *App) onCoreExit(reason string) {
	a.stopPolling()
	a.Running = false
	a.resetLiveState(true)
	if a.closed {
		return
	}
	a.coreRestarts++
	if a.coreRestarts > 3 {
		a.CoreError = "内核反复退出：" + firstLine(reason)
		a.Notify("内核反复退出，已停止自动重启")
		return
	}
	a.CoreError = "内核已退出，正在自动重启"
	delay := time.Duration(a.coreRestarts) * 2 * time.Second
	time.AfterFunc(delay, func() {
		a.post(func() {
			a.CoreError = ""
			a.Start()
		})
	})
}

// dropConnections tells the running core to close every live TCP/UDP
// connection before the tunnel goes away, so stale sessions cannot linger and
// disturb other apps. Best effort: a stopped or unreachable core is ignored.
func (a *App) dropConnections() {
	if !a.Core.Running() {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
	defer cancel()
	_ = a.client().CloseAllConnections(ctx)
}

// Stop stops the core and turns off the system proxy.
func (a *App) Stop() {
	if !a.Running && !a.Busy {
		return
	}
	a.stopPolling()
	a.Busy = true
	go func() {
		a.dropConnections()
		_ = a.Core.Stop()
		a.mu.Lock()
		hadProxy := a.proxySet
		a.proxySet = false
		a.mu.Unlock()
		if hadProxy {
			_ = sysproxy.Disable()
		}
		a.post(func() {
			a.Busy = false
			a.Running = false
			a.resetLiveState(true)
		})
	}()
}

// Disconnect drops the system proxy and TUN but keeps the core running, so
// nodes, rules and logs stay readable (Clash Verge model).
func (a *App) Disconnect() {
	if !a.Running {
		return
	}
	tunWasOn := a.Settings.Tun
	a.Settings.Tun = false
	a.saveSettings()
	// Drop stale sessions off the UI thread; tunnel teardown happens in
	// applyTunLive's goroutine, and a proxy-only drop stays async too.
	go a.dropConnections()
	if a.Settings.SystemProxy {
		a.SetSystemProxy(false)
	}
	if tunWasOn {
		a.applyTunLive(false)
	}
}

// Repair is the one-click recovery path: stop whatever core is running,
// clear stale helper state, release the bundled vpn233-engine again, and start
// the active profile. It is safe to press when the UI says the core is dead.
func (a *App) Repair() {
	if a.Busy || a.Installing {
		return
	}
	if _, ok := a.activeProfile(); !ok {
		a.Notify("没有可用订阅，请先导入订阅")
		return
	}
	a.Busy = true
	a.CoreError = ""
	a.PollFailures = 0
	go func() {
		a.stopPolling()
		_ = a.Core.Stop()
		a.Core.ClearStaleTunState()
		if a.Core.ProtectedBin != "" {
			_ = a.Core.InstallBundled(a.Core.ProtectedBin)
		}
		a.post(func() {
			a.Running = false
			a.Busy = false
			a.resetLiveState(true)
			a.Notify("正在修复并启动 VPN233…")
			a.Start()
		})
	}()
}

// Restart restarts the core, e.g. after network settings changed.
func (a *App) Restart() {
	if a.Busy || a.Installing {
		return
	}
	a.stopPolling()
	a.Busy = true
	go func() {
		a.dropConnections()
		_ = a.Core.Stop()
		a.mu.Lock()
		proxySet := a.proxySet
		a.proxySet = false
		a.mu.Unlock()
		if proxySet {
			_ = sysproxy.Disable()
		}
		a.post(func() {
			a.resetLiveState(true)
			a.Running = false
		})
		p, ok := a.activeProfile()
		if !ok {
			a.post(func() { a.Busy = false; a.Running = false })
			return
		}
		s := a.Settings
		version, err := a.bootCore(s, p)
		if err != nil {
			a.enqueueLog("app", "内核重启失败，重试一次："+firstLine(err.Error()))
			time.Sleep(800 * time.Millisecond)
			version, err = a.bootCore(s, p)
		}
		a.post(func() {
			a.Busy = false
			if err != nil {
				a.Running = false
				a.LastError = err.Error()
				a.Notify("重启失败：" + firstLine(err.Error()))
				a.enqueueLog("app", "内核重启失败："+firstLine(err.Error()))
				return
			}
			a.Running = true
			a.coreRestarts = 0
			a.CoreVersion = version
			a.resetLiveState(false)
			a.startPolling()
		})
	}()
}

// InstallCore releases the bundled vpn233-engine again.
func (a *App) InstallCore() {
	a.prepareCore()
}

func (a *App) installCoreLegacy() {
	if a.Installing {
		return
	}
	a.Installing = true
	a.InstallProgress = 0
	wasRunning := a.Running || a.Core.Running()
	go func() {
		if wasRunning {
			// Stop synchronously before touching the binary: the old core
			// holds the executable open on Windows.
			a.stopPolling()
			if err := a.Core.Stop(); err != nil {
				a.post(func() {
					a.Installing = false
					a.Notify("停止内核失败：" + firstLine(err.Error()))
				})
				return
			}
			a.mu.Lock()
			proxySet := a.proxySet
			a.proxySet = false
			a.mu.Unlock()
			if proxySet {
				_ = sysproxy.Disable()
			}
			a.post(func() {
				a.Running = false
				a.resetLiveState(true)
			})
		}
		ctx, cancel := context.WithTimeout(context.Background(), 20*time.Minute)
		defer cancel()
		err := a.Core.Install(ctx, func(f float64) {
			a.post(func() { a.InstallProgress = f })
		})
		a.post(func() {
			a.Installing = false
			if err != nil {
				a.Notify("安装内核失败：" + firstLine(err.Error()))
				return
			}
			a.CoreInstalled = true
			a.Notify("内核已安装")
			if wasRunning {
				a.Start()
			}
		})
		if err == nil {
			if v, verr := a.Core.Version(); verr == nil {
				a.post(func() { a.CoreVersion = cleanVersion(v) })
			}
		}
	}()
}

// ConfigureProfile persists a subscription's auto-update policy.
func (a *App) ConfigureProfile(id string, auto bool, intervalHours int) {
	if err := a.Store.Configure(id, auto, intervalHours); err != nil {
		a.Notify("保存订阅设置失败：" + firstLine(err.Error()))
		return
	}
	a.Profiles = a.Store.List()
}

// SetStartup writes or removes the per-user login item, then persists the
// choice only when the OS accepted it.
func (a *App) SetStartup(on bool) {
	if err := startup.Set(on); err != nil {
		a.Notify("开机启动设置失败：" + firstLine(err.Error()))
		return
	}
	a.Settings.LaunchAtLogin = on
	a.saveSettings()
}

// Save writes the settings as they are.
func (a *App) Save() { a.saveSettings() }

// Takeover is the single user-visible switch: it starts the core when needed
// and points the system proxy at it. Calling it again hands the network back.
func (a *App) Takeover() {
	if a.Settings.Tun {
		a.Disconnect()
		return
	}
	a.SetTun(true)
}

// SetTun is the only takeover switch: TUN in the kernel, all TCP/UDP. The
// system proxy stays in the code as a fallback for machines where TUN cannot
// start, but it is never a user-facing choice.
func (a *App) SetTun(on bool) {
	if a.Settings.Tun == on {
		return
	}
	a.Settings.Tun = on
	if !on {
		a.Settings.SystemProxy = false
	}
	a.saveSettings()
	if !a.Running {
		// foreignTunAdapter can enumerate WMI/network adapters and take tens of
		// seconds on a busy machine. Never put that on the UI thread: start
		// the core immediately and report a conflict when the scan finishes.
		if on {
			go func() {
				if name, ok := foreignTunAdapter(); ok {
					a.post(func() { a.Notify("检测到其它 VPN 正在运行（" + name + "），两者只能开启一个") })
				}
			}()
		}
		a.Start()
		return
	}
	a.applyTunLive(on)
}

// applyTunLive toggles the virtual NIC without killing the core when the
// running kernel already holds the needed token. Reload keeps the process,
// controller and proxy port up, so another app's existing session is not
// cut by a restart. A non-elevated warm core cannot gain the token through
// reload, and any rejected change falls back to a full restart.
func (a *App) applyTunLive(on bool) {
	if !a.Running || a.Busy || a.Installing {
		return
	}
	if on && !a.Core.ElevatedTun() {
		a.Restart()
		return
	}
	a.Busy = true
	go func() {
		a.dropConnections()
		if a.reloadCore() {
			a.post(func() { a.Busy = false })
			return
		}
		a.post(func() {
			a.Busy = false
			a.Notify("热更新失败，正在重启内核")
			a.Restart()
		})
	}()
}

// SetSystemProxy turns the system proxy on or off now.
func (a *App) SetSystemProxy(on bool) {
	a.Settings.SystemProxy = on
	if on {
		// Only one takeover mode at a time.
		a.Settings.Tun = false
	}
	a.saveSettings()
	go func() {
		var err error
		if on {
			if !a.Running {
				a.post(func() { a.Notify("内核正在启动，VPN 稍后自动生效") })
				return
			}
			err = sysproxy.Enable(a.MixedPort())
			a.mu.Lock()
			a.proxySet = err == nil
			a.mu.Unlock()
		} else {
			err = sysproxy.Disable()
			a.mu.Lock()
			a.proxySet = false
			a.mu.Unlock()
		}
		a.post(func() {
			if err != nil {
				a.Notify("系统代理设置失败：" + firstLine(err.Error()))
			}
		})
	}()
}

// SetMode switches the routing mode and keeps it for next launch.
func (a *App) SetMode(mode string) {
	if a.Settings.Mode == mode {
		return
	}
	a.Settings.Mode = mode
	a.saveSettings()
	if !a.Running {
		return
	}
	c := a.client()
	go func() {
		err := c.SetMode(context.Background(), mode)
		a.post(func() {
			if err != nil {
				a.Notify("切换模式失败：" + firstLine(err.Error()))
			}
		})
	}()
}

// SetNetwork applies port, LAN, IPv6 and TUN changes, restarting the core
// when it runs.
func (a *App) SetNetwork() {
	a.saveSettings()
	if a.Running {
		a.Notify("网络设置已保存，正在重启内核")
		a.Restart()
	}
}

// SetLogLevel changes the core log level; the API applies it live.
func (a *App) SetLogLevel(level string) {
	a.Settings.LogLevel = level
	a.saveSettings()
	if a.Running {
		a.restartLogs()
	}
}

// SelectNode picks a node in a group.
func (a *App) SelectNode(group, node string) {
	c := a.client()
	go func() {
		err := c.Select(context.Background(), group, node)
		a.post(func() {
			if err != nil {
				a.Notify("切换节点失败：" + firstLine(err.Error()))
				return
			}
			for i := range a.Groups {
				if a.Groups[i].Name == group {
					a.Groups[i].Now = node
				}
			}
			if group == "GLOBAL" || a.Node == "" {
				a.Node = node
			}
			a.NodeDelay = a.Delays[node]
		})
	}()
}

// autoPickNode keeps a healthy node selected after the core comes up. A
// subscription often lists a retired node first, and a selector would happily
// send every request to it: the engine is up, the controller answers, but the
// browser only sees timeouts. When the current node fails a delay test the
// fastest reachable sibling is selected instead.
func (a *App) autoPickNode() {
	if !a.Running {
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 75*time.Second)
		defer cancel()
		c := a.client()
		all, err := c.Proxies(ctx)
		if err != nil {
			return
		}
		for name, g := range all {
			if g.Type != "Selector" || g.Now == "" || len(g.All) < 2 {
				continue
			}
			var nodes []string
			for _, n := range g.All {
				if p, ok := all[n]; ok && !p.IsGroup() && isNodeTarget(n) {
					nodes = append(nodes, n)
				}
			}
			if len(nodes) < 2 {
				continue
			}
			alive, _ := testNodeDelays(ctx, c, []string{g.Now}, 4*time.Second, 1)
			if len(alive) == 0 {
				alive, _ = testNodeDelaysURL(ctx, c, []string{g.Now}, 4*time.Second, 1, core.DelayFallbackURL)
			}
			current := 0
			for _, d := range alive {
				current = d
			}
			// Always compare with the fastest sibling: a node can answer a
			// health check in 300 ms yet drop 20% of real TLS handshakes.
			// The switch below only fires when the winner is clearly faster.
			delays, _ := testNodeDelays(ctx, c, nodes, delayTestTimeout, delayTestWorkers)
			if len(delays) == 0 {
				delays, _ = testNodeDelaysURL(ctx, c, nodes, delayTestTimeout, delayTestWorkers, core.DelayFallbackURL)
			}
			best, bestDelay := "", 0
			for n, d := range delays {
				if best == "" || d < bestDelay {
					best, bestDelay = n, d
				}
			}
			if best == "" || best == g.Now {
				continue
			}
			if current > 0 && float64(bestDelay)*1.3 >= float64(current) {
				continue
			}
			if err := c.Select(ctx, name, best); err != nil {
				continue
			}
			dead, group := g.Now, name
			chosen, chosenDelay := best, bestDelay
			a.post(func() {
				for i := range a.Groups {
					if a.Groups[i].Name == group {
						a.Groups[i].Now = chosen
					}
				}
				a.Node = chosen
				a.NodeDelay = chosenDelay
				a.Notify(fmt.Sprintf("%s 无响应，已自动切换到 %s（%dms）", dead, chosen, chosenDelay))
			})
		}
	}()
}

// delayTestWorkers bounds how many nodes are probed at once. mihomo's group
// endpoint fires every node in parallel; on a 44-node group that saturates the
// uplink and every handshake times out together.
const delayTestWorkers = 8

// delayTestTimeout is one node's budget. AnyTLS and Hysteria2 need a TCP or
// QUIC handshake plus TLS before the first HTTP byte, so 4s was too tight.
const delayTestTimeout = 6 * time.Second

// isNodeTarget filters the built-in outbound names out of a test run: their
// delay says nothing about line quality.
func isNodeTarget(name string) bool {
	switch strings.ToUpper(name) {
	case "DIRECT", "REJECT", "REJECT-DROP", "PASS", "COMPATIBLE":
		return false
	}
	return true
}

// uniqueNodeNames collects real node names from groups, keeping order.
func uniqueNodeNames(groups []core.Proxy) []string {
	seen := make(map[string]bool)
	names := make([]string, 0, 64)
	for _, g := range groups {
		for _, n := range g.All {
			if seen[n] || !isNodeTarget(n) {
				continue
			}
			seen[n] = true
			names = append(names, n)
		}
	}
	return names
}

// testNodeDelays probes names with bounded concurrency and returns the
// successful delays plus how many nodes failed. A dead node only costs its
// own timeout, and results already collected survive the run.
func testNodeDelays(ctx context.Context, c *core.Client, names []string, timeout time.Duration, workers int) (map[string]int, int) {
	if workers < 1 {
		workers = 1
	}
	delays := make(map[string]int, len(names))
	var mu sync.Mutex
	failed := 0
	sem := make(chan struct{}, workers)
	var wg sync.WaitGroup
	for _, name := range names {
		select {
		case <-ctx.Done():
			wg.Wait()
			return delays, failed
		case sem <- struct{}{}:
		}
		wg.Add(1)
		go func(name string) {
			defer wg.Done()
			defer func() { <-sem }()
			ms, err := c.Delay(ctx, name, timeout)
			mu.Lock()
			defer mu.Unlock()
			if err != nil || ms <= 0 {
				failed++
				return
			}
			delays[name] = ms
		}(name)
	}
	wg.Wait()
	return delays, failed
}

// testDelays runs one test batch: first URL, and if nothing answered, the
// fallback URL once. Successes merge into a.Delays on the main thread.
func (a *App) testDelays(title string, names []string) {
	if len(names) == 0 {
		a.Notify("没有可测速的节点")
		return
	}
	a.Notify(fmt.Sprintf("%s · %d 个节点…", title, len(names)))
	c := a.client()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 150*time.Second)
		defer cancel()
		delays, failed := testNodeDelays(ctx, c, names, delayTestTimeout, delayTestWorkers)
		if len(delays) == 0 && failed > 0 && ctx.Err() == nil {
			// Nothing answered on the first endpoint: retry once on the
			// fallback before reporting every node as timed out.
			delays, failed = testNodeDelaysURL(ctx, c, names, delayTestTimeout, delayTestWorkers, core.DelayFallbackURL)
		}
		a.post(func() {
			for k, v := range delays {
				a.Delays[k] = v
			}
			a.refreshNodeDelay()
			if len(delays) == 0 {
				a.Notify(fmt.Sprintf("测速失败 · %d 个节点全部超时，请换节点或检查网络", failed))
				return
			}
			a.Notify(fmt.Sprintf("测速完成 · %d 成功 / %d 超时", len(delays), failed))
		})
	}()
}

// testNodeDelaysURL is testNodeDelays against an explicit health-check URL.
func testNodeDelaysURL(ctx context.Context, c *core.Client, names []string, timeout time.Duration, workers int, testURL string) (map[string]int, int) {
	delays := make(map[string]int, len(names))
	var mu sync.Mutex
	failed := 0
	sem := make(chan struct{}, workers)
	var wg sync.WaitGroup
	for _, name := range names {
		select {
		case <-ctx.Done():
			wg.Wait()
			return delays, failed
		case sem <- struct{}{}:
		}
		wg.Add(1)
		go func(name string) {
			defer wg.Done()
			defer func() { <-sem }()
			ms, err := c.DelayURL(ctx, name, timeout, testURL)
			mu.Lock()
			defer mu.Unlock()
			if err != nil || ms <= 0 {
				failed++
				return
			}
			delays[name] = ms
		}(name)
	}
	wg.Wait()
	return delays, failed
}

// TestGroup measures every node of a group.
func (a *App) TestGroup(group string) {
	var names []string
	for _, g := range a.Groups {
		if g.Name == group {
			names = uniqueNodeNames([]core.Proxy{g})
			break
		}
	}
	a.testDelays("测速 "+group, names)
}

// TestAll measures every node once across all groups.
func (a *App) TestAll() {
	a.testDelays("测速全部", uniqueNodeNames(a.Groups))
}

// AddProfile imports a subscription URL.
func (a *App) AddProfile(name, url string) {
	url = strings.TrimSpace(url)
	if url == "" {
		a.Notify("订阅地址不能为空")
		return
	}
	a.Notify("正在下载订阅…")
	go func() {
		p, err := a.Store.AddRemote(name, url)
		a.post(func() {
			if err != nil {
				a.Notify("导入失败：" + firstLine(err.Error()))
				return
			}
			a.reloadProfiles()
			if a.ActiveID == "" {
				a.useProfile(p.ID)
			}
			a.Notify("已导入 " + p.Name)
		})
	}()
}

// ImportFile copies a local YAML profile into the store.
func (a *App) ImportFile(path string) {
	go func() {
		p, err := a.Store.AddLocal("", path)
		a.post(func() {
			if err != nil {
				a.Notify("导入失败：" + firstLine(err.Error()))
				return
			}
			a.reloadProfiles()
			if a.ActiveID == "" {
				a.useProfile(p.ID)
			}
			a.Notify("已导入 " + p.Name)
		})
	}()
}

// ClashVergeConfig returns the merged config written by a locally installed
// Clash Verge, or "" when there is none. Importing it gives a machine that
// already runs Verge a working node list in one click.
func ClashVergeConfig() string {
	var bases []string
	if app := os.Getenv("APPDATA"); app != "" {
		bases = append(bases, app)
	}
	if home, err := os.UserHomeDir(); err == nil {
		bases = append(bases,
			filepath.Join(home, "Library", "Application Support"),
			filepath.Join(home, ".config"),
		)
	}
	dirs := []string{
		"io.github.clash-verge-rev.clash-verge-rev",
		"io.github.clash-verge-rev.clash-verge",
		"clash-verge",
	}
	for _, base := range bases {
		for _, d := range dirs {
			p := filepath.Join(base, d, "clash-verge.yaml")
			if st, err := os.Stat(p); err == nil && !st.IsDir() && st.Size() > 0 {
				return p
			}
		}
	}
	return ""
}

// ImportFromClashVerge copies the Verge merged config into the store and
// makes it active, so the app is usable right after install on a Verge box.
func (a *App) ImportFromClashVerge() {
	go func() {
		// Prefer the live remote subscription over the merged YAML: the
		// merged file freezes one node list, while the URL keeps updating.
		if p, err := a.importVergeRemote(); err == nil {
			a.post(func() {
				a.reloadProfiles()
				a.useProfile(p.ID)
				if !a.Running && !a.Busy {
					a.Start()
				}
				a.Notify("已导入 Clash Verge 订阅")
			})
			return
		}
		src := ClashVergeConfig()
		if src == "" {
			a.post(func() { a.Notify("没有找到 Clash Verge 配置") })
			return
		}
		p, err := a.Store.AddLocal("Clash Verge", src)
		a.post(func() {
			if err != nil {
				a.Notify("导入失败：" + firstLine(err.Error()))
				return
			}
			a.reloadProfiles()
			a.useProfile(p.ID)
			if !a.Running && !a.Busy {
				a.Start()
			}
			a.Notify("已导入 Clash Verge 配置")
		})
	}()
}

// UpdateProfile re-downloads one remote profile.
func (a *App) UpdateProfile(id string) {
	a.updateMany([]string{id})
}

// UpdateAll updates every remote profile, regardless of its auto-update flag.
func (a *App) UpdateAll() {
	ids := make([]string, 0, len(a.Profiles))
	for _, p := range a.Profiles {
		if p.Kind == "remote" {
			ids = append(ids, p.ID)
		}
	}
	a.updateMany(ids)
}

// updateMany serializes downloads so two writers never target the same YAML.
func (a *App) updateMany(ids []string) {
	if len(ids) == 0 {
		return
	}
	if len(ids) == 1 {
		a.Notify("正在更新订阅…")
	} else {
		a.Notify(fmt.Sprintf("正在更新 %d 个订阅…", len(ids)))
	}
	go func() {
		a.updateMu.Lock()
		defer a.updateMu.Unlock()
		var failed int
		for _, id := range ids {
			if _, err := a.Store.Update(id); err != nil {
				failed++
			}
		}
		a.post(func() {
			a.reloadProfiles()
			activeUpdated := false
			for _, id := range ids {
				if id == a.ActiveID {
					activeUpdated = true
					break
				}
			}
			if activeUpdated {
				if a.Running {
					a.reloadActive()
				} else if a.Settings.CoreAutostart {
					// A start that failed on a stale, empty profile recovers as
					// soon as the fresh subscription lands; no app restart needed.
					a.Start()
				}
			}
			if failed > 0 {
				a.Notify(fmt.Sprintf("更新完成，%d 个失败", failed))
				return
			}
			if len(ids) == 1 {
				a.Notify("订阅已更新")
				return
			}
			a.Notify(fmt.Sprintf("%d 个订阅已更新", len(ids)))
		})
	}()
}

// DeleteProfile removes a profile.
func (a *App) DeleteProfile(id string) {
	go func() {
		err := a.Store.Remove(id)
		a.post(func() {
			if err != nil {
				a.Notify("删除失败：" + firstLine(err.Error()))
				return
			}
			if a.ActiveID == id {
				a.ActiveID = ""
				a.saveSettings()
				if a.Running {
					a.Stop()
				}
			}
			a.reloadProfiles()
		})
	}()
}

// UseProfile makes a profile active, restarting the core if needed.
func (a *App) UseProfile(id string) {
	if a.ActiveID == id {
		return
	}
	a.ActiveID = id
	a.ActiveName = a.activeName()
	a.saveSettings()
	if a.Running || a.Busy {
		a.Restart()
		return
	}
	// Picking a profile is the only step: the core follows on its own.
	if a.Settings.CoreAutostart {
		a.WarmCore()
	}
}

func (a *App) useProfile(id string) {
	a.ActiveID = id
	a.ActiveName = a.activeName()
	a.saveSettings()
	if a.Running {
		a.Restart()
		return
	}
	if a.Settings.CoreAutostart {
		a.WarmCore()
	}
}

func (a *App) reloadProfiles() {
	a.Profiles = a.Store.List()
	a.ActiveName = a.activeName()
}

// writeRuntimeConfig re-patches the active profile with the current settings
// and writes runtime.yaml, returning its path.
func (a *App) writeRuntimeConfig() (string, error) {
	p, ok := a.activeProfile()
	if !ok {
		return "", fmt.Errorf("没有可用配置")
	}
	body, err := os.ReadFile(p.Path)
	if err != nil {
		return "", err
	}
	patched, err := core.PatchConfig(body, a.configOptions())
	if err != nil {
		return "", err
	}
	runtimePath := filepath.Join(a.Store.Dir(), "runtime.yaml")
	if err := os.WriteFile(runtimePath, patched, 0o600); err != nil {
		return "", err
	}
	return runtimePath, nil
}

// reloadCore asks the running core to re-read the runtime config in place.
// It keeps the core process, controller and local proxy port up, so other
// apps' sessions are not cut by a process restart. Returns false when the
// reload could not be applied and a restart is the safe fallback.
func (a *App) reloadCore() bool {
	path, err := a.writeRuntimeConfig()
	if err != nil {
		return false
	}
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	return a.client().Reload(ctx, path) == nil
}

// ApplyDNS hot-reloads the runtime config after the DNS page changes
// resolvers. A stopped core picks the settings up on its next start.
func (a *App) ApplyDNS() {
	if a.Running {
		a.reloadActive()
	}
}

// reloadActive swaps the running config for the updated active profile.
func (a *App) reloadActive() {
	if _, ok := a.activeProfile(); !ok {
		return
	}
	// clash-rs closes the TUN netstack on PUT /configs and never rebuilds
	// it, leaving the adapter up but every connection dead. With TUN on, a
	// full restart is the only safe way to apply a new config.
	if a.Settings.Tun {
		a.Restart()
		return
	}
	go func() {
		if !a.reloadCore() {
			a.post(func() {
				a.Notify("热重载失败，正在重启内核")
				a.Restart()
			})
		}
	}()
}

// RefreshRules loads the rule list.
func (a *App) RefreshRules() {
	c := a.client()
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		rules, err := c.Rules(ctx)
		a.post(func() {
			if err != nil {
				a.Notify("读取规则失败：" + firstLine(err.Error()))
				return
			}
			a.Rules = rules
			a.RulesLoaded = true
		})
	}()
}

// ScheduleUpdates checks subscriptions every twenty minutes on the main
// thread, so it reads settings without a lock.
func (a *App) ScheduleUpdates() {
	time.AfterFunc(20*time.Minute, func() {
		a.post(func() {
			a.checkUpdates()
			a.ScheduleUpdates()
		})
	})
}

func (a *App) checkUpdates() {
	if !a.Settings.AutoUpdate || len(a.Profiles) == 0 {
		return
	}
	now := time.Now()
	due := make([]string, 0, len(a.Profiles))
	for _, p := range a.Profiles {
		if p.Kind != "remote" || !p.AutoUpdate {
			continue
		}
		hours := p.IntervalHours
		if hours < 1 {
			hours = a.Settings.UpdateHours
		}
		if hours < 1 {
			hours = 12
		}
		if p.Updated.IsZero() || now.Sub(p.Updated) >= time.Duration(hours)*time.Hour {
			due = append(due, p.ID)
		}
	}
	a.updateMany(due)
}

// ClearLogs empties the log view.
func (a *App) refreshNodeDelay() {
	if a.Node == "" {
		return
	}
	if d, ok := a.Delays[a.Node]; ok {
		a.NodeDelay = d
	}
}

// SetBackground records whether the window is visible. Hidden windows poll
// slower: the proxy keeps running, the interface just stops costing CPU.
func (a *App) SetBackground(on bool) { a.background.Store(on) }

// pollInterval picks the loop period for the current visibility.
func (a *App) pollInterval(active, idle time.Duration) time.Duration {
	if a.background.Load() {
		return idle
	}
	return active
}

// startPolling starts the traffic, proxy and log loops. Call on the main
// thread.
func (a *App) startPolling() {
	a.stopPolling()
	ctx, cancel := context.WithCancel(context.Background())
	a.mu.Lock()
	a.pollStop = cancel
	a.mu.Unlock()

	c := a.client()
	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-time.After(a.pollInterval(time.Second, 5*time.Second)):
			}
			cctx, ccancel := context.WithTimeout(ctx, 3*time.Second)
			conn, err := c.Connections(cctx)
			ccancel()
			if err != nil {
				alive := a.Core.Running()
				a.post(func() { a.notePollFailure(alive) })
				continue
			}
			now := time.Now()
			a.post(func() {
				if !a.Running {
					return
				}
				a.notePollSuccess()
				closed := mergeClosed(a.connPrev, conn.Connections, now)
				if len(closed) > 0 {
					a.ClosedConnections = prependClosed(a.ClosedConnections, closed)
				}
				a.UpTotal = conn.UploadTotal
				a.DownTotal = conn.DownloadTotal
				a.Connections = len(conn.Connections)
				a.accumulateTraffic(conn.Connections, a.connPrev)
				rates := make(map[string]ConnRate, len(conn.Connections))
				if !a.connPrevAt.IsZero() {
					dt := now.Sub(a.connPrevAt).Seconds()
					if dt > 0.2 {
						for _, c := range conn.Connections {
							prev, ok := a.connPrev[c.ID]
							if !ok {
								continue
							}
							up := int64(float64(c.Upload-prev.Upload) / dt)
							down := int64(float64(c.Download-prev.Download) / dt)
							if up < 0 {
								up = 0
							}
							if down < 0 {
								down = 0
							}
							rates[c.ID] = ConnRate{Up: up, Down: down}
						}
					}
				}
				a.ConnRates = rates
				a.ActiveConnections = conn.Connections
				a.connPrev = make(map[string]core.Connection, len(conn.Connections))
				for _, c := range conn.Connections {
					a.connPrev[c.ID] = c
				}
				a.connPrevAt = now
				if !a.lastAt.IsZero() {
					dt := now.Sub(a.lastAt).Seconds()
					if dt > 0.2 {
						a.UpSpeed = int64(float64(conn.UploadTotal-a.lastUp) / dt)
						a.DownSpeed = int64(float64(conn.DownloadTotal-a.lastDown) / dt)
						if a.UpSpeed < 0 {
							a.UpSpeed = 0
						}
						if a.DownSpeed < 0 {
							a.DownSpeed = 0
						}
						if du := conn.DownloadTotal - a.lastDown; du > 0 {
							a.SessionDown += du
						}
						if du := conn.UploadTotal - a.lastUp; du > 0 {
							a.SessionUp += du
						}
					}
				}
				a.History = append(a.History, TrafficPoint{Up: a.UpSpeed, Down: a.DownSpeed})
				if len(a.History) > 120 {
					a.History = a.History[len(a.History)-120:]
				}
				a.lastUp, a.lastDown, a.lastAt = conn.UploadTotal, conn.DownloadTotal, now
			})
		}
	}()

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case <-time.After(a.pollInterval(2*time.Second, 10*time.Second)):
			}
			gctx, gcancel := context.WithTimeout(ctx, 4*time.Second)
			all, err := c.Proxies(gctx)
			gcancel()
			if err != nil {
				continue
			}
			groups := core.GroupsFrom(all)
			a.post(func() {
				if !a.Running {
					return
				}
				a.Proxies = all
				a.Groups = groups
				if g, ok := primaryGroup(groups); ok {
					a.PrimaryGroup = g.Name
					if g.Now != "" {
						a.Node = g.Now
					} else if g.Type == "Selector" && !a.autoPicked[g.Name] {
						// Clash Verge semantics: a selector always exports
						// something. Apply the first real node once instead of
						// leaving the UI on "未选择" until the user clicks.
						if n := firstRealNode(g.All); n != "" {
							a.autoPicked[g.Name] = true
							a.SelectNode(g.Name, n)
						}
					}
				}
				a.refreshNodeDelay()
			})
		}
	}()

	a.restartLogs()
}

func (a *App) restartLogs() {
	a.mu.Lock()
	if a.logStop != nil {
		a.logStop()
	}
	ctx, cancel := context.WithCancel(context.Background())
	a.logStop = cancel
	a.mu.Unlock()

	c := a.client()
	level := a.Settings.LogLevel
	go func() {
		for {
			if ctx.Err() != nil {
				return
			}
			err := c.Logs(ctx, level, func(l core.Log) {
				a.enqueueLog(l.Type, l.Payload)
			})
			if ctx.Err() != nil {
				return
			}
			if err != nil {
				select {
				case <-ctx.Done():
					return
				case <-time.After(2 * time.Second):
				}
			}
		}
	}()
}

func (a *App) stopPolling() {
	a.mu.Lock()
	if a.pollStop != nil {
		a.pollStop()
		a.pollStop = nil
	}
	if a.logStop != nil {
		a.logStop()
		a.logStop = nil
	}
	a.mu.Unlock()
}

// Shutdown stops everything before the app quits.
func (a *App) Shutdown() {
	a.stopPolling()
	if a.logQueue != nil {
		a.logQueue.shutdown()
	}
	a.mu.Lock()
	a.closed = true
	proxySet := a.proxySet
	a.proxySet = false
	a.mu.Unlock()
	a.dropConnections()
	_ = a.Core.Stop()
	if proxySet {
		_ = sysproxy.Disable()
	}
	if a.Settings.SystemProxy && sysproxy.Enabled() {
		_ = sysproxy.Disable()
	}
}

// SortedNodes returns a group's nodes with measured delays, keeping the
// group's order.
func (a *App) SortedNodes(group string) []string {
	for _, g := range a.Groups {
		if g.Name == group {
			return g.All
		}
	}
	return nil
}

// NodesByDelay sorts names by delay for the node list.
func NodesByDelay(names []string, delays map[string]int) []string {
	type item struct {
		name  string
		delay int
	}
	items := make([]item, 0, len(names))
	for _, n := range names {
		items = append(items, item{n, delays[n]})
	}
	sort.SliceStable(items, func(i, j int) bool {
		di, dj := items[i].delay, items[j].delay
		if di == 0 {
			di = 1 << 30
		}
		if dj == 0 {
			dj = 1 << 30
		}
		return di < dj
	})
	out := make([]string, len(items))
	for i, it := range items {
		out[i] = it.name
	}
	return out
}

// SelectNextNode cycles the current node in the primary selector group.
func (a *App) SelectNextNode() {
	for _, g := range a.Groups {
		if g.Name != a.PrimaryGroup || g.Type != "Selector" || len(g.All) == 0 {
			continue
		}
		next := g.All[0]
		for i, n := range g.All {
			if n == g.Now {
				next = g.All[(i+1)%len(g.All)]
				break
			}
		}
		a.SelectNode(g.Name, next)
		return
	}
	a.Notify("当前策略组不支持手动切换")
}

// SelectNodeAnywhere chooses node in the best selector that contains it.
func (a *App) SelectNodeAnywhere(node string) {
	has := func(g core.Proxy) bool {
		for _, n := range g.All {
			if n == node {
				return true
			}
		}
		return false
	}
	for _, g := range a.Groups {
		if g.Name == a.PrimaryGroup && g.Type == "Selector" && has(g) {
			a.SelectNode(g.Name, node)
			return
		}
	}
	for _, g := range a.Groups {
		if g.Type == "Selector" && g.Name != "GLOBAL" && has(g) {
			a.SelectNode(g.Name, node)
			return
		}
	}
	a.Notify("这个节点不在可手动切换的策略组里")
}

// Nodes returns every real node once, with its protocol and current state.
func (a *App) Nodes() []NodeInfo {
	groups := make(map[string]bool, len(a.Groups))
	for _, g := range a.Groups {
		groups[g.Name] = true
	}
	seen := map[string]bool{}
	var out []NodeInfo
	for _, g := range a.Groups {
		for _, name := range g.All {
			if seen[name] || groups[name] {
				continue
			}
			seen[name] = true
			p := a.Proxies[name]
			if p.IsGroup() {
				continue
			}
			typ := p.Type
			if typ == "" {
				typ = "Proxy"
			}
			out = append(out, NodeInfo{
				Name:    name,
				Type:    typ,
				UDP:     p.UDP,
				Delay:   a.Delays[name],
				Current: name == a.Node,
			})
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// CloseConnection closes one live connection in the core.
func (a *App) CloseConnection(id string) {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		err := a.client().CloseConnection(ctx, id)
		a.post(func() {
			if err != nil {
				a.Notify("关闭连接失败：" + firstLine(err.Error()))
			}
		})
	}()
}

// CloseAllConnections closes every live connection in the core.
func (a *App) CloseAllConnections() {
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		err := a.client().CloseAllConnections(ctx)
		a.post(func() {
			if err != nil {
				a.Notify("关闭连接失败：" + firstLine(err.Error()))
				return
			}
			a.archiveActive(time.Now())
			a.ActiveConnections = nil
			a.ConnRates = map[string]ConnRate{}
			a.connPrev = nil
			a.connPrevAt = time.Time{}
		})
	}()
}

// primaryGroup picks the group the dashboard shows: the usual proxy group
// first, then any selector but GLOBAL, then whatever the core lists first.
// firstRealNode returns the first node that actually proxies, skipping the
// built-in DIRECT/REJECT targets so a selector never defaults to "no proxy".
func firstRealNode(all []string) string {
	for _, n := range all {
		switch strings.ToUpper(n) {
		case "DIRECT", "REJECT", "REJECT-DROP", "PASS", "COMPATIBLE":
			continue
		}
		return n
	}
	return ""
}

func primaryGroup(groups []core.Proxy) (core.Proxy, bool) {
	for _, name := range []string{"Proxy", "PROXY", "节点选择", "手动切换", "默认"} {
		for _, g := range groups {
			if g.Name == name {
				return g, true
			}
		}
	}
	for _, g := range groups {
		if g.Type == "Selector" && g.Name != "GLOBAL" {
			return g, true
		}
	}
	if len(groups) > 0 {
		return groups[0], true
	}
	return core.Proxy{}, false
}

func firstLine(s string) string {
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		return s[:i]
	}
	if len(s) > 240 {
		return s[:240]
	}
	return s
}
