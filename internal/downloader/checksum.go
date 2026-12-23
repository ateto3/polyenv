package downloader

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"path"
	"sort"
	"strings"
	"time"
)

// checksumEntry pairs a SHA-256 hex digest with the artifact filename it
// covers. Entries parsed from bare-hash manifests have an empty filename.
type checksumEntry struct {
	hash     string
	filename string
}

// parseChecksumFile extracts SHA-256 entries from a checksum manifest.
// Supported formats:
//
//	<hash>  <filename>   (sha256sum / SHASUMS256 style)
//	<hash> *<filename>   (binary-mode marker)
//	<hash>               (bare digest, e.g. kubectl.sha256 sidecars)
func parseChecksumFile(body []byte) []checksumEntry {
	var entries []checksumEntry
	for _, line := range strings.Split(string(body), "\n") {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		fields := strings.Fields(line)
		hash := strings.TrimPrefix(fields[0], "*")
		if !isSHA256Hex(hash) {
			continue
		}
		// The filename is whatever follows the hash on the same line.
		filename := strings.TrimSpace(strings.TrimPrefix(line, fields[0]))
		filename = strings.TrimPrefix(filename, "*")
		filename = strings.TrimSpace(filename)
		entries = append(entries, checksumEntry{hash: hash, filename: filename})
	}
	return entries
}

func isSHA256Hex(s string) bool {
	if len(s) != 64 {
		return false
	}
	for _, c := range s {
		if (c < '0' || c > '9') && (c < 'a' || c > 'f') && (c < 'A' || c > 'F') {
			return false
		}
	}
	return true
}

// artifactName returns the basename of the artifact a download URL points
// to (e.g. "terraform_1.9.0_linux_amd64.zip").
func artifactName(rawURL string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return ""
	}
	return path.Base(u.Path)
}

// scoreFilename rates how well a checksum-manifest filename matches the
// artifact we downloaded, based on shared significant tokens.
func scoreFilename(candidate, artifact string) int {
	cand := strings.ToLower(candidate)
	art := strings.ToLower(artifact)
	score := 0
	for _, tok := range strings.FieldsFunc(art, func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9')
	}) {
		if len(tok) < 2 || isAllDigits(tok) {
			continue
		}
		if strings.Contains(cand, tok) {
			score++
		}
	}
	return score
}

func isAllDigits(s string) bool {
	for _, c := range s {
		if c < '0' || c > '9' {
			return false
		}
	}
	return len(s) > 0
}

// selectChecksum picks the digest covering artifactName. An exact filename
// match wins; otherwise the best-scoring filename is used, and bare-hash
// manifests (single unnamed entry) are accepted as-is.
func selectChecksum(entries []checksumEntry, name string) (string, error) {
	for _, e := range entries {
		if e.filename != "" && e.filename == name {
			return e.hash, nil
		}
	}

	type scored struct {
		hash  string
		file  string
		score int
	}
	var best []scored
	bestScore := 0
	for _, e := range entries {
		if e.filename == "" {
			continue
		}
		s := scoreFilename(e.filename, name)
		if s > bestScore {
			bestScore = s
			best = []scored{{hash: e.hash, file: e.filename, score: s}}
		} else if s == bestScore && s > 0 {
			best = append(best, scored{hash: e.hash, file: e.filename, score: s})
		}
	}
	if bestScore > 0 {
		// Deterministic tie-break; identical scores are acceptable only if
		// they agree on the same digest.
		sort.Slice(best, func(i, j int) bool { return best[i].file < best[j].file })
		for _, b := range best {
			if b.hash == best[0].hash {
				return b.hash, nil
			}
		}
		return "", fmt.Errorf("ambiguous checksum entries for %q", name)
	}

	unnamed := 0
	for _, e := range entries {
		if e.filename == "" {
			unnamed++
		}
	}
	if unnamed == 1 && len(entries) == 1 {
		return entries[0].hash, nil
	}
	return "", fmt.Errorf("no checksum entry found for %q in manifest", name)
}

// VerifyArtifactChecksum fetches the sha256 manifest at checksumURL and
// verifies that the file at filePath matches the digest published for
// artifactName (typically the basename of the download URL).
func VerifyArtifactChecksum(checksumURL, filePath, name string) error {
	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Get(checksumURL)
	if err != nil {
		return fmt.Errorf("failed to fetch checksum manifest: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("checksum manifest request failed: %s", resp.Status)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return fmt.Errorf("failed to read checksum manifest: %w", err)
	}

	entries := parseChecksumFile(body)
	if len(entries) == 0 {
		return fmt.Errorf("checksum manifest contains no sha256 entries")
	}

	expected, err := selectChecksum(entries, name)
	if err != nil {
		return err
	}

	actual, err := CalculateSHA256(filePath)
	if err != nil {
		return err
	}
	if actual != expected {
		return fmt.Errorf("upstream checksum mismatch for %s: manifest=%s downloaded=%s", name, expected, actual)
	}
	return nil
}
