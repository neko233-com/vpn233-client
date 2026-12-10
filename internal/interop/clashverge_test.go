//go:build windows

package interop

import "testing"

// tasklist prints CSV; matching is on the quoted image name so a process name
// that merely contains "clash" (a chat app, say) is never ended.
const tasklistSample = `"verge-mihomo.exe","20212","Console","1","120,000 K"
"mihomo.exe","10672","Console","1","88,000 K"
"clash-verge-service.exe","4568","Services","0","12,000 K"
"not-clash-verge.exe","999","Console","1","1 K"
`

func TestRunningInFindsVergeCoreAndApp(t *testing.T) {
	found := runningIn(tasklistSample)
	if len(found) != 1 || found[0] != "verge-mihomo.exe" {
		t.Fatalf("matched %v", found)
	}
}

func TestRunningInIgnoresServiceAndLookalikes(t *testing.T) {
	for _, img := range runningIn(tasklistSample) {
		switch img {
		case "clash-verge-service.exe", "not-clash-verge.exe", "mihomo.exe":
			t.Fatalf("%s must not be ended by the takeover", img)
		}
	}
}
