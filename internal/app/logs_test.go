package app

import (
	"strings"
	"testing"
	"time"
)

func TestAppendLogBatchCapsAt800AndKeepsNewest(t *testing.T) {
	a := &App{}
	batch := make([]LogEntry, 0, 900)
	for i := 0; i < 900; i++ {
		batch = append(batch, LogEntry{Time: time.Unix(int64(i), 0), Message: "line"})
	}
	a.appendLogBatch(batch)
	if len(a.Logs) != maxLogLines {
		t.Fatalf("len = %d, want %d", len(a.Logs), maxLogLines)
	}
	if !a.Logs[0].Time.Equal(time.Unix(100, 0)) {
		t.Fatalf("first = %v, want line 100", a.Logs[0].Time)
	}
}

func TestParseCoreLine(t *testing.T) {
	e := parseCoreLine(`time="2026-12-06T10:00:00.123Z" level=warning msg="dns: fallback \"failed\""`)
	if e.Level != "WARNING" {
		t.Fatalf("level = %q", e.Level)
	}
	if !strings.Contains(e.Message, `fallback "failed"`) {
		t.Fatalf("message = %q", e.Message)
	}
	if e.Time.Year() != 2026 {
		t.Fatalf("time = %v", e.Time)
	}
}

func TestNotePollFailureAndRecovery(t *testing.T) {
	a := &App{Running: true}
	a.notePollFailure(true)
	a.notePollFailure(true)
	if a.CoreError != "" {
		t.Fatalf("error too early: %q", a.CoreError)
	}
	a.notePollFailure(true)
	if a.CoreError != "内核无响应" || !a.Running {
		t.Fatalf("alive state = %q running=%v", a.CoreError, a.Running)
	}
	a.notePollSuccess()
	if a.CoreError != "" || a.PollFailures != 0 {
		t.Fatalf("recovery = %q failures=%d", a.CoreError, a.PollFailures)
	}
	a.notePollFailure(false)
	a.notePollFailure(false)
	a.notePollFailure(false)
	if a.CoreError != "内核已退出" || a.Running {
		t.Fatalf("dead state = %q running=%v", a.CoreError, a.Running)
	}
}
