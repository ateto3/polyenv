package cmd

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"

	"github.com/abazo/polyenv/internal/catalog"
	"github.com/abazo/polyenv/internal/config"
	"github.com/abazo/polyenv/internal/downloader"
	"github.com/spf13/cobra"
)

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Download tools and generate lockfile",
	Long: `Download all tools defined in envlock.toml for the current platform,
verify their checksums, and update envlock.lock. Entries for other
platforms already present in the lockfile are preserved.`,
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.LoadConfig("envlock.toml")
		if err != nil {
			fmt.Printf("Error loading config: %v\n", err)
			os.Exit(1)
		}

		storePath, err := downloader.EnsureStoreDir()
		if err != nil {
			fmt.Printf("Error creating store directory: %v\n", err)
			os.Exit(1)
		}

		platform := runtime.GOOS + "-" + runtime.GOARCH

		// Load existing lockfile so entries for other platforms are preserved.
		lockFile, err := config.LoadLockFile("envlock.lock")
		if err != nil {
			var pathErr *fs.PathError
			if errors.As(err, &pathErr) && errors.Is(pathErr.Err, fs.ErrNotExist) {
				lockFile = &config.LockFile{}
			} else {
				fmt.Printf("Error loading lock file: %v\n", err)
				os.Exit(1)
			}
		}
		// Snapshot the checksums recorded for this platform before they are
		// dropped: they are the reference to detect corrupted cached binaries
		// when the manifest does not pin an explicit sha256.
		prevEntries := make(map[string]config.LockEntry, len(lockFile.Entries))
		for _, e := range lockFile.Entries {
			if e.Platform == platform {
				prevEntries[e.Name] = e
			}
		}
		lockFile.RemovePlatform(platform)

		failed := false
		for name, tool := range cfg.Tools {
			if tool == nil {
				continue
			}
			spec := tool.ForPlatform(platform)
			fmt.Printf("Processing %s@%s (%s)...\n", name, spec.Version, platform)

			if spec.Version == "" {
				fmt.Printf("  Error: no version specified\n")
				failed = true
				continue
			}

			url := spec.URL
			checksumURL := spec.ChecksumURL
			urlFromCatalog := false
			if url == "" && catalog.Has(name) {
				var err error
				url, err = catalog.Resolve(name, spec.Version, platform)
				if err != nil {
					fmt.Printf("  Error: %v\n", err)
					failed = true
					continue
				}
				urlFromCatalog = true
			}
			if checksumURL == "" && urlFromCatalog {
				checksumURL = catalog.ChecksumURL(name, spec.Version, platform)
			}
			if url == "" {
				var err error
				url, err = downloader.GetToolURL(name, spec.Version, platform)
				if err != nil {
					fmt.Printf("  Error: %v (declare 'url' in envlock.toml or use a catalog tool)\n", err)
					failed = true
					continue
				}
			}

			destPath := filepath.Join(storePath, name+"-"+spec.Version)

			// Reuse the cached binary only if it still matches the expected
			// checksum: the manifest pin if present, otherwise the checksum
			// recorded in the previous lockfile for this platform.
			expectedSum := spec.SHA256
			if expectedSum == "" {
				if prev, ok := prevEntries[name]; ok && prev.Version == spec.Version {
					expectedSum = prev.Checksum
				}
			}
			cached := false
			if _, err := os.Stat(destPath); err == nil {
				if sum, err := downloader.CalculateSHA256(destPath); err == nil &&
					(expectedSum == "" || sum == expectedSum) {
					cached = true
				} else {
					os.Remove(destPath)
				}
			}

			if cached {
				fmt.Printf("  Already downloaded\n")
			} else {
				fmt.Printf("  Downloading from %s\n", url)
				if checksumURL != "" {
					fmt.Printf("  Verifying upstream checksum (%s)\n", checksumURL)
				}
				if err := downloader.DownloadFileVerified(url, destPath, name, checksumURL); err != nil {
					fmt.Printf("  Error downloading: %v\n", err)
					failed = true
					continue
				}
			}

			if err := os.Chmod(destPath, 0755); err != nil {
				fmt.Printf("  Warning: could not set executable permission: %v\n", err)
			}

			// Expose the tool under its plain name so PATH resolution works.
			linkPath := filepath.Join(storePath, name)
			os.Remove(linkPath)
			if err := os.Symlink(filepath.Base(destPath), linkPath); err != nil {
				fmt.Printf("  Warning: could not create %s symlink: %v\n", name, err)
			}

			checksum, err := downloader.CalculateSHA256(destPath)
			if err != nil {
				fmt.Printf("  Error calculating checksum: %v\n", err)
				failed = true
				continue
			}

			if spec.SHA256 != "" && checksum != spec.SHA256 {
				fmt.Printf("  Error: checksum mismatch — expected %s, got %s\n", spec.SHA256, checksum)
				failed = true
				continue
			}

			lockFile.Upsert(config.LockEntry{
				Name:     name,
				Version:  spec.Version,
				URL:      url,
				Checksum: checksum,
				Platform: platform,
			})

			fmt.Printf("  Checksum: %s\n", checksum)
		}

		if failed {
			os.Exit(1)
		}

		if err := config.SaveLockFile("envlock.lock", lockFile); err != nil {
			fmt.Printf("Error saving lock file: %v\n", err)
			os.Exit(1)
		}

		fmt.Printf("\nSync complete. Lockfile saved to envlock.lock\n")
	},
}

func init() {
	rootCmd.AddCommand(syncCmd)
}
