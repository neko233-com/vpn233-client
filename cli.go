package main

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"time"

	"github.com/neko233-com/vpn233-client/internal/core"
	"github.com/neko233-com/vpn233-client/internal/settings"
	"github.com/neko233-com/vpn233-client/internal/sysproxy"
)

// CLIState is what `vpn233 --cli state` prints. It answers "is the app
// actually working" without a window, which is what automated checks need.
type CLIState struct {
	DataDir        string `json:"dataDir"`
	ActiveProfile  string `json:"activeProfile"`
	CoreRunning    bool   `json:"coreRunning"`
	CoreVersion    string `json:"coreVersion,omitempty"`
	MixedPort      int    `json:"mixedPort"`
	ControllerPort int    `json:"controllerPort"`
	SystemProxy    bool   `json:"systemProxy"`
	Tun            bool   `json:"tun"`
	Error          string `json:"error,omitempty"`
}

func indexOf(args []string, want string) int {
	for i, a := range args {
		if a == want {
			return i
		}
	}
	return -1
}

// runtimePortsFile records the ports the running core actually bound after
// a busy port moved it. CLI commands run in another process, so settings
// alone would point at the requested port instead of the live one.
type runtimePortsFile struct {
	Mixed      int `json:"mixed"`
	Controller int `json:"controller"`
}

func runtimePorts(dataDir string, s settings.Settings) (mixed, controller int) {
	mixed, controller = s.MixedPort, s.ControllerPort
	b, err := os.ReadFile(filepath.Join(dataDir, "runtime-ports.json"))
	if err != nil {
		return mixed, controller
	}
	var rp runtimePortsFile
	if json.Unmarshal(b, &rp) != nil {
		return mixed, controller
	}
	if rp.Mixed > 0 {
		mixed = rp.Mixed
	}
	if rp.Controller > 0 {
		controller = rp.Controller
	}
	return mixed, controller
}

// runCLI serves the headless entry points. Exit code 0 means healthy.
func runCLI(dataDir string, args []string) int {
	attachConsole()
	if len(args) == 0 {
		fmt.Fprintln(os.Stderr, "usage: vpn233 --cli state | http <url> [--out file]")
		return 2
	}
	var out io.Writer = os.Stdout
	if i := indexOf(args, "--out"); i >= 0 && i+1 < len(args) {
		f, err := os.Create(args[i+1])
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			return 1
		}
		defer f.Close()
		out = f
		args = append(args[:i], args[i+2:]...)
	}
	s, err := settings.Load(dataDir)
	if err != nil {
		fmt.Fprintln(out, err)
		return 1
	}
	switch args[0] {
	case "state":
		mixed, controller := runtimePorts(dataDir, s)
		st := CLIState{
			DataDir:        dataDir,
			ActiveProfile:  s.ActiveProfile,
			MixedPort:      mixed,
			ControllerPort: controller,
			SystemProxy:    s.SystemProxy,
			Tun:            s.Tun,
		}
		c := core.NewClient(fmt.Sprintf("127.0.0.1:%d", controller), s.Secret)
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()
		if v, err := c.Version(ctx); err == nil {
			st.CoreRunning = true
			st.CoreVersion = v
			// Report the port the core really bound, not the one settings
			// asked for: scripts and humans both act on this number.
			if p, err := c.MixedPort(ctx); err == nil && p > 0 {
				st.MixedPort = p
			}
		} else {
			st.Error = err.Error()
		}
		data, _ := json.MarshalIndent(st, "", "  ")
		fmt.Fprintln(out, string(data))
		if !st.CoreRunning {
			return 1
		}
		return 0

	case "http":
		if len(args) < 2 {
			fmt.Fprintln(out, "usage: vpn233 --cli http <url> [--out file]")
			return 2
		}
		mixed, _ := runtimePorts(dataDir, s)
		return runHTTPThroughProxy(out, mixed, args[1])

	case "takeover":
		if len(args) < 2 || (args[1] != "on" && args[1] != "off") {
			fmt.Fprintln(out, "usage: vpn233 --cli takeover on|off")
			return 2
		}
		// One takeover switch: TUN. The window applies it live; a running
		// instance keeps its own state, so this writes settings for the next
		// start and says so.
		on := args[1] == "on"
		s.Tun = on
		if !on {
			s.SystemProxy = false
		}
		if err := s.Save(dataDir); err != nil {
			fmt.Fprintln(out, "settings not saved:", err)
			return 1
		}
		fmt.Fprintf(out, "takeover %s (虚拟网卡); restart VPN233 to apply\n", args[1])
		return 0

	default:
		fmt.Fprintf(out, "unknown command %q\n", args[0])
		return 2
	}
}

// runHTTPThroughProxy fetches url through the mix port, exactly like a
// browser would, and prints the status and timing.
func runHTTPThroughProxy(out io.Writer, port int, target string) int {
	proxyURL, err := url.Parse(fmt.Sprintf("http://127.0.0.1:%d", port))
	if err != nil {
		fmt.Fprintln(out, err)
		return 1
	}
	client := &http.Client{
		Timeout: 30 * time.Second,
		Transport: &http.Transport{
			Proxy:               http.ProxyURL(proxyURL),
			ForceAttemptHTTP2:   true,
			TLSHandshakeTimeout: 10 * time.Second,
		},
	}
	start := time.Now()
	resp, err := client.Get(target)
	if err != nil {
		fmt.Fprintf(out, "%s failed: %v\n", target, err)
		return 1
	}
	defer resp.Body.Close()
	n, _ := io.Copy(io.Discard, io.LimitReader(resp.Body, 64<<10))
	fmt.Fprintf(out, "%s %d %d bytes in %dms\n", target, resp.StatusCode, n, time.Since(start).Milliseconds())
	if resp.StatusCode >= 400 {
		return 1
	}
	return 0
}

// setSystemProxy flips the OS proxy, the same call the window makes.
func setSystemProxy(port int, on bool) error {
	if on {
		return sysproxy.Enable(port)
	}
	return sysproxy.Disable()
}

func proxyAddress(port int, on bool) string {
	if !on {
		return "off"
	}
	return fmt.Sprintf("127.0.0.1:%d", port)
}
