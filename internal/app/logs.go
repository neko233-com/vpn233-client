package app

import (
	"regexp"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

const (
	maxLogLines    = 800
	logQueueSize   = 2048
	logFlushPeriod = 120 * time.Millisecond
)

type logQueue struct {
	ch      chan LogEntry
	stop    chan struct{}
	once    sync.Once
	dropped atomic.Int64
}

func newLogQueue() *logQueue {
	return &logQueue{
		ch:   make(chan LogEntry, logQueueSize),
		stop: make(chan struct{}),
	}
}

func (q *logQueue) push(e LogEntry) {
	select {
	case q.ch <- e:
	default:
		q.dropped.Add(1)
	}
}

func (q *logQueue) shutdown() {
	q.once.Do(func() { close(q.stop) })
}

// run batches logs so a debug-level core cannot force one UI rebuild per line.
// The queue drops new rows when full instead of blocking the core reader.
func (q *logQueue) run(a *App) {
	ticker := time.NewTicker(logFlushPeriod)
	defer ticker.Stop()
	pending := make([]LogEntry, 0, 64)
	flush := func() {
		if len(pending) == 0 {
			return
		}
		batch := append([]LogEntry(nil), pending...)
		pending = pending[:0]
		a.post(func() { a.appendLogBatch(batch) })
	}
	for {
		select {
		case e := <-q.ch:
			pending = append(pending, e)
		case <-ticker.C:
			flush()
		case <-q.stop:
			flush()
			return
		}
	}
}

func (a *App) enqueueLog(level, msg string) {
	if a.logQueue == nil {
		return
	}
	var e LogEntry
	if strings.EqualFold(level, "core") {
		e = parseCoreLine(msg)
	} else {
		e = LogEntry{Time: time.Now(), Level: strings.ToUpper(level), Message: msg}
	}
	a.logQueue.push(e)
}

func (a *App) appendLogBatch(batch []LogEntry) {
	if len(batch) == 0 {
		return
	}
	a.Logs = append(a.Logs, batch...)
	if len(a.Logs) > maxLogLines {
		keep := a.Logs[len(a.Logs)-maxLogLines:]
		a.Logs = append([]LogEntry(nil), keep...)
	}
}

// ClearLogs empties the log view and its dropped-row counter.
func (a *App) ClearLogs() {
	a.Logs = nil
	if a.logQueue != nil {
		a.logQueue.dropped.Store(0)
	}
}

// DroppedLogs is the number of lines discarded because the UI queue was full.
func (a *App) DroppedLogs() int64 {
	if a.logQueue == nil {
		return 0
	}
	return a.logQueue.dropped.Load()
}

var (
	logLevelRe = regexp.MustCompile(`level=(\w+)`)
	logMsgRe   = regexp.MustCompile(`msg="((?:[^"\\]|\\.)*)"`)
	logTimeRe  = regexp.MustCompile(`time="([^"]+)"`)
)

// parseCoreLine turns mihomo's logfmt payload into something readable.
func parseCoreLine(line string) LogEntry {
	e := LogEntry{Time: time.Now(), Level: "INFO", Message: line}
	if m := logMsgRe.FindStringSubmatch(line); len(m) == 2 {
		e.Message = unescapeLog(m[1])
	}
	if m := logLevelRe.FindStringSubmatch(line); len(m) == 2 {
		e.Level = strings.ToUpper(m[1])
	}
	if m := logTimeRe.FindStringSubmatch(line); len(m) == 2 {
		if t, err := time.Parse(time.RFC3339Nano, m[1]); err == nil {
			e.Time = t
		}
	}
	return e
}

func unescapeLog(s string) string {
	var b strings.Builder
	for i := 0; i < len(s); i++ {
		if s[i] == '\\' && i+1 < len(s) {
			i++
		}
		b.WriteByte(s[i])
	}
	return b.String()
}
