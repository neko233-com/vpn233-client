//go:build !windows

package interop

import "time"

// Running lists other proxy clients that are alive. Only Windows ships Clash
// Verge with a background core, so the other platforms have nothing to end.
func Running() []string { return nil }

// Quit ends another proxy client. It is a no-op outside Windows.
func Quit(time.Duration) []string { return nil }

// ForeignTun reports a TUN adapter owned by another client.
func ForeignTun() bool { return false }
