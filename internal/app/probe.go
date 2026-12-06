package app

import (
	"context"
	"crypto/tls"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"syscall"
	"time"
)

// ServiceTarget is one fixed HTTPS endpoint used by the test page. The list
// is intentionally hard-coded: tests must not send subscription data or
// arbitrary user URLs to third parties.
type ServiceTarget struct {
	ID   string
	Name string
	URL  string
}

// ServiceResult is the outcome of one probe. It lives in memory only.
type ServiceResult struct {
	Target     ServiceTarget
	StatusCode int
	Latency    time.Duration
	Err        string
	CheckedAt  time.Time
}

// Reachable means the endpoint answered with a non-5xx HTTP response. A 403
// from Cloudflare is still a reachable service, not a broken proxy.
func (r ServiceResult) Reachable() bool {
	return r.Err == "" && r.StatusCode >= 100 && r.StatusCode < 500
}

// ServiceTargets are the default checks shown on the test page. Endpoints are
// deliberately small: latency should measure connectivity, not how long a
// marketing homepage takes to stream its HTML.
var ServiceTargets = []ServiceTarget{
	{ID: "google", Name: "Google", URL: "https://www.google.com/generate_204"},
	{ID: "chatgpt", Name: "ChatGPT", URL: "https://chatgpt.com/robots.txt"},
	{ID: "claude", Name: "Claude", URL: "https://claude.ai/robots.txt"},
	{ID: "gemini", Name: "Gemini", URL: "https://gemini.google.com/robots.txt"},
	{ID: "youtube", Name: "YouTube", URL: "https://www.youtube.com/generate_204"},
	{ID: "github", Name: "GitHub", URL: "https://github.com/robots.txt"},
	{ID: "x", Name: "X", URL: "https://x.com/robots.txt"},
	{ID: "telegram", Name: "Telegram", URL: "https://telegram.org/robots.txt"},
	{ID: "netflix", Name: "Netflix", URL: "https://www.netflix.com/robots.txt"},
	{ID: "spotify", Name: "Spotify", URL: "https://www.spotify.com/robots.txt"},
	{ID: "wikipedia", Name: "Wikipedia", URL: "https://www.wikipedia.org/robots.txt"},
	{ID: "discord", Name: "Discord", URL: "https://discord.com/robots.txt"},
}

// classifyProbeError turns transport errors into short, actionable labels.
// Client timeouts and context deadlines are the same thing to a user; DNS,
// refused connections and TLS failures are not.
func classifyProbeError(err error) string {
	if err == nil {
		return ""
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "超时"
	}
	var netErr net.Error
	if errors.As(err, &netErr) && netErr.Timeout() {
		return "超时"
	}
	var dnsErr *net.DNSError
	if errors.As(err, &dnsErr) {
		return "DNS 失败"
	}
	if errors.Is(err, syscall.ECONNREFUSED) {
		return "连接被拒绝"
	}
	var sysErr *os.SyscallError
	if errors.As(err, &sysErr) && (errors.Is(sysErr.Err, syscall.ECONNREFUSED) || errors.Is(sysErr.Err, syscall.ECONNRESET)) {
		return "连接被拒绝"
	}
	low := strings.ToLower(err.Error())
	switch {
	case strings.Contains(low, "no such host"), strings.Contains(low, "server misbehaving"):
		return "DNS 失败"
	case strings.Contains(low, "tls"), strings.Contains(low, "x509"), strings.Contains(low, "handshake"):
		return "TLS 失败"
	case strings.Contains(low, "connection refused"), strings.Contains(low, "actively refused"):
		return "连接被拒绝"
	case strings.Contains(low, "connection reset"), strings.Contains(low, "eof"):
		return "连接被关闭"
	case strings.Contains(low, "timeout"), strings.Contains(low, "deadline exceeded"):
		return "超时"
	}
	return "连接失败"
}

// ProbeService sends one GET through the local mixed port. proxyPort is the
// mihomo mixed listener, so the request follows the active node and rules.
func ProbeService(ctx context.Context, proxyPort int, target ServiceTarget) ServiceResult {
	result := ServiceResult{Target: target, CheckedAt: time.Now()}
	if proxyPort < 1 || proxyPort > 65535 {
		result.Err = "代理端口无效"
		return result
	}
	proxyURL := &url.URL{Scheme: "http", Host: fmt.Sprintf("127.0.0.1:%d", proxyPort)}
	transport := &http.Transport{
		Proxy:               http.ProxyURL(proxyURL),
		TLSClientConfig:     &tls.Config{MinVersion: tls.VersionTLS12},
		ForceAttemptHTTP2:   true,
		DisableKeepAlives:   true,
		MaxIdleConnsPerHost: 1,
	}
	client := &http.Client{Transport: transport, Timeout: 10 * time.Second}
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, target.URL, nil)
	if err != nil {
		result.Err = "请求地址无效"
		return result
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/131.0 Safari/537.36 VPN233/0.3")
	req.Header.Set("Accept", "*/*")
	req.Header.Set("Accept-Language", "en-US,en;q=0.8")

	start := time.Now()
	resp, err := client.Do(req)
	result.Latency = time.Since(start)
	result.CheckedAt = time.Now()
	if err != nil {
		result.Err = classifyProbeError(err)
		return result
	}
	defer resp.Body.Close()
	result.StatusCode = resp.StatusCode
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 32*1024))
	if resp.StatusCode >= 500 {
		result.Err = fmt.Sprintf("HTTP %d", resp.StatusCode)
	}
	return result
}

// ProbeAll runs the targets concurrently and keeps the input order.
func ProbeAll(ctx context.Context, proxyPort int, targets []ServiceTarget) []ServiceResult {
	return ProbeAllStream(ctx, proxyPort, targets, nil)
}

// ProbeAllStream is ProbeAll with a callback as each target finishes. The
// callback runs on the worker goroutine; callers must marshal UI updates to
// the main thread themselves.
func ProbeAllStream(ctx context.Context, proxyPort int, targets []ServiceTarget, onResult func(ServiceResult)) []ServiceResult {
	out := make([]ServiceResult, len(targets))
	var wg sync.WaitGroup
	for i, target := range targets {
		wg.Add(1)
		go func(i int, target ServiceTarget) {
			defer wg.Done()
			result := ProbeService(ctx, proxyPort, target)
			out[i] = result
			if onResult != nil {
				onResult(result)
			}
		}(i, target)
	}
	wg.Wait()
	return out
}

// ServiceHost is a short label for the card subtitle.
func ServiceHost(target ServiceTarget) string {
	u, err := url.Parse(target.URL)
	if err != nil {
		return target.URL
	}
	return strings.TrimPrefix(u.Host, "www.")
}
