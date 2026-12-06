package app

import (
	"context"
	"errors"
	"net"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"syscall"
	"testing"
)

func TestServiceTargetsIncludeRequired(t *testing.T) {
	want := map[string]bool{"google": false, "chatgpt": false, "claude": false, "gemini": false}
	for _, target := range ServiceTargets {
		if _, ok := want[target.ID]; ok {
			want[target.ID] = true
		}
	}
	for id, found := range want {
		if !found {
			t.Fatalf("missing required service %q", id)
		}
	}
}

func TestProbeServiceThroughProxy(t *testing.T) {
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer proxy.Close()
	u, err := url.Parse(proxy.URL)
	if err != nil {
		t.Fatal(err)
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil {
		t.Fatal(err)
	}
	result := ProbeService(context.Background(), port, ServiceTarget{
		ID: "test", Name: "Test", URL: "http://example.com/",
	})
	if !result.Reachable() {
		t.Fatalf("expected reachable, got %+v", result)
	}
	if result.StatusCode != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", result.StatusCode)
	}
}

func TestProbeServiceClassifiesServerError(t *testing.T) {
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusServiceUnavailable)
	}))
	defer proxy.Close()
	u, _ := url.Parse(proxy.URL)
	port, _ := strconv.Atoi(u.Port())
	result := ProbeService(context.Background(), port, ServiceTarget{
		ID: "test", Name: "Test", URL: "http://example.com/",
	})
	if result.Reachable() {
		t.Fatalf("503 must not be reachable: %+v", result)
	}
	if result.Err == "" {
		t.Fatal("503 should carry an error label")
	}
}

func TestProbeAllKeepsOrder(t *testing.T) {
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNoContent)
	}))
	defer proxy.Close()
	u, _ := url.Parse(proxy.URL)
	port, _ := strconv.Atoi(u.Port())
	targets := []ServiceTarget{
		{ID: "a", Name: "A", URL: "http://a.example/"},
		{ID: "b", Name: "B", URL: "http://b.example/"},
		{ID: "c", Name: "C", URL: "http://c.example/"},
	}
	results := ProbeAll(context.Background(), port, targets)
	if len(results) != len(targets) {
		t.Fatalf("got %d results, want %d", len(results), len(targets))
	}
	for i := range targets {
		if results[i].Target.ID != targets[i].ID {
			t.Fatalf("result %d = %q, want %q", i, results[i].Target.ID, targets[i].ID)
		}
		if !results[i].Reachable() {
			t.Fatalf("result %d not reachable: %+v", i, results[i])
		}
	}
}

func TestProbeServiceInvalidPort(t *testing.T) {
	result := ProbeService(context.Background(), 0, ServiceTarget{ID: "x", Name: "X", URL: "https://example.com/"})
	if result.Err == "" || result.Reachable() {
		t.Fatalf("invalid port should fail: %+v", result)
	}
}

func TestClassifyProbeError(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want string
	}{
		{"nil", nil, ""},
		{"context deadline", context.DeadlineExceeded, "超时"},
		{"dns", &net.DNSError{Err: "no such host", Name: "example.com"}, "DNS 失败"},
		{"refused", syscall.ECONNREFUSED, "连接被拒绝"},
		{"wrapped refused", &url.Error{Op: "Get", URL: "https://example.com/", Err: syscall.ECONNREFUSED}, "连接被拒绝"},
		{"tls", errors.New("tls: handshake failure"), "TLS 失败"},
		{"eof", errors.New("unexpected EOF"), "连接被关闭"},
		{"generic", errors.New("network is unreachable"), "连接失败"},
	}
	for _, tt := range tests {
		if got := classifyProbeError(tt.err); got != tt.want {
			t.Fatalf("%s: got %q, want %q", tt.name, got, tt.want)
		}
	}
}
