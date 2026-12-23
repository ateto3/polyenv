package cmd

import (
	"fmt"
	"os"

	"github.com/abazo/polyenv/internal/config"
	"github.com/abazo/polyenv/internal/downloader"
	"github.com/abazo/polyenv/internal/shell"
	"github.com/abazo/polyenv/internal/verify"
	"github.com/spf13/cobra"
)

var isolateShell bool

var shellCmd = &cobra.Command{
	Use:   "shell",
	Short: "Launch a subshell with the polyenv environment active",
	Long:  `Launch a subshell (bash/zsh) with modified PATH and environment variables from the manifest.`,
	Run: func(cmd *cobra.Command, args []string) {
		cfg, err := config.LoadConfig("envlock.toml")
		if err != nil {
			fmt.Printf("Error loading config: %v\n", err)
			os.Exit(1)
		}

		lock, err := config.LoadLockFile("envlock.lock")
		if err != nil {
			fmt.Printf("Error loading lock file: %v\n", err)
			fmt.Printf("Run 'polyenv sync' first to download tools and generate lockfile.\n")
			os.Exit(1)
		}

		storePath, err := downloader.GetStorePath()
		if err != nil {
			fmt.Printf("Error getting store path: %v\n", err)
			os.Exit(1)
		}

		if err := verify.VerifyEnvironment(cfg, lock, storePath); err != nil {
			fmt.Printf("Environment out of sync: %v\n", err)
			os.Exit(1)
		}

		env, err := shell.MergeEnv(cfg)
		if err != nil {
			fmt.Printf("Error loading environment: %v\n", err)
			os.Exit(1)
		}

		if err := shell.LaunchShell(env, isolateShell); err != nil {
			fmt.Printf("Error launching shell: %v\n", err)
			os.Exit(1)
		}
	},
}

func init() {
	shellCmd.Flags().BoolVar(&isolateShell, "isolate", false, "launch the subshell inside Linux namespaces via bubblewrap (requires bwrap)")
	rootCmd.AddCommand(shellCmd)
}
