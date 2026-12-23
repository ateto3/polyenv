package cmd

import (
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "polyenv",
	Short: "Polyglot environment manager for reproducible development",
	Long: `polyenv is a CLI tool for managing polyglot, reproducible environments.
Think of it as a Python venv, but capable of isolating scripts, binaries,
and environment variables in a single manifest without Docker.`,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		os.Exit(1)
	}
}
