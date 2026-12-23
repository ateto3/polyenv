// Package verify checks that the local polyenv environment matches the
// manifest and the lockfile (versions, presence and SHA-256 integrity).
package verify

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/abazo/polyenv/internal/config"
	"github.com/abazo/polyenv/internal/downloader"
)

// VerifyEnvironment ensures every tool in the manifest has a matching,
// intact binary recorded in the lockfile for the current platform.
func VerifyEnvironment(cfg *config.Config, lock *config.LockFile, storePath string) error {
	platform := runtime.GOOS + "-" + runtime.GOARCH

	for name, tool := range cfg.Tools {
		if tool == nil {
			continue
		}
		spec := tool.ForPlatform(platform)

		var entry *config.LockEntry
		for i := range lock.Entries {
			if lock.Entries[i].Name == name && lock.Entries[i].Platform == platform {
				entry = &lock.Entries[i]
				break
			}
		}
		if entry == nil {
			return fmt.Errorf("tool %q (%s) has no lockfile entry for %s — run 'polyenv sync'", name, spec.Version, platform)
		}
		if entry.Version != spec.Version {
			return fmt.Errorf("tool %q version mismatch: manifest=%s lock=%s — run 'polyenv sync'", name, spec.Version, entry.Version)
		}

		binPath := filepath.Join(storePath, name+"-"+entry.Version)
		if _, err := os.Stat(binPath); err != nil {
			return fmt.Errorf("binary for %q not found in store — run 'polyenv sync'", name)
		}

		sum, err := downloader.CalculateSHA256(binPath)
		if err != nil {
			return fmt.Errorf("failed to hash %q: %w", name, err)
		}
		if sum != entry.Checksum {
			return fmt.Errorf("checksum mismatch for %q — binary may be corrupted; run 'polyenv sync'", name)
		}
	}

	return nil
}
