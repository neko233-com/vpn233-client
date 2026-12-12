package app

import (
	"errors"
	"os"
	"path/filepath"

	"gopkg.in/yaml.v3"

	"github.com/neko233-com/vpn233-client/internal/profile"
)

type vergeItem struct {
	UID  string `yaml:"uid"`
	Type string `yaml:"type"`
	Name string `yaml:"name"`
	URL  string `yaml:"url"`
}

type vergeProfiles struct {
	Current string      `yaml:"current"`
	Items   []vergeItem `yaml:"items"`
}

// ClashVergeProfiles is the profiles.yaml a local Clash Verge keeps its
// remote subscriptions in, or "" when there is none.
func ClashVergeProfiles() string {
	var bases []string
	if app := os.Getenv("APPDATA"); app != "" {
		bases = append(bases, app)
	}
	if home, err := os.UserHomeDir(); err == nil {
		bases = append(bases,
			filepath.Join(home, "Library", "Application Support"),
			filepath.Join(home, ".config"),
		)
	}
	dirs := []string{
		"io.github.clash-verge-rev.clash-verge-rev",
		"io.github.clash-verge-rev.clash-verge",
		"clash-verge",
	}
	for _, base := range bases {
		for _, d := range dirs {
			p := filepath.Join(base, d, "profiles.yaml")
			if st, err := os.Stat(p); err == nil && !st.IsDir() && st.Size() > 0 {
				return p
			}
		}
	}
	return ""
}

// importVergeRemote imports the remote subscriptions Clash Verge knows about
// and returns the current one (or the first that downloads with nodes). This
// is what makes a Verge migration keep the subscription URL instead of the
// frozen merged YAML.
func (a *App) importVergeRemote() (profile.Profile, error) {
	path := ClashVergeProfiles()
	if path == "" {
		return profile.Profile{}, errors.New("Clash Verge profiles.yaml not found")
	}
	body, err := os.ReadFile(path)
	if err != nil {
		return profile.Profile{}, err
	}
	var v vergeProfiles
	if err := yaml.Unmarshal(body, &v); err != nil {
		return profile.Profile{}, err
	}
	// Current first, then the rest in file order.
	order := make([]vergeItem, 0, len(v.Items))
	for _, it := range v.Items {
		if it.Type == "remote" && it.URL != "" && it.UID == v.Current {
			order = append(order, it)
		}
	}
	for _, it := range v.Items {
		if it.Type == "remote" && it.URL != "" && it.UID != v.Current {
			order = append(order, it)
		}
	}
	for _, it := range order {
		var p profile.Profile
		var found bool
		for _, existing := range a.Store.List() {
			if existing.URL == it.URL {
				p, found = existing, true
				break
			}
		}
		if found {
			p, err = a.Store.Update(p.ID)
		} else {
			p, err = a.Store.AddRemote(it.Name, it.URL)
			if err == nil {
				p, err = a.Store.Update(p.ID)
			}
		}
		if err != nil {
			continue
		}
		raw, err := os.ReadFile(p.Path)
		if err == nil && profile.HasNodes(raw) {
			_ = a.Store.Configure(p.ID, true, 12)
			return p, nil
		}
	}
	return profile.Profile{}, errors.New("Clash Verge 远程订阅没有可用节点")
}
