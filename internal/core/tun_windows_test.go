//go:build windows

package core

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"unicode/utf16"
)

func TestTunTaskXMLIsUTF16AndHighest(t *testing.T) {
	path := filepath.Join(t.TempDir(), "task.xml")
	xml := tunTaskXML(`C:\VPN\VPN233\VPN233.exe`, `C:\Users\a&b\AppData\Roaming\VPN233`, "S-1-5-21-1")
	if err := writeUTF16File(path, xml); err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(b) < 2 || b[0] != 0xff || b[1] != 0xfe {
		t.Fatalf("task XML is not UTF-16LE with a BOM: % x", b[:min(len(b), 4)])
	}
	units := make([]uint16, 0, (len(b)-2)/2)
	for i := 2; i+1 < len(b); i += 2 {
		units = append(units, uint16(b[i])|uint16(b[i+1])<<8)
	}
	text := string(utf16.Decode(units))
	for _, want := range []string{"HighestAvailable", "--tun-helper", "AppData\\Roaming\\VPN233", "S-1-5-21-1"} {
		if !strings.Contains(text, want) {
			t.Errorf("task XML lacks %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "a&b") {
		t.Error("data path was not XML-escaped")
	}
}

func TestTunTaskXMLAcceptedBySchtasks(t *testing.T) {
	if os.Getenv("VPN233_TEST_SCHTASKS") == "" {
		t.Skip("set VPN233_TEST_SCHTASKS=1 to exercise the Windows task scheduler")
	}
	path := filepath.Join(t.TempDir(), "task.xml")
	sid, err := currentUserSID()
	if err != nil {
		t.Fatal(err)
	}
	xml := tunTaskXML(`C:\Windows\System32\notepad.exe`, t.TempDir(), sid)
	// The real task needs an administrator; verify the exact XML shape with
	// the same task at the current privilege level.
	xml = strings.Replace(xml, "HighestAvailable", "LeastPrivilege", 1)
	if err := writeUTF16File(path, xml); err != nil {
		t.Fatal(err)
	}
	name := "VPN233XmlAcceptance"
	out, err := exec.Command("schtasks.exe", "/Create", "/XML", path, "/TN", name, "/F").CombinedOutput()
	if err != nil {
		t.Fatalf("schtasks rejected the task XML: %v\n%s", err, out)
	}
	defer exec.Command("schtasks.exe", "/Delete", "/TN", name, "/F").Run()
}
