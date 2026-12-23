package downloader

import (
	"archive/zip"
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

	if strings.HasSuffix(url, ".zip") {
		if err := unzipFile(tempPath, destPath, binName); err != nil {
			os.Remove(tempPath)
			return fmt.Errorf("failed to unzip: %w", err)
		}
		os.Remove(tempPath)
	} else {
		if err := os.Rename(tempPath, destPath); err != nil {
			return fmt.Errorf("failed to rename file: %w", err)
		}
	}

	return nil
}

func unzipFile(zipPath, destPath, binName string) error {
	r, err := zip.OpenReader(zipPath)
	if err != nil {
		return err
	}
	defer r.Close()

	for _, f := range r.File {
		if f.FileInfo().IsDir() {
			continue
		}

		if filepath.Base(f.Name) != binName {
			continue
		}

		rc, err := f.Open()
		if err != nil {
			return err
		}

		out, err := os.Create(destPath)
		if err != nil {
			rc.Close()
			return err
		}

		if _, err := io.Copy(out, rc); err != nil {
			rc.Close()
			out.Close()
			return err
		}

		rc.Close()
		out.Close()

		return nil
	}

	return fmt.Errorf("no executable found in zip")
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
