// Package profile stores proxy profiles: remote Clash/Mihomo YAML
// subscriptions and local configuration files.
package profile

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"

	"gopkg.in/yaml.v3"
)

// subscriptionUA identifies the mihomo meta core to subscription portals so
// they return the full node list; a custom app UA is treated as a generic
// client and often handed an empty proxies block.
const subscriptionUA = "mihomo/v1.19.34"

// Profile is one subscription or local config the user imported.
type Profile struct {
	ID            string    `json:"id"`
	Name          string    `json:"name"`
	URL           string    `json:"url,omitempty"`
	Path          string    `json:"path"`
	Kind          string    `json:"kind"` // "remote" or "local"
	Updated       time.Time `json:"updated"`
	AutoUpdate    bool      `json:"autoUpdate"`
	IntervalHours int       `json:"intervalHours"`
	Traffic       string    `json:"traffic,omitempty"`
	Upload        int64     `json:"upload,omitempty"`
	Download      int64     `json:"download,omitempty"`
	Total         int64     `json:"total,omitempty"`
	Expire        int64     `json:"expire,omitempty"`
}

// Used is the traffic counted by the provider, when it reports usage.
func (p Profile) Used() int64 { return p.Upload + p.Download }

// Usage is the Subscription-Userinfo header some providers send.
type Usage struct {
	Upload   int64
	Download int64
	Total    int64
	Expire   int64
}

// Store is the directory of profiles and their metadata.
type Store struct {
	dir   string
	mu    sync.Mutex
	items []Profile
}

// Open loads the profiles in dir (creating it when missing).
func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, err
	}
	s := &Store{dir: dir}
	data, err := os.ReadFile(filepath.Join(dir, "profiles.json"))
	if err == nil {
		_ = json.Unmarshal(data, &s.items)
	}
	for i := range s.items {
		// A hand-edited or migrated profiles.json may hold a bare file name;
		// resolve it against the store so the core still finds the file.
		if s.items[i].Path == "" {
			s.items[i].Path = filepath.Join(dir, s.items[i].ID+".yaml")
		} else if !filepath.IsAbs(s.items[i].Path) {
			s.items[i].Path = filepath.Join(dir, s.items[i].Path)
		}
	}
	return s, nil
}

// Dir is where the profiles live.
func (s *Store) Dir() string { return s.dir }

// List returns a copy of the profiles.
func (s *Store) List() []Profile {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Profile, len(s.items))
	copy(out, s.items)
	return out
}

// Get finds a profile by ID.
func (s *Store) Get(id string) (Profile, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, p := range s.items {
		if p.ID == id {
			return p, true
		}
	}
	return Profile{}, false
}

// AddRemote downloads a subscription and stores it under name.
func (s *Store) AddRemote(name, url string) (Profile, error) {
	body, usage, err := fetch(url)
	if err != nil {
		return Profile{}, err
	}
	if err := validateYAML(body); err != nil {
		return Profile{}, err
	}
	if strings.TrimSpace(name) == "" {
		name = hostName(url)
	}
	id := newID()
	p := Profile{
		ID: id, Name: name, URL: url, Kind: "remote",
		Path: filepath.Join(s.dir, id+".yaml"), Updated: time.Now(),
		AutoUpdate: true, IntervalHours: 24,
		Upload: usage.Upload, Download: usage.Download, Total: usage.Total, Expire: usage.Expire,
	}
	if err := os.WriteFile(p.Path, body, 0o644); err != nil {
		return Profile{}, err
	}
	s.mu.Lock()
	s.items = append(s.items, p)
	err = s.saveLocked()
	s.mu.Unlock()
	return p, err
}

// AddLocal copies a local YAML file into the store.
func (s *Store) AddLocal(name, path string) (Profile, error) {
	body, err := os.ReadFile(path)
	if err != nil {
		return Profile{}, err
	}
	if err := validateYAML(body); err != nil {
		return Profile{}, err
	}
	if strings.TrimSpace(name) == "" {
		name = strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
	}
	id := newID()
	p := Profile{
		ID: id, Name: name, Kind: "local",
		Path: filepath.Join(s.dir, id+".yaml"), Updated: time.Now(),
	}
	if err := os.WriteFile(p.Path, body, 0o644); err != nil {
		return Profile{}, err
	}
	s.mu.Lock()
	s.items = append(s.items, p)
	err = s.saveLocked()
	s.mu.Unlock()
	return p, err
}

// Update re-downloads a remote profile. It copies the row under the lock and
// writes the result back by ID, so a concurrent List/Remove cannot race with a
// pointer into the slice.
func (s *Store) Update(id string) (Profile, error) {
	s.mu.Lock()
	var p Profile
	found := false
	for i := range s.items {
		if s.items[i].ID == id {
			p = s.items[i]
			found = true
			break
		}
	}
	s.mu.Unlock()
	if !found {
		return Profile{}, errors.New("profile not found")
	}
	if p.Kind != "remote" || p.URL == "" {
		return p, errors.New("local profile has no URL to update from")
	}
	body, usage, err := fetch(p.URL)
	if err != nil {
		return p, err
	}
	if err := validateYAML(body); err != nil {
		return p, err
	}
	if err := os.WriteFile(p.Path, body, 0o644); err != nil {
		return p, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	idx := -1
	for i := range s.items {
		if s.items[i].ID == id {
			idx = i
			break
		}
	}
	if idx < 0 {
		_ = os.Remove(p.Path)
		return Profile{}, errors.New("profile not found")
	}
	s.items[idx].Updated = time.Now()
	s.items[idx].Upload, s.items[idx].Download = usage.Upload, usage.Download
	s.items[idx].Total, s.items[idx].Expire = usage.Total, usage.Expire
	err = s.saveLocked()
	return s.items[idx], err
}

// Configure changes the per-profile auto-update policy.
func (s *Store) Configure(id string, auto bool, intervalHours int) error {
	if intervalHours < 1 {
		intervalHours = 24
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.items {
		if s.items[i].ID != id {
			continue
		}
		s.items[i].AutoUpdate = auto
		s.items[i].IntervalHours = intervalHours
		return s.saveLocked()
	}
	return errors.New("profile not found")
}

// Remove deletes a profile and its file.
func (s *Store) Remove(id string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i, p := range s.items {
		if p.ID == id {
			s.items = append(s.items[:i], s.items[i+1:]...)
			_ = os.Remove(p.Path)
			return s.saveLocked()
		}
	}
	return errors.New("profile not found")
}

// Rename changes the display name of a profile.
func (s *Store) Rename(id, name string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for i := range s.items {
		if s.items[i].ID == id {
			s.items[i].Name = name
			return s.saveLocked()
		}
	}
	return errors.New("profile not found")
}

func (s *Store) saveLocked() error {
	data, err := json.MarshalIndent(s.items, "", "  ")
	if err != nil {
		return err
	}
	tmp := filepath.Join(s.dir, "profiles.json.tmp")
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, filepath.Join(s.dir, "profiles.json"))
}

func fetch(url string) ([]byte, Usage, error) {
	var usage Usage
	req, err := http.NewRequest(http.MethodGet, url, nil)
	if err != nil {
		return nil, usage, err
	}
	// Subscription portals switch the output format by UA. A composite app UA
	// is not recognized, so they hand back an empty proxies block; identifying
	// as the mihomo meta core keeps the full node list. The version tracks
	// core.PinnedCoreVersion.
	req.Header.Set("User-Agent", subscriptionUA)
	client := &http.Client{Timeout: 45 * time.Second}
	res, err := client.Do(req)
	if err != nil {
		return nil, usage, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return nil, usage, fmt.Errorf("subscription returned %s", res.Status)
	}
	body, err := io.ReadAll(io.LimitReader(res.Body, 16<<20))
	if err != nil {
		return nil, usage, err
	}
	usage = parseUserinfo(res.Header.Get("Subscription-Userinfo"))
	return body, usage, nil
}

// parseUserinfo reads "upload=1; download=2; total=3; expire=4".
func parseUserinfo(s string) Usage {
	var u Usage
	for _, part := range strings.Split(s, ";") {
		kv := strings.SplitN(strings.TrimSpace(part), "=", 2)
		if len(kv) != 2 {
			continue
		}
		v, err := strconv.ParseInt(strings.TrimSpace(kv[1]), 10, 64)
		if err != nil {
			continue
		}
		switch strings.ToLower(strings.TrimSpace(kv[0])) {
		case "upload":
			u.Upload = v
		case "download":
			u.Download = v
		case "total":
			u.Total = v
		case "expire":
			u.Expire = v
		}
	}
	return u
}

// HasNodes reports whether a profile actually declares usable proxies.
// A subscription portal may return valid YAML with an empty proxies map;
// mihomo then exits with "cannot unmarshal !!map into []map[string]interface {}"
// and the app appears to have a broken kernel.
func HasNodes(body []byte) bool {
	var doc map[string]any
	if err := yaml.Unmarshal(body, &doc); err != nil || doc == nil {
		return false
	}
	if proxies, ok := doc["proxies"].([]any); ok && len(proxies) > 0 {
		return true
	}
	if providers, ok := doc["proxy-providers"].(map[string]any); ok && len(providers) > 0 {
		return true
	}
	return false
}

func validateYAML(body []byte) error {
	text := string(body)
	if strings.Contains(text, "proxies:") || strings.Contains(text, "proxy-groups:") || strings.Contains(text, "proxy-providers:") {
		return nil
	}
	return errors.New("not a Clash/Mihomo YAML profile (no proxies, proxy-groups or proxy-providers)")
}

func hostName(raw string) string {
	s := raw
	if i := strings.Index(s, "://"); i >= 0 {
		s = s[i+3:]
	}
	if i := strings.IndexAny(s, "/?#"); i >= 0 {
		s = s[:i]
	}
	if s == "" {
		return "订阅"
	}
	return s
}

func newID() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
