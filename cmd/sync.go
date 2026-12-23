package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/abazo/polyenv/internal/config"
	"github.com/abazo/polyenv/internal/downloader"
	"github.com/spf13/cobra"
)

var syncCmd = &cobra.Command{
	Use:   "sync",
	Short: "Download tools and generate lockfile",
	Long:  `Download all tools defined in envlock.toml, verify their checksums, and generate envlock.lock.`,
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
		lockFile := &config.LockFile{}

		for name, version := range cfg.Tools {
			fmt.Printf("Processing %s@%s...\n", name, version)

			url, err := downloader.GetToolURL(name, version)
			if err != nil {
				fmt.Printf("  Error: %v\n", err)
				continue
			}

			binName := name + "-" + version
			destPath := filepath.Join(storePath, binName)
			namePath := filepath.Join(storePath, name)

			if _, err := os.Stat(destPath); err == nil {
				fmt.Printf("  Already downloaded\n")
			} else {
				fmt.Printf("  Downloading from %s\n", url)
				if err := downloader.DownloadFile(url, destPath); err != nil {
					fmt.Printf("  Error downloading: %v\n", err)
					continue
				}
			}

			checksum, err := downloader.CalculateSHA256(destPath)
			if err != nil {
				fmt.Printf("  Error calculating checksum: %v\n", err)
				continue
			}

			if err := os.Chmod(destPath, 0755); err != nil {
				fmt.Printf("  Warning: could not set executable permission: %v\n", err)
			}

			if err := os.RemoveAll(namePath); err != nil {
				fmt.Printf("  Warning: could not remove old symlink: %v\n", err)
			}

			if err := os.Symlink(destPath, namePath); err != nil {
				fmt.Printf("  Warning: could not create symlink: %v\n", err)
			}

			lockFile.Entries = append(lockFile.Entries, config.LockEntry{
				Name:     name,
				Version:  version,
				URL:      url,
				Checksum: checksum,
				Platform: platform,
			})

			fmt.Printf("  Checksum: %s\n", checksum)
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
