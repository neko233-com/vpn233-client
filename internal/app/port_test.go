package app

import (
	"net"
	"strings"
	"testing"
)

// The pre-flight check exists so a port already taken by Clash Verge or any
// other tool is reported by name instead of a bare "core did not answer".
func TestCheckPortRejectsOccupiedPort(t *testing.T) {
	l, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := l.Addr().(*net.TCPAddr).Port
	if err := checkPort(port); err == nil {
		t.Fatalf("port %d is occupied but passed the check", port)
	} else if !strings.Contains(err.Error(), "已被占用") {
		t.Fatalf("error should name the problem, got %q", err)
	}
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	if err := checkPort(port); err != nil {
		t.Fatalf("released port %d should pass, got %v", port, err)
	}
}
