package cmd

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/abazo/polyenv/internal/config"
	"github.com/abazo/polyenv/internal/downloader"
	"github.com/abazo/polyenv/internal/isolate"
	"github.com/abazo/polyenv/internal/shell"
	"github.com/abazo/polyenv/internal/verify"
	"github.com/spf13/cobra"
)

var isolateRun bool

var runCmd = &cobra.Command{
	Use:   "run -- <command>",
	Short: "Run a command within the polyenv environment",
	Long:  `Run a single command within the polyenv environment without launching an interactive shell.`,
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) == 0 {
			fmt.Printf("Error: no command specified\n")
			fmt.Printf("Usage: polyenv run -- <command> [args...]\n")
			os.Exit(1)
		}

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

		envMap, err := shell.MergeEnv(cfg)
		if err != nil {
			fmt.Printf("Error loading environment: %v\n", err)
			os.Exit(1)
		}

		env := os.Environ()
		env = append(env, fmt.Sprintf("PATH=%s:%s", storePath, os.Getenv("PATH")))
		env = append(env, "POLYENV_ACTIVE=1")
		for key, value := range envMap {
			env = append(env, fmt.Sprintf("%s=%s", key, value))
		}

		cmdPath := args[0]
		binPath := filepath.Join(storePath, args[0])
		if _, err := os.Stat(binPath); err == nil {
			cmdPath = binPath
		}

		argv := append([]string{cmdPath}, args[1:]...)
		if isolateRun {
			wrapped, err := isolate.Wrap(argv, storePath)
			if err != nil {
				fmt.Printf("Error enabling isolation: %v\n", err)
				os.Exit(1)
			}
			argv = wrapped
		}

		execCmd := exec.Command(argv[0], argv[1:]...)
		execCmd.Stdin = os.Stdin
		execCmd.Stdout = os.Stdout
		execCmd.Stderr = os.Stderr
		execCmd.Env = env

		if err := execCmd.Run(); err != nil {
			fmt.Printf("Error running command: %v\n", err)
			os.Exit(1)
		}
	},
}

func init() {
	runCmd.Flags().BoolVar(&isolateRun, "isolate", false, "run inside Linux namespaces via bubblewrap (requires bwrap)")
	rootCmd.AddCommand(runCmd)
}
