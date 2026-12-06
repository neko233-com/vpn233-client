//go:build windows

package startup

import "testing"

func TestWindowsRunCommandQuotesPath(t *testing.T) {
	got := windowsRunCommand(`C:\Program Files\VPN233\VPN233.exe`)
	want := `"C:\Program Files\VPN233\VPN233.exe" --hidden`
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
