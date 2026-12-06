//go:build !windows

package proc

func memory(pid int) int64 { return 0 }
