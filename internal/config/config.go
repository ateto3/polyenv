package config

import (
	"fmt"
	"os"
	"strings"

	"github.com/BurntSushi/toml"
)

// PlatformSpec holds per-platform overrides for a tool.
type PlatformSpec struct {
	URL         string `toml:"url"`
	SHA256      string `toml:"sha256"`
	ChecksumURL string `toml:"checksum_url"`
}

// ToolSpec describes a tool in the manifest. It can be declared either as a
// plain version string (`jq = "1.7.1"`) or as a table:
//
//	[tools.jq]
//	version = "1.7.1"
//	url = "https://example.com/jq"        # optional, overrides auto-resolution
//	sha256 = "..."                        # optional, verified after download
//	checksum_url = "https://.../sums"     # optional, upstream checksum manifest
//	package = "github.com/jqlang/jq"      # optional, OSV package name for --vulns
//	ecosystem = "Go"                      # optional, OSV ecosystem for --vulns
//
//	[tools.jq.platforms."linux-arm64"]
//	url = "..."
//	sha256 = "..."
//	checksum_url = "..."
type ToolSpec struct {
	Version     string
	URL         string
	SHA256      string
	ChecksumURL string // optional URL of an upstream sha256 manifest for the artifact
	Package     string // optional OSV package name (defaults to the tool name)
	Ecosystem   string // optional OSV ecosystem for `polyenv audit --vulns`
	Platforms   map[string]PlatformSpec
}

// UnmarshalTOML accepts either a string (version only) or a table.
func (t *ToolSpec) UnmarshalTOML(v interface{}) error {
	switch v := v.(type) {
	case string:
		t.Version = strings.TrimSpace(v)
		return nil
	case map[string]interface{}:
		if ver, ok := v["version"].(string); ok {
			t.Version = strings.TrimSpace(ver)
		}
		if u, ok := v["url"].(string); ok {
			t.URL = u
		}
		if s, ok := v["sha256"].(string); ok {
			t.SHA256 = s
		}
		if cu, ok := v["checksum_url"].(string); ok {
			t.ChecksumURL = cu
		}
		if p, ok := v["package"].(string); ok {
			t.Package = strings.TrimSpace(p)
		}
		if e, ok := v["ecosystem"].(string); ok {
			t.Ecosystem = strings.TrimSpace(e)
		}
		if plats, ok := v["platforms"].(map[string]interface{}); ok {
			t.Platforms = make(map[string]PlatformSpec, len(plats))
			for p, pv := range plats {
				pm, ok := pv.(map[string]interface{})
				if !ok {
					return fmt.Errorf("invalid platform spec for %q", p)
				}
				var ps PlatformSpec
				if u, ok := pm["url"].(string); ok {
					ps.URL = u
				}
				if s, ok := pm["sha256"].(string); ok {
					ps.SHA256 = s
				}
				if cu, ok := pm["checksum_url"].(string); ok {
					ps.ChecksumURL = cu
				}
				t.Platforms[p] = ps
			}
		}
		return nil
	default:
		return fmt.Errorf("invalid tool spec of type %T", v)
	}
}

// ResolvedSpec is the effective configuration for one platform.
type ResolvedSpec struct {
	Version     string
	URL         string
	SHA256      string
	ChecksumURL string
}

// ForPlatform merges the base spec with the platform-specific overrides.
func (t *ToolSpec) ForPlatform(platform string) ResolvedSpec {
	spec := ResolvedSpec{Version: t.Version, URL: t.URL, SHA256: t.SHA256, ChecksumURL: t.ChecksumURL}
	if p, ok := t.Platforms[platform]; ok {
		if p.URL != "" {
			spec.URL = p.URL
		}
		if p.SHA256 != "" {
			spec.SHA256 = p.SHA256
		}
		if p.ChecksumURL != "" {
			spec.ChecksumURL = p.ChecksumURL
		}
	}
	return spec
}

type Config struct {
	Env   map[string]string    `toml:"env"`
	Tools map[string]*ToolSpec `toml:"tools"`
}

type LockEntry struct {
	Name     string `toml:"name"`
	Version  string `toml:"version"`
	URL      string `toml:"url"`
	Checksum string `toml:"checksum"`
	Platform string `toml:"platform"`
}

type LockFile struct {
	Entries []LockEntry `toml:"entries"`
}

// Upsert adds or replaces the lock entry for a (name, platform) pair,
// allowing lockfiles to accumulate entries across machines/architectures.
func (l *LockFile) Upsert(e LockEntry) {
	for i := range l.Entries {
		if l.Entries[i].Name == e.Name && l.Entries[i].Platform == e.Platform {
			l.Entries[i] = e
			return
		}
	}
	l.Entries = append(l.Entries, e)
}

// RemovePlatform drops all entries for a platform (used before re-syncing).
func (l *LockFile) RemovePlatform(platform string) {
	out := l.Entries[:0]
	for _, e := range l.Entries {
		if e.Platform != platform {
			out = append(out, e)
		}
	}
	l.Entries = out
}

func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	var cfg Config
	if err := toml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse TOML: %w", err)
	}

	return &cfg, nil
}

func LoadLockFile(path string) (*LockFile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("failed to read lock file: %w", err)
	}

	var lock LockFile
	if err := toml.Unmarshal(data, &lock); err != nil {
		return nil, fmt.Errorf("failed to parse lock file: %w", err)
	}

	return &lock, nil
}

func SaveLockFile(path string, lock *LockFile) error {
	data, err := toml.Marshal(lock)
	if err != nil {
		return fmt.Errorf("failed to marshal lock file: %w", err)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return fmt.Errorf("failed to write lock file: %w", err)
	}

	return nil
}

// LoadDotEnv parses a .env-style file (KEY=VALUE lines, '#' comments,
// optional 'export ' prefix and optional quotes). Missing files are not
// an error. Later keys override earlier ones.
func LoadDotEnv(path string) (map[string]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to read env file: %w", err)
	}

	env := make(map[string]string)
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		line = strings.TrimPrefix(line, "export ")
		idx := strings.Index(line, "=")
		if idx <= 0 {
			continue
		}
		key := strings.TrimSpace(line[:idx])
		value := strings.TrimSpace(line[idx+1:])
		value = strings.Trim(value, `"'`)
		if key != "" {
			env[key] = value
		}
	}
	return env, nil
}
