// Package sysproxy turns the operating system's HTTP proxy on and off.
package sysproxy

// Enable points the system HTTP/HTTPS proxy at 127.0.0.1:port.
func Enable(port int) error { return enable(port) }

// Disable turns the system proxy off.
func Disable() error { return disable() }

// Enabled reports whether the system proxy currently points at us.
func Enabled() bool { return enabled() }
