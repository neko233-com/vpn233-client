package core

import (
	"io"
	"os"
	"path/filepath"
	"runtime"
)

// geoFiles are the rule databases mihomo needs before it can serve rule mode.
// When they are missing the core announces "Can't find MMDB, start download"
// and, on a blocked network, dies before the API ever listens — the app then
// looks broken on a perfectly valid config.
var geoFiles = []string{"Country.mmdb", "geosite.dat", "geoip.metadb"}

// GeoDirs lists where a bundled database may live, most specific first. The
// bare resource root is included because the installer flattens the per
// platform folder into `resources/`.
func GeoDirs(resourceDir string) []string {
	return []string{
		resourceDir,
		filepath.Join(resourceDir, "resources"),
		filepath.Join(resourceDir, "geo"),
		filepath.Join(resourceDir, "resources", "geo"),
		filepath.Join(resourceDir, runtime.GOOS+"-"+runtime.GOARCH),
		filepath.Join(resourceDir, runtime.GOOS),
	}
}

// EnsureGeo copies the bundled rule databases into the core home when it does
// not already have them. A missing source is skipped: the core keeps its own
// download fallback in that case.
func (m *Manager) EnsureGeo(resourceDir string) error {
	for _, name := range geoFiles {
		dst := filepath.Join(m.Dir, name)
		if st, err := os.Stat(dst); err == nil && !st.IsDir() && st.Size() > 0 {
			continue
		}
		src := ""
		for _, dir := range GeoDirs(resourceDir) {
			p := filepath.Join(dir, name)
			if st, err := os.Stat(p); err == nil && !st.IsDir() && st.Size() > 0 {
				src = p
				break
			}
		}
		if src == "" {
			continue
		}
		if err := os.MkdirAll(m.Dir, 0o755); err != nil {
			return err
		}
		if err := copyGeoFile(src, dst); err != nil {
			return err
		}
	}
	return nil
}

func copyGeoFile(src, dst string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	tmp := dst + ".part"
	out, err := os.OpenFile(tmp, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0o644)
	if err != nil {
		return err
	}
	if _, err := io.Copy(out, in); err != nil {
		out.Close()
		_ = os.Remove(tmp)
		return err
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(tmp)
		return err
	}
	return os.Rename(tmp, dst)
}
