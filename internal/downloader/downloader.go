package downloader

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

const StoreDir = ".polyenv/store"

func GetStorePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}
	return filepath.Join(home, StoreDir), nil
}

func EnsureStoreDir() (string, error) {
	storePath, err := GetStorePath()
	if err != nil {
		return "", err
	}

	if err := os.MkdirAll(storePath, 0755); err != nil {
		return "", fmt.Errorf("failed to create store directory: %w", err)
	}

	return storePath, nil
}

// CurrentPlatform returns the polyenv platform identifier (e.g. "linux-amd64").
func CurrentPlatform() string {
	return runtime.GOOS + "-" + runtime.GOARCH
}

// GetToolURL resolves the download URL for a known tool on the given platform.
// Returns an error for unknown tools or unsupported platforms.
func GetToolURL(name, version, platform string) (string, error) {
	switch name {
	case "terraform":
		switch platform {
		case "linux-amd64":
			return fmt.Sprintf("https://releases.hashicorp.com/terraform/%s/terraform_%s_linux_amd64.zip", version, version), nil
		case "linux-arm64":
			return fmt.Sprintf("https://releases.hashicorp.com/terraform/%s/terraform_%s_linux_arm64.zip", version, version), nil
		case "darwin-amd64":
			return fmt.Sprintf("https://releases.hashicorp.com/terraform/%s/terraform_%s_darwin_amd64.zip", version, version), nil
		case "darwin-arm64":
			return fmt.Sprintf("https://releases.hashicorp.com/terraform/%s/terraform_%s_darwin_arm64.zip", version, version), nil
		}
	case "jq":
		switch platform {
		case "linux-amd64":
			return fmt.Sprintf("https://github.com/jqlang/jq/releases/download/jq-%s/jq-linux-amd64", version), nil
		case "linux-arm64":
			return fmt.Sprintf("https://github.com/jqlang/jq/releases/download/jq-%s/jq-linux-arm64", version), nil
		case "darwin-amd64":
			return fmt.Sprintf("https://github.com/jqlang/jq/releases/download/jq-%s/jq-macos-amd64", version), nil
		case "darwin-arm64":
			return fmt.Sprintf("https://github.com/jqlang/jq/releases/download/jq-%s/jq-macos-arm64", version), nil
		}
	}

	return "", fmt.Errorf("unsupported tool or platform: %s on %s", name, platform)
}

func DownloadFile(url, destPath, binName string) error {
	return downloadFile(url, destPath, binName, "")
}

// DownloadFileVerified is like DownloadFile but additionally verifies the
// downloaded artifact against the upstream checksum manifest at
// checksumURL (a sha256sum-style file) before extracting or installing it.
// Pass "" as checksumURL to skip upstream verification.
func DownloadFileVerified(url, destPath, binName, checksumURL string) error {
	return downloadFile(url, destPath, binName, checksumURL)
}

func downloadFile(url, destPath, binName, checksumURL string) error {
	resp, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("failed to download: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("download failed with status: %s", resp.Status)
	}

	if err := os.MkdirAll(filepath.Dir(destPath), 0755); err != nil {
		return fmt.Errorf("failed to create directory: %w", err)
	}

	tempPath := destPath + ".tmp"
	out, err := os.Create(tempPath)
	if err != nil {
		return fmt.Errorf("failed to create file: %w", err)
	}
	defer out.Close()

	if _, err := io.Copy(out, resp.Body); err != nil {
		return fmt.Errorf("failed to write file: %w", err)
	}
	out.Close()

	if checksumURL != "" {
		name := artifactName(url)
		if name == "" {
			name = binName
		}
		if err := VerifyArtifactChecksum(checksumURL, tempPath, name); err != nil {
			os.Remove(tempPath)
			return fmt.Errorf("upstream checksum verification failed: %w", err)
		}
	}

	switch {
	case strings.HasSuffix(url, ".zip"):
		if err := unzipFile(tempPath, destPath, binName); err != nil {
			os.Remove(tempPath)
			return fmt.Errorf("failed to unzip: %w", err)
		}
		os.Remove(tempPath)
	case strings.HasSuffix(url, ".tar.gz"):
		if err := untarGzFile(tempPath, destPath, binName); err != nil {
			os.Remove(tempPath)
			return fmt.Errorf("failed to untar: %w", err)
		}
		os.Remove(tempPath)
	default:
		if err := os.Rename(tempPath, destPath); err != nil {
			return fmt.Errorf("failed to rename file: %w", err)
		}
	}

	return nil
}

// untarGzFile extracts the executable matching binName from a .tar.gz
// archive into destPath. Archives may bundle binaries for several
// platforms (e.g. Helm); the entry whose path best matches the current
// GOOS/GOARCH is preferred.
func untarGzFile(archivePath, destPath, binName string) error {
	match, err := findTarEntry(archivePath, binName)
	if err != nil {
		return err
	}
	if match == "" {
		return fmt.Errorf("no executable found in archive")
	}
	return extractTarEntry(archivePath, match, destPath)
}

func openTarGz(archivePath string) (*tar.Reader, *os.File, error) {
	f, err := os.Open(archivePath)
	if err != nil {
		return nil, nil, err
	}
	gz, err := gzip.NewReader(f)
	if err != nil {
		f.Close()
		return nil, nil, err
	}
	return tar.NewReader(gz), f, nil
}

func findTarEntry(archivePath, binName string) (string, error) {
	tr, f, err := openTarGz(archivePath)
	if err != nil {
		return "", err
	}
	defer f.Close()

	var first, best string
	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			break
		}
		if err != nil {
			return "", err
		}
		if hdr.Typeflag != tar.TypeReg || filepath.Base(hdr.Name) != binName {
			continue
		}
		if first == "" {
			first = hdr.Name
		}
		if scoreTarPath(hdr.Name) > scoreTarPath(best) {
			best = hdr.Name
		}
	}
	if best != "" {
		return best, nil
	}
	return first, nil
}

// scoreTarPath rates how well a path matches the current platform.
func scoreTarPath(name string) int {
	score := 0
	lower := strings.ToLower(name)
	if strings.Contains(lower, runtime.GOOS) {
		score += 2
	}
	if strings.Contains(lower, runtime.GOARCH) {
		score += 2
	}
	// Common release naming variants.
	archAliases := map[string]string{
		"amd64": "x86_64", "arm64": "aarch64",
	}
	if alias := archAliases[runtime.GOARCH]; alias != "" && strings.Contains(lower, alias) {
		score += 1
	}
	return score
}

func extractTarEntry(archivePath, entryName, destPath string) error {
	tr, f, err := openTarGz(archivePath)
	if err != nil {
		return err
	}
	defer f.Close()

	for {
		hdr, err := tr.Next()
		if err == io.EOF {
			return fmt.Errorf("entry %q not found in archive", entryName)
		}
		if err != nil {
			return err
		}
		if hdr.Name != entryName {
			continue
		}

		out, err := os.Create(destPath)
		if err != nil {
			return err
		}
		if _, err := io.Copy(out, tr); err != nil {
			out.Close()
			return err
		}
		return out.Close()
	}
}

func unzipFile(zipPath, destPath, binName string) error {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer r.Close()

	var candidates []*zip.File
	for _, f := range r.File {
		if f.FileInfo().IsDir() {
			continue
		}
		if filepath.Base(f.Name) == binName {
			candidates = append(candidates, f)
		}
	}
	if len(candidates) == 0 {
		return fmt.Errorf("no executable found in zip")
	}

	// Prefer the entry whose path best matches the current platform, like
	// untarGzFile does for tarballs bundling several architectures.
	best := candidates[0]
	for _, f := range candidates[1:] {
		if scoreTarPath(f.Name) > scoreTarPath(best.Name) {
			best = f
		}
	}

	rc, err := best.Open()
	if err != nil {
		return err
	}
	defer rc.Close()

	out, err := os.Create(destPath)
	if err != nil {
		return err
	}

	if _, err := io.Copy(out, rc); err != nil {
		out.Close()
		return err
	}
	return out.Close()
}

func CalculateSHA256(path string) (string, error) {
	file, err := os.Open(path)
	if err != nil {
		return "", fmt.Errorf("failed to open file: %w", err)
	}
	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", fmt.Errorf("failed to calculate hash: %w", err)
	}

	return hex.EncodeToString(hash.Sum(nil)), nil
}

func VerifyChecksum(path, expectedChecksum string) error {
	actualChecksum, err := CalculateSHA256(path)
	if err != nil {
		return err
	}

	if actualChecksum != expectedChecksum {
		return fmt.Errorf("checksum mismatch: expected %s, got %s", expectedChecksum, actualChecksum)
	}

	return nil
}
