// Package audit verifies the integrity of the local polyenv store and,
// optionally, checks tools against the OSV vulnerability database.
package audit

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/abazo/polyenv/internal/config"
	"github.com/abazo/polyenv/internal/downloader"
)

// Report describes the audit result for a single tool.
type Report struct {
	Name    string
	Version string
	Status  string // "ok", "missing", "mismatch", "error"
	Detail  string
}

// Integrity checks every tool in the manifest against the lockfile and
// the on-disk binary (existence + SHA-256), without requiring the whole
// environment to be in sync.
func Integrity(cfg *config.Config, lock *config.LockFile, storePath string) []Report {
	platform := runtime.GOOS + "-" + runtime.GOARCH
	reports := make([]Report, 0, len(cfg.Tools))

	for name, tool := range cfg.Tools {
		if tool == nil {
			continue
		}
		spec := tool.ForPlatform(platform)
		rep := Report{Name: name, Version: spec.Version}

		var entry *config.LockEntry
		for i := range lock.Entries {
			if lock.Entries[i].Name == name && lock.Entries[i].Platform == platform {
				entry = &lock.Entries[i]
				break
			}
		}
		if entry == nil {
			rep.Status = "missing"
			rep.Detail = "no lockfile entry for " + platform
			reports = append(reports, rep)
			continue
		}
		if entry.Version != spec.Version {
			rep.Status = "mismatch"
			rep.Detail = fmt.Sprintf("manifest=%s lock=%s", spec.Version, entry.Version)
			reports = append(reports, rep)
			continue
		}

		binPath := filepath.Join(storePath, name+"-"+entry.Version)
		if _, err := os.Stat(binPath); err != nil {
			rep.Status = "missing"
			rep.Detail = "binary not found in store"
			reports = append(reports, rep)
			continue
		}

		sum, err := downloader.CalculateSHA256(binPath)
		if err != nil {
			rep.Status = "error"
			rep.Detail = err.Error()
			reports = append(reports, rep)
			continue
		}
		if sum != entry.Checksum {
			rep.Status = "mismatch"
			rep.Detail = "SHA-256 differs from lockfile — binary may be altered"
			reports = append(reports, rep)
			continue
		}

		rep.Status = "ok"
		rep.Detail = "SHA-256 verified"
		reports = append(reports, rep)
	}
	return reports
}

// Vuln is a single advisory affecting a tool.
type Vuln struct {
	ID      string   `json:"id"`
	Summary string   `json:"summary"`
	Aliases []string `json:"aliases"`
}

// osvResponse is the subset of the OSV API response we care about.
type osvResponse struct {
	Vulns []struct {
		ID      string   `json:"id"`
		Summary string   `json:"summary"`
		Aliases []string `json:"aliases"`
	} `json:"vulns"`
}

// CheckVulnerabilities queries the OSV.dev API for known vulnerabilities
// affecting name@version in the given ecosystem (e.g. "Go", "npm", "PyPI").
func CheckVulnerabilities(name, version, ecosystem string) ([]Vuln, error) {
	payload, err := json.Marshal(map[string]interface{}{
		"package": map[string]string{
			"name":      name,
			"ecosystem": ecosystem,
		},
		"version": version,
	})
	if err != nil {
		return nil, err
	}

	client := &http.Client{Timeout: 15 * time.Second}
	resp, err := client.Post("https://api.osv.dev/v1/query", "application/json", bytes.NewReader(payload))
	if err != nil {
		return nil, fmt.Errorf("OSV query failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("OSV query failed: %s: %s", resp.Status, string(body))
	}

	var parsed osvResponse
	if err := json.NewDecoder(resp.Body).Decode(&parsed); err != nil {
		return nil, fmt.Errorf("failed to parse OSV response: %w", err)
	}

	vulns := make([]Vuln, 0, len(parsed.Vulns))
	for _, v := range parsed.Vulns {
		vulns = append(vulns, Vuln{ID: v.ID, Summary: v.Summary, Aliases: v.Aliases})
	}
	return vulns, nil
}
