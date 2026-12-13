// Package core runs the mihomo proxy core and talks to its local API.
package core

import (
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

// PinnedCoreVersion is the mihomo release the app installs. A pinned
// version keeps the download URL stable without calling the GitHub API,
// which rate limits unauthenticated clients.
const PinnedCoreVersion = "v1.19.34"

// Manager owns the core binary, its home directory and the process.
type Manager struct {
	Dir          string // core home: cache, geo files, providers
	BinPath      string // executable used by the normal, non-TUN runner
	ProtectedBin string // bundled executable next to the app, used by the elevated TUN helper
	DataDir      string // app data directory, used by the elevated TUN helper
	LogDir       string
	mu           sync.Mutex
	cmd          *exec.Cmd
	running      bool
	startedAt    time.Time
	lastErr      string
	onLine       func(string)
	onExit       func(string)
	logFile      *os.File
	stopping     bool
	tunTask      bool
	// tunTaskReady caches a successful task registration for this process:
	// one schtasks query per launch instead of one per takeover.
	tunTaskReady atomic.Bool
	// lastReap throttles the orphan sweep: bootCore, Start and StartElevated
	// all call it, but tasklist is only worth running once per launch burst.
	lastReap atomic.Int64
	pid      int
}

// New creates a manager rooted at dir.
func New(dir, logDir, binPath string) *Manager {
	if binPath == "" {
		binPath = filepath.Join(dir, exeName())
	}
	return &Manager{Dir: dir, BinPath: binPath, LogDir: logDir}
}

func exeName() string {
	if runtime.GOOS == "windows" {
		return "vpn233-engine.exe"
	}
	return "vpn233-engine"
}

// OnLine receives each line the core writes.
func (m *Manager) OnLine(fn func(string)) {
	m.mu.Lock()
	m.onLine = fn
	m.mu.Unlock()
}

// OnExit is called when the core dies on its own (crash, kill, bad config).
// A deliberate Stop never fires it, so the app can restart on crashes only.
func (m *Manager) OnExit(fn func(string)) {
	m.mu.Lock()
	m.onExit = fn
	m.mu.Unlock()
}

// Running reports whether the process is alive.
func (m *Manager) Running() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.running
}

// ElevatedTun reports whether the live core was launched through the
// elevated helper, so it already holds the token needed to own a virtual
// NIC. A normal warm core does not: enabling the NIC from it needs a
// restart through the helper, a reload cannot raise that privilege.
func (m *Manager) ElevatedTun() bool {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.running && m.tunTask
}

// PID is the live core process id, or 0 when it is not running.
func (m *Manager) PID() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.running {
		return 0
	}
	if m.tunTask {
		return m.pid
	}
	if m.cmd == nil || m.cmd.Process == nil {
		return 0
	}
	return m.cmd.Process.Pid
}

// StartedAt is when the current core process started, or the zero time.
func (m *Manager) StartedAt() time.Time {
	m.mu.Lock()
	defer m.mu.Unlock()
	if !m.running {
		return time.Time{}
	}
	return m.startedAt
}

// BinExists reports whether a core executable is present.
func (m *Manager) BinExists() bool {
	st, err := os.Stat(m.BinPath)
	return err == nil && !st.IsDir()
}

// ReapOrphans kills core processes left behind by an earlier run. Force
// quitting the window leaves the elevated core alive; the next launch then
// finds its own default ports taken and quietly drifts to 7773/7774, which
// looks like a port bug to the user. A stale core is the only thing that can
// hold those ports, so clear it before starting a fresh one.
func (m *Manager) ReapOrphans() int {
	now := time.Now().UnixNano()
	for {
		prev := m.lastReap.Load()
		if prev != 0 && now-prev < int64(3*time.Second) {
			return 0
		}
		if m.lastReap.CompareAndSwap(prev, now) {
			break
		}
	}
	m.mu.Lock()
	keep := 0
	if m.cmd != nil && m.cmd.Process != nil {
		keep = m.cmd.Process.Pid
	}
	m.mu.Unlock()
	tctx, tcancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer tcancel()
	tasklist := exec.CommandContext(tctx, "tasklist", "/NH", "/FO", "CSV", "/FI", "IMAGENAME eq "+exeName())
	hideWindow(tasklist)
	out, err := tasklist.Output()
	if err != nil {
		return 0
	}
	killed := 0
	for _, line := range strings.Split(string(out), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || !strings.HasPrefix(line, "\"") {
			continue
		}
		fields := strings.Split(line, ",")
		if len(fields) < 2 {
			continue
		}
		pid, err := strconv.Atoi(strings.Trim(fields[1], "\" "))
		if err != nil || pid <= 0 || pid == keep {
			continue
		}
		kctx, kcancel := context.WithTimeout(context.Background(), 3*time.Second)
		cmd := exec.CommandContext(kctx, "taskkill", "/F", "/PID", strconv.Itoa(pid))
		hideWindow(cmd)
		if cmd.Run() == nil {
			killed++
		}
		kcancel()
	}
	if killed > 0 {
		// Let the OS release the listening sockets.
		time.Sleep(350 * time.Millisecond)
	}
	return killed
}

// BundledCorePath returns the mihomo executable shipped in the app's
// resources, or "" when the build has none.
func BundledCorePath(resourceDir string) string {
	for _, p := range []string{
		filepath.Join(resourceDir, exeName()),
		filepath.Join(resourceDir, runtime.GOOS+"-"+runtime.GOARCH, exeName()),
		filepath.Join(resourceDir, runtime.GOOS, exeName()),
	} {
		if st, err := os.Stat(p); err == nil && !st.IsDir() {
			return p
		}
	}
	return ""
}

// InstallBundled copies the core shipped with the app to the writable data
// directory. It is a no-op when the same build is already there.
func (m *Manager) InstallBundled(src string) error {
	if src == "" {
		return errors.New("no bundled core")
	}
	st, err := os.Stat(src)
	if err != nil {
		return fmt.Errorf("bundled core: %w", err)
	}
	if dst, err := os.Stat(m.BinPath); err == nil && !dst.IsDir() && dst.Size() == st.Size() {
		return nil
	}
	if err := os.MkdirAll(m.Dir, 0o755); err != nil {
		return err
	}
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := m.BinPath + ".bundled"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o755)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	_ = os.Remove(m.BinPath)
	if err := os.Rename(tmp, m.BinPath); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	if runtime.GOOS != "windows" {
		_ = os.Chmod(m.BinPath, 0o755)
	}
	return nil
}

// Version runs `mihomo -v` and returns its version line.
func (m *Manager) Version() (string, error) {
	if !m.BinExists() {
		return "", errors.New("core is not installed")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, m.BinPath, "-v")
	hideWindow(cmd)
	out, err := cmd.CombinedOutput()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// Install downloads the pinned mihomo build for this platform, replacing
// any existing core. progress gets 0..1 as the download advances.
func (m *Manager) Install(ctx context.Context, progress func(float64)) error {
	asset, kind, err := assetName()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(m.Dir, 0o755); err != nil {
		return err
	}
	url := fmt.Sprintf("https://github.com/MetaCubeX/mihomo/releases/download/%s/%s", PinnedCoreVersion, asset)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "vpn233/0.1")
	client := &http.Client{Timeout: 15 * time.Minute}
	res, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("download core: %w", err)
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return fmt.Errorf("download core: %s", res.Status)
	}

	tmp := m.BinPath + ".download"
	if err := download(res.Body, res.ContentLength, tmp, kind, progress); err != nil {
		return err
	}
	_ = os.Remove(m.BinPath)
	if err := os.Rename(tmp, m.BinPath); err != nil {
		return err
	}
	if runtime.GOOS != "windows" {
		_ = os.Chmod(m.BinPath, 0o755)
	}
	return nil
}

func download(body io.Reader, total int64, dest, kind string, progress func(float64)) error {
	var src io.Reader = body
	if kind == "gz" {
		gz, err := gzip.NewReader(body)
		if err != nil {
			return err
		}
		defer gz.Close()
		src = gz
	} else {
		// The zip holds one executable; buffer it, since zip needs random
		// access anyway.
		data, err := io.ReadAll(io.LimitReader(body, 200<<20))
		if err != nil {
			return err
		}
		zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
		if err != nil {
			return err
		}
		var found *zip.File
		for _, f := range zr.File {
			if strings.HasSuffix(strings.ToLower(f.Name), ".exe") || strings.HasSuffix(strings.ToLower(f.Name), "/mihomo") {
				found = f
				break
			}
		}
		if found == nil && len(zr.File) > 0 {
			found = zr.File[0]
		}
		if found == nil {
			return errors.New("core archive is empty")
		}
		rc, err := found.Open()
		if err != nil {
			return err
		}
		defer rc.Close()
		src = rc
		if total <= 0 {
			total = int64(found.UncompressedSize64)
		}
	}

	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer out.Close()
	var done int64
	last := time.Now()
	buf := make([]byte, 64*1024)
	for {
		n, rerr := src.Read(buf)
		if n > 0 {
			if _, err := out.Write(buf[:n]); err != nil {
				return err
			}
			done += int64(n)
			if progress != nil && time.Since(last) > 120*time.Millisecond {
				last = time.Now()
				if total > 0 {
					progress(float64(done) / float64(total))
				}
			}
		}
		if rerr == io.EOF {
			break
		}
		if rerr != nil {
			return rerr
		}
	}
	if progress != nil {
		progress(1)
	}
	return nil
}

func assetName() (string, string, error) {
	v := PinnedCoreVersion
	switch runtime.GOOS {
	case "windows":
		switch runtime.GOARCH {
		case "amd64":
			return "mihomo-windows-amd64-compatible-" + v + ".zip", "zip", nil
		case "arm64":
			return "mihomo-windows-arm64-" + v + ".zip", "zip", nil
		}
	case "darwin":
		switch runtime.GOARCH {
		case "arm64":
			return "mihomo-darwin-arm64-" + v + ".gz", "gz", nil
		case "amd64":
			return "mihomo-darwin-amd64-compatible-" + v + ".gz", "gz", nil
		}
	case "linux":
		switch runtime.GOARCH {
		case "amd64":
			return "mihomo-linux-amd64-" + v + ".gz", "gz", nil
		case "arm64":
			return "mihomo-linux-arm64-" + v + ".gz", "gz", nil
		}
	}
	return "", "", fmt.Errorf("no mihomo build for %s/%s", runtime.GOOS, runtime.GOARCH)
}

// StartElevated launches the core through the Windows TUN helper, which runs
// with the highest token without restarting the UI elevated.
func (m *Manager) StartElevated(ctx context.Context, configPath string) error {
	m.mu.Lock()
	if m.running {
		m.mu.Unlock()
		return nil
	}
	m.mu.Unlock()
	m.ReapOrphans()
	return m.startElevated(ctx, configPath)
}

// Start launches the core with config. It waits until the API answers.
func (m *Manager) Start(ctx context.Context, configPath string) error {
	m.mu.Lock()
	if m.running {
		m.mu.Unlock()
		return nil
	}
	m.stopping = false
	m.tunTask = false
	m.pid = 0
	m.mu.Unlock()

	if !m.BinExists() {
		return errors.New("core is not installed")
	}
	m.ReapOrphans()
	if err := os.MkdirAll(m.Dir, 0o755); err != nil {
		return err
	}
	_ = os.MkdirAll(m.LogDir, 0o755)
	logPath := filepath.Join(m.LogDir, "core.log")
	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return err
	}

	cmd := exec.Command(m.BinPath, "--compatibility", "-d", m.Dir, "-f", configPath)
	cmd.Dir = m.Dir
	// clash-rs only reloads configs below its working directory unless the
	// paths are declared safe. The app keeps runtime.yaml in profiles/.
	cmd.Env = append(os.Environ(), "SAFE_PATHS="+filepath.Dir(m.Dir))
	cmd.Stdout = f
	cmd.Stderr = f
	hideWindow(cmd)
	if err := cmd.Start(); err != nil {
		f.Close()
		return fmt.Errorf("start core: %w", err)
	}

	m.mu.Lock()
	m.cmd = cmd
	m.logFile = f
	m.running = true
	m.startedAt = time.Now()
	m.lastErr = ""
	m.mu.Unlock()

	go m.tailLog(logPath)
	go func() {
		err := cmd.Wait()
		m.mu.Lock()
		m.running = false
		m.startedAt = time.Time{}
		stopping := m.stopping
		cb := m.onExit
		if err != nil && !m.stopping {
			m.lastErr = err.Error()
		}
		m.mu.Unlock()
		f.Close()
		if cb != nil && !stopping {
			reason := "内核已退出"
			if err != nil {
				reason = err.Error()
			}
			cb(reason)
		}
	}()

	return nil
}

// tailLog forwards new core log lines to OnLine while the process runs.
func (m *Manager) tailLog(path string) {
	f, err := os.Open(path)
	if err != nil {
		return
	}
	defer f.Close()
	var buf strings.Builder
	chunk := make([]byte, 4096)
	for {
		m.mu.Lock()
		running := m.running
		cb := m.onLine
		m.mu.Unlock()
		if !running {
			break
		}
		n, err := f.Read(chunk)
		if n > 0 {
			buf.Write(chunk[:n])
			for {
				s := buf.String()
				i := strings.IndexByte(s, '\n')
				if i < 0 {
					buf.Reset()
					buf.WriteString(s)
					break
				}
				line := strings.TrimRight(s[:i], "\r")
				buf.Reset()
				buf.WriteString(s[i+1:])
				if line != "" && cb != nil {
					cb(line)
				}
			}
		}
		if err != nil {
			time.Sleep(300 * time.Millisecond)
		}
	}
}

// Stop terminates the core.
func (m *Manager) Stop() error {
	m.mu.Lock()
	if !m.running {
		m.mu.Unlock()
		return nil
	}
	if m.tunTask {
		m.mu.Unlock()
		return m.stopElevated()
	}
	cmd := m.cmd
	m.stopping = true
	m.mu.Unlock()
	if cmd.Process != nil {
		err := cmd.Process.Kill()
		// Wait reaps the process; the waiter goroutine also calls Wait, so
		// ignore "already finished" errors.
		_ = err
	}
	deadline := time.Now().Add(4 * time.Second)
	for time.Now().Before(deadline) {
		m.mu.Lock()
		done := !m.running
		m.mu.Unlock()
		if done {
			return nil
		}
		time.Sleep(80 * time.Millisecond)
	}
	return errors.New("core did not stop")
}

// LastError is the exit error of the core, if it died on its own.
func (m *Manager) LastError() string {
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.lastErr
}
