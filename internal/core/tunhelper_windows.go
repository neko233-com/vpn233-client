//go:build windows

package core

import (
	"context"
	"encoding/binary"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode/utf16"

	"github.com/neko233-com/vpn233-client/internal/interop"
)

// HandleTunArgs runs the two privileged helper modes before the GUI starts.
// It reports whether the process was a helper and should exit.
func HandleTunArgs(args []string) bool {
	if hasArg(args, "--uninstall-cleanup") {
		uninstallCleanup()
		return true
	}
	if !hasArg(args, "--install-tun-task") && !hasArg(args, "--tun-helper") {
		return false
	}
	if hasArg(args, "--install-tun-task") {
		installTunTask(argValue(args, "--data"), argValue(args, "--sid"))
		return true
	}
	runTunHelper(argValue(args, "--data"))
	return true
}

func hasArg(args []string, name string) bool {
	for _, a := range args {
		if a == name {
			return true
		}
	}
	return false
}

func argValue(args []string, name string) string {
	for i, a := range args {
		if a == name && i+1 < len(args) {
			return args[i+1]
		}
		if strings.HasPrefix(a, name+"=") {
			return strings.TrimPrefix(a, name+"=")
		}
	}
	return ""
}

func installTunTask(dataDir, sid string) {
	if dataDir == "" || !elevated() {
		return
	}
	errFile := filepath.Join(dataDir, "tun-task.err")
	_ = os.Remove(errFile)
	exe, err := os.Executable()
	if err != nil {
		writeTaskErr(errFile, err)
		return
	}
	if sid == "" || !strings.HasPrefix(sid, "S-1-5-") {
		sid, err = currentUserSID()
		if err != nil {
			writeTaskErr(errFile, err)
			return
		}
	}
	corePath := filepath.Join(filepath.Dir(exe), "vpn233-engine.exe")
	if st, err := os.Stat(corePath); err != nil || st.IsDir() {
		writeTaskErr(errFile, fmt.Errorf("安装目录缺少内置内核：%s", corePath))
		return
	}
	protectedDir := filepath.Join(os.Getenv("ProgramData"), "VPN233")
	if protectedDir == `VPN233` {
		protectedDir = `C:\ProgramData\VPN233`
	}
	if err := os.MkdirAll(protectedDir, 0o755); err != nil {
		writeTaskErr(errFile, err)
		return
	}
	protectedExe := filepath.Join(protectedDir, "VPN233.exe")
	protectedCore := filepath.Join(protectedDir, "vpn233-engine.exe")
	// Apply the directory ACL before writing the helper files so they inherit
	// the read/execute ACE for normal users. The scheduled task runs as the
	// logged-on user, not as the elevated installer.
	icaclsDir := exec.Command("icacls.exe", protectedDir,
		"/inheritance:r",
		"/grant:r", "*S-1-5-32-544:(OI)(CI)F",
		"/grant:r", "*S-1-5-18:(OI)(CI)F",
		"/grant:r", "*S-1-5-32-545:(OI)(CI)RX")
	hideWindow(icaclsDir)
	if out, err := icaclsDir.CombinedOutput(); err != nil {
		writeTaskErr(errFile, fmt.Errorf("保护虚拟网卡 helper 目录：%v %s", err, strings.TrimSpace(string(out))))
		return
	}
	_ = os.Remove(protectedExe)
	_ = os.Remove(protectedCore)
	if err := copyFile(exe, protectedExe); err != nil {
		writeTaskErr(errFile, fmt.Errorf("复制虚拟网卡 helper：%w", err))
		return
	}
	if err := copyFile(corePath, protectedCore); err != nil {
		writeTaskErr(errFile, fmt.Errorf("复制虚拟网卡内核：%w", err))
		return
	}
	allowEngineFirewall(protectedCore)
	allowEngineFirewall(corePath)
	for _, p := range []string{protectedExe, protectedCore} {
		icaclsFile := exec.Command("icacls.exe", p,
			"/grant:r", "*S-1-5-32-545:RX")
		hideWindow(icaclsFile)
		if out, err := icaclsFile.CombinedOutput(); err != nil {
			writeTaskErr(errFile, fmt.Errorf("授权虚拟网卡文件：%v %s", err, strings.TrimSpace(string(out))))
			return
		}
	}
	xmlPath := filepath.Join(dataDir, "tun-task.xml")
	if err := os.MkdirAll(dataDir, 0o755); err != nil {
		writeTaskErr(errFile, err)
		return
	}
	if err := writeUTF16File(xmlPath, tunTaskXML(protectedExe, dataDir, sid)); err != nil {
		writeTaskErr(errFile, err)
		return
	}
	cmd := exec.Command("schtasks.exe", "/Create", "/XML", xmlPath, "/TN", tunTaskName, "/F")
	hideWindow(cmd)
	if out, err := cmd.CombinedOutput(); err != nil {
		writeTaskErr(errFile, fmt.Errorf("注册虚拟网卡任务失败：%v %s", err, strings.TrimSpace(string(out))))
		return
	}
	_ = os.Remove(errFile)
}

// allowEngineFirewall adds an inbound allow rule for the elevated copy of
// the engine. Without it Windows drops a large share of the TCP streams that
// arrive through the TUN adapter: small 204 requests sometimes get through,
// a full Google TLS handshake does not. Run with a high token at install and
// helper startup, and keep it idempotent across upgrades.
func allowEngineFirewall(path string) {
	if path == "" {
		return
	}
	name := "VPN233 Engine TUN (" + path + ")"
	ps := "if (-not (Get-NetFirewallRule -DisplayName '" + name + "' -ErrorAction SilentlyContinue)) { " +
		"New-NetFirewallRule -DisplayName '" + name + "' -Direction Inbound -Program '" + path + "' -Action Allow -Profile Any -ErrorAction SilentlyContinue | Out-Null }"
	cmd := exec.Command("powershell.exe", "-NoProfile", "-Command", ps)
	hideWindow(cmd)
	// PowerShell startup can take minutes on this machine. Never block TUN
	// startup on it; the rule is added in the background and the installer
	// already created it in the common case.
	_ = cmd.Start()
}

func writeTaskErr(path string, err error) {
	_ = os.WriteFile(path, []byte(err.Error()), 0o644)
}

func tunTaskXML(exe, dataDir, sid string) string {
	args := `--tun-helper --data "` + dataDir + `"`
	return `<?xml version="1.0" encoding="UTF-16"?>
<Task version="1.2" xmlns="http://schemas.microsoft.com/windows/2004/02/mit/task">
  <RegistrationInfo>
    <Description>VPN233 虚拟网卡 helper</Description>
  </RegistrationInfo>
  <Triggers />
  <Principals>
    <Principal id="Author">
      <UserId>` + xmlEscape(sid) + `</UserId>
      <LogonType>InteractiveToken</LogonType>
      <RunLevel>HighestAvailable</RunLevel>
    </Principal>
  </Principals>
  <Settings>
    <MultipleInstancesPolicy>IgnoreNew</MultipleInstancesPolicy>
    <DisallowStartIfOnBatteries>false</DisallowStartIfOnBatteries>
    <StopIfGoingOnBatteries>false</StopIfGoingOnBatteries>
    <AllowHardTerminate>true</AllowHardTerminate>
    <StartWhenAvailable>false</StartWhenAvailable>
    <RunOnlyIfNetworkAvailable>false</RunOnlyIfNetworkAvailable>
    <IdleSettings>
      <StopOnIdleEnd>false</StopOnIdleEnd>
      <RestartOnIdle>false</RestartOnIdle>
    </IdleSettings>
    <AllowStartOnDemand>true</AllowStartOnDemand>
    <Enabled>true</Enabled>
    <Hidden>true</Hidden>
    <RunOnlyIfIdle>false</RunOnlyIfIdle>
    <WakeToRun>false</WakeToRun>
    <ExecutionTimeLimit>PT0S</ExecutionTimeLimit>
    <Priority>7</Priority>
  </Settings>
  <Actions Context="Author">
    <Exec>
      <Command>` + xmlEscape(exe) + `</Command>
      <Arguments>` + xmlEscape(args) + `</Arguments>
    </Exec>
  </Actions>
</Task>
`
}

func xmlEscape(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;", `"`, "&quot;", "'", "&apos;")
	return r.Replace(s)
}

// schtasks rejects UTF-8 task XML; it expects a UTF-16 little-endian file
// with a BOM.
func writeUTF16File(path, content string) error {
	units := utf16.Encode([]rune(content))
	buf := make([]byte, 2+len(units)*2)
	buf[0], buf[1] = 0xff, 0xfe
	for i, u := range units {
		binary.LittleEndian.PutUint16(buf[2+i*2:], u)
	}
	return os.WriteFile(path, buf, 0o644)
}

func copyFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := dst + ".tmp"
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
	_ = os.Remove(dst)
	return os.Rename(tmp, dst)
}

func runTunHelper(dataDir string) {
	if dataDir == "" || !elevated() {
		return
	}
	exe, err := os.Executable()
	if err != nil {
		return
	}
	corePath := filepath.Join(filepath.Dir(exe), "vpn233-engine.exe")
	if st, err := os.Stat(corePath); err != nil || st.IsDir() {
		return
	}
	config := filepath.Join(dataDir, "profiles", "runtime.yaml")
	if st, err := os.Stat(config); err != nil || st.IsDir() {
		return
	}
	coreDir := filepath.Join(dataDir, "core")
	logDir := filepath.Join(dataDir, "logs")
	_ = os.MkdirAll(coreDir, 0o755)
	_ = os.MkdirAll(logDir, 0o755)
	logPath := filepath.Join(logDir, "core.log")
	pidPath := filepath.Join(dataDir, "tun.pid")
	stopPath := filepath.Join(dataDir, "tun.stop")
	parentPath := filepath.Join(dataDir, "tun.parent")
	_ = os.Remove(pidPath)

	// This helper is the only privileged thing that knows how the core was
	// started, so it is also the only place able to clear a core left over
	// from a force-quit: that process keeps 7770/7771 bound and the next
	// launch would silently drift to 7773/7774.
	reclaimClashVerge(dataDir)
	killStaleCores()

	f, err := os.OpenFile(logPath, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o644)
	if err != nil {
		return
	}
	cmd := exec.Command(corePath, "--compatibility", "-d", coreDir, "-f", config)
	cmd.Dir = coreDir
	cmd.Env = append(os.Environ(), "SAFE_PATHS="+dataDir)
	cmd.Stdout = f
	cmd.Stderr = f
	hideWindow(cmd)
	if err := cmd.Start(); err != nil {
		f.Close()
		return
	}
	pid := cmd.Process.Pid
	_ = os.WriteFile(pidPath, []byte(strconv.Itoa(pid)), 0o644)
	parent := readIntFile(parentPath)

	done := make(chan struct{})
	go func() {
		_ = cmd.Wait()
		close(done)
	}()
	ticker := time.NewTicker(400 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-done:
			cleanupHelper(pidPath, stopPath)
			f.Close()
			return
		case <-ticker.C:
			stop := false
			if _, err := os.Stat(stopPath); err == nil {
				stop = true
			}
			if parent > 0 && !processAlive(uint32(parent)) {
				stop = true
			}
			if stop {
				if cmd.Process != nil {
					_ = cmd.Process.Kill()
				}
				<-done
				cleanupHelper(pidPath, stopPath)
				f.Close()
				return
			}
		}
	}
}

func cleanupHelper(pidPath, stopPath string) {
	_ = os.Remove(pidPath)
	_ = os.Remove(stopPath)
}

// reclaimClashVerge ends Clash Verge before our core takes the tunnel. The
// app writes the marker only while "replace Clash Verge" is on, and only the
// elevated helper can end a Verge core that its service started as SYSTEM.
// The names it killed are written back for the window to report once.
func reclaimClashVerge(dataDir string) {
	marker := filepath.Join(dataDir, "tun.replace")
	if _, err := os.Stat(marker); err != nil {
		return
	}
	_ = os.Remove(marker)
	names := interop.Quit(6 * time.Second)
	if len(names) == 0 {
		return
	}
	_ = os.WriteFile(filepath.Join(dataDir, "clash-verge.replaced"), []byte(strings.Join(names, ", ")), 0o644)
}

// killStaleCores terminates core processes from earlier runs. Only this helper
// runs elevated, so only it can end a core the UI lost track of. Clash Verge
// ships verge-mihomo.exe, so the image name is a safe filter here.
func killStaleCores() {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	tasklist := exec.CommandContext(ctx, "tasklist.exe", "/NH", "/FO", "CSV", "/FI", "IMAGENAME eq "+exeName())
	hideWindow(tasklist)
	out, err := tasklist.Output()
	if err != nil {
		return
	}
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
		if err != nil || pid <= 0 {
			continue
		}
		kctx, kcancel := context.WithTimeout(context.Background(), 3*time.Second)
		cmd := exec.CommandContext(kctx, "taskkill.exe", "/F", "/PID", strconv.Itoa(pid))
		hideWindow(cmd)
		_ = cmd.Run()
		kcancel()
	}
	time.Sleep(300 * time.Millisecond)
}

// uninstallCleanup removes the privileged helper state that a per-user
// uninstaller cannot remove by itself. It re-launches once with runas.
func uninstallCleanup() {
	if !elevated() {
		exe, err := os.Executable()
		if err != nil {
			return
		}
		ps := fmt.Sprintf("Start-Process -FilePath %q -ArgumentList '--uninstall-cleanup','--elevated' -Verb RunAs -Wait", exe)
		cmd := exec.Command("powershell.exe", "-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", ps)
		hideWindow(cmd)
		_ = cmd.Run()
		return
	}

	endTask := exec.Command("schtasks.exe", "/End", "/TN", tunTaskName)
	hideWindow(endTask)
	_ = endTask.Run()
	delTask := exec.Command("schtasks.exe", "/Delete", "/TN", tunTaskName, "/F")
	hideWindow(delTask)
	_ = delTask.Run()
	time.Sleep(300 * time.Millisecond)

	programData := os.Getenv("ProgramData")
	if programData == "" {
		programData = `C:\ProgramData`
	}
	_ = os.RemoveAll(filepath.Join(programData, "VPN233"))
	_ = os.Remove(filepath.Join(programData, "Microsoft", "Windows", "Start Menu", "Programs", "VPN233.lnk"))
	regDel := func(key string) {
		cmd := exec.Command("reg.exe", "delete", key, "/f")
		hideWindow(cmd)
		_ = cmd.Run()
	}
	regDel(`HKLM\Software\Microsoft\Windows\CurrentVersion\Uninstall\com.neko233.vpn233`)
	regDel(`HKLM\Software\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall\com.neko233.vpn233`)

	profile := os.Getenv("USERPROFILE")
	if profile != "" {
		_ = os.Remove(filepath.Join(profile, "Desktop", "VPN233.lnk"))
		_ = os.Remove(filepath.Join(profile, "AppData", "Roaming", "Microsoft", "Windows", "Start Menu", "Programs", "VPN233.lnk"))
	}
	public := os.Getenv("PUBLIC")
	if public == "" {
		public = `C:\Users\Public`
	}
	_ = os.Remove(filepath.Join(public, "Desktop", "VPN233.lnk"))
}
