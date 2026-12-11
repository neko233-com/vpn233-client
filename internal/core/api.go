package core

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"sort"
	"strings"
	"time"

	"github.com/coder/websocket"
)

// Client talks to the core's local REST and WebSocket API.
type Client struct {
	Base   string // http://127.0.0.1:7771
	Secret string
	HTTP   *http.Client
}

// NewClient makes a client for the local controller.
func NewClient(addr, secret string) *Client {
	return &Client{
		Base:   "http://" + addr,
		Secret: secret,
		HTTP:   &http.Client{Timeout: 6 * time.Second},
	}
}

// Proxy is a node or a policy group as the API describes it.
type Proxy struct {
	Name    string    `json:"name"`
	Type    string    `json:"type"`
	Now     string    `json:"now"`
	All     []string  `json:"all"`
	History []History `json:"history"`
	Hidden  bool      `json:"hidden"`
	UDP     bool      `json:"udp"`
}

// History is one delay sample.
type History struct {
	Time  time.Time `json:"time"`
	Delay int       `json:"delay"`
}

// IsGroup reports whether the proxy is a policy group.
func (p Proxy) IsGroup() bool {
	switch p.Type {
	case "Selector", "URLTest", "Fallback", "LoadBalance", "Relay":
		return true
	}
	return false
}

// Rule is one routing rule.
type Rule struct {
	Type    string `json:"type"`
	Payload string `json:"payload"`
	Proxy   string `json:"proxy"`
}

// Connection is one live connection as the core reports it.
type Connection struct {
	ID       string         `json:"id"`
	Metadata ConnectionMeta `json:"metadata"`
	Upload   int64          `json:"upload"`
	Download int64          `json:"download"`
	Chains   []string       `json:"chains"`
	Rule     string         `json:"rule"`
	RulePay  string         `json:"rulePayload"`
	Start    string         `json:"start"`
}

// ConnectionMeta describes where a connection came from and where it goes.
type ConnectionMeta struct {
	Host     string `json:"host"`
	Process  string `json:"process"`
	Rule     string `json:"rule"`
	RulePay  string `json:"rulePayload"`
	Network  string `json:"network"`
	DestIP   string `json:"destinationIP"`
	DestPort string `json:"destinationPort"`
}

// Connections is the traffic totals and the live connection list.
type Connections struct {
	DownloadTotal int64        `json:"downloadTotal"`
	UploadTotal   int64        `json:"uploadTotal"`
	Connections   []Connection `json:"connections"`
}

func (c *Client) do(ctx context.Context, method, path string, body any, out any) error {
	var rdr io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		if err != nil {
			return err
		}
		rdr = bytes.NewReader(data)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.Base+path, rdr)
	if err != nil {
		return err
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.Secret != "" {
		req.Header.Set("Authorization", "Bearer "+c.Secret)
	}
	res, err := c.HTTP.Do(req)
	if err != nil {
		return err
	}
	defer res.Body.Close()
	data, err := io.ReadAll(io.LimitReader(res.Body, 32<<20))
	if err != nil {
		return err
	}
	if res.StatusCode < 200 || res.StatusCode > 299 {
		msg := strings.TrimSpace(string(data))
		if len(msg) > 200 {
			msg = msg[:200]
		}
		return fmt.Errorf("%s %s: %s %s", method, path, res.Status, msg)
	}
	if out != nil {
		return json.Unmarshal(data, out)
	}
	return nil
}

// Version returns the core version.
func (c *Client) Version(ctx context.Context) (string, error) {
	var v struct {
		Version string `json:"version"`
		Meta    bool   `json:"meta"`
	}
	if err := c.do(ctx, http.MethodGet, "/version", nil, &v); err != nil {
		return "", err
	}
	return v.Version, nil
}

// Proxies returns every proxy and group by name.
func (c *Client) Proxies(ctx context.Context) (map[string]Proxy, error) {
	var out struct {
		Proxies map[string]Proxy `json:"proxies"`
	}
	if err := c.do(ctx, http.MethodGet, "/proxies", nil, &out); err != nil {
		return nil, err
	}
	return out.Proxies, nil
}

// Groups returns the policy groups, ordered: GLOBAL first, then by name.
func (c *Client) Groups(ctx context.Context) ([]Proxy, error) {
	all, err := c.Proxies(ctx)
	if err != nil {
		return nil, err
	}
	return GroupsFrom(all), nil
}

// GroupsFrom filters a proxy map down to the policy groups, ordered:
// GLOBAL first, then by name.
func GroupsFrom(all map[string]Proxy) []Proxy {
	var groups []Proxy
	for _, p := range all {
		if p.IsGroup() {
			groups = append(groups, p)
		}
	}
	sort.Slice(groups, func(i, j int) bool {
		if groups[i].Name == "GLOBAL" {
			return true
		}
		if groups[j].Name == "GLOBAL" {
			return false
		}
		return groups[i].Name < groups[j].Name
	})
	return groups
}

// Select chooses the node of a selector group.
func (c *Client) Select(ctx context.Context, group, node string) error {
	return c.do(ctx, http.MethodPut, "/proxies/"+url.PathEscape(group), map[string]string{"name": node}, nil)
}

// DelayTestURL is the health-check endpoint for node tests. HTTPS keeps
// middleboxes from hijacking the plain-HTTP 204, and Cloudflare answers it
// from edge nodes close to most exits. mihomo itself warns when a group URL
// is plain HTTP.
const DelayTestURL = "https://cp.cloudflare.com/generate_204"

// DelayFallbackURL is tried when the first URL times out on every node: some
// networks block Cloudflare but reach Google, and the reverse.
const DelayFallbackURL = "https://www.gstatic.com/generate_204"

// Delay measures one node in milliseconds, or returns an error on timeout.
func (c *Client) Delay(ctx context.Context, name string, timeout time.Duration) (int, error) {
	return c.DelayURL(ctx, name, timeout, DelayTestURL)
}

// DelayURL is Delay against an explicit health-check URL.
func (c *Client) DelayURL(ctx context.Context, name string, timeout time.Duration, testURL string) (int, error) {
	q := url.Values{}
	q.Set("timeout", fmt.Sprint(timeout.Milliseconds()))
	q.Set("url", testURL)
	var out struct {
		Delay int `json:"delay"`
	}
	if err := c.do(ctx, http.MethodGet, "/proxies/"+url.PathEscape(name)+"/delay?"+q.Encode(), nil, &out); err != nil {
		return 0, err
	}
	return out.Delay, nil
}

// GroupDelay measures every node of a group.
func (c *Client) GroupDelay(ctx context.Context, group string, timeout time.Duration) (map[string]int, error) {
	q := url.Values{}
	q.Set("timeout", fmt.Sprint(timeout.Milliseconds()))
	q.Set("url", DelayTestURL)
	var out map[string]int
	err := c.do(ctx, http.MethodGet, "/group/"+url.PathEscape(group)+"/delay?"+q.Encode(), nil, &out)
	return out, err
}

// Reload has the core read config again, without dropping connections it
// can keep.
func (c *Client) Reload(ctx context.Context, path string) error {
	return c.do(ctx, http.MethodPut, "/configs?force=true", map[string]string{"path": path}, nil)
}

// SetMode switches rule, global or direct mode.
func (c *Client) SetMode(ctx context.Context, mode string) error {
	return c.do(ctx, http.MethodPatch, "/configs", map[string]string{"mode": mode}, nil)
}

// MixedPort reports the port the running core actually listens on. The value
// in settings is only what was asked for: a busy port moves the core, so
// anything that reports the port to the user or a script must ask the core.
func (c *Client) MixedPort(ctx context.Context) (int, error) {
	var out struct {
		MixedPort int `json:"mixed-port"`
	}
	if err := c.do(ctx, http.MethodGet, "/configs", nil, &out); err != nil {
		return 0, err
	}
	return out.MixedPort, nil
}

// Rules returns the routing rules.
func (c *Client) Rules(ctx context.Context) ([]Rule, error) {
	var out struct {
		Rules []Rule `json:"rules"`
	}
	if err := c.do(ctx, http.MethodGet, "/rules", nil, &out); err != nil {
		return nil, err
	}
	return out.Rules, nil
}

// Connections returns the totals and live connections.
func (c *Client) Connections(ctx context.Context) (*Connections, error) {
	var out Connections
	if err := c.do(ctx, http.MethodGet, "/connections", nil, &out); err != nil {
		return nil, err
	}
	return &out, nil
}

// CloseConnection closes one live connection.
func (c *Client) CloseConnection(ctx context.Context, id string) error {
	return c.do(ctx, http.MethodDelete, "/connections/"+url.PathEscape(id), nil, nil)
}

// CloseAllConnections closes every live connection.
func (c *Client) CloseAllConnections(ctx context.Context) error {
	return c.do(ctx, http.MethodDelete, "/connections", nil, nil)
}

// Log is one log line from the stream.
type Log struct {
	Type    string `json:"type"`
	Payload string `json:"payload"`
}

// Logs streams the core's logs until ctx ends.
func (c *Client) Logs(ctx context.Context, level string, fn func(Log)) error {
	u, err := url.Parse(c.Base)
	if err != nil {
		return err
	}
	u.Scheme = "ws"
	u.Path = "/logs"
	q := u.Query()
	q.Set("level", level)
	u.RawQuery = q.Encode()

	opts := &websocket.DialOptions{}
	if c.Secret != "" {
		opts.HTTPHeader = http.Header{"Authorization": []string{"Bearer " + c.Secret}}
	}
	conn, _, err := websocket.Dial(ctx, u.String(), opts)
	if err != nil {
		return err
	}
	defer conn.CloseNow()
	conn.SetReadLimit(1 << 20)
	for {
		_, data, err := conn.Read(ctx)
		if err != nil {
			return err
		}
		var l Log
		if err := json.Unmarshal(data, &l); err != nil {
			continue
		}
		fn(l)
	}
}
