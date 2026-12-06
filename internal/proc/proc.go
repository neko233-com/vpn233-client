// Package proc exposes small, read-only facts about OS processes.
package proc

// Memory returns the working set of pid in bytes, or 0 when unavailable.
func Memory(pid int) int64 { return memory(pid) }
