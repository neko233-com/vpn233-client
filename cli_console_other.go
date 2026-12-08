//go:build !windows

package main

// attachConsole is a no-op outside Windows: console builds print normally.
func attachConsole() {}
