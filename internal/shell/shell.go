package shell

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/abazo/polyenv/internal/config"
)

const StoreDir = ".polyenv/store"

func GetStorePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("failed to get home directory: %w", err)
	}
	return filepath.Join(home, StoreDir), nil
}

func LaunchShell(cfg *config.Config, lock *config.LockFile) error {
	storePath, err := GetStorePath()
	if err != nil {
		return err
	}

	pathEntries := []string{storePath}

	shellPath := os.Getenv("SHELL")
	if shellPath == "" {
		shellPath = "/bin/bash"
	}

	scriptPath := filepath.Join(storePath, "polyenv-wrapper.sh")
	scriptContent := `#!/bin/bash
export PATH="` + strings.Join(pathEntries, ":") + `:$PATH"
export POLYENV_ACTIVE=1
`
	for key, value := range cfg.Env {
		scriptContent += fmt.Sprintf("export %s=%q\n", key, value)
	}
	scriptContent += fmt.Sprintf("exec %s -i\n", shellPath)

	if err := os.WriteFile(scriptPath, []byte(scriptContent), 0755); err != nil {
		return fmt.Errorf("failed to create wrapper script: %w", err)
	}

	cmd := exec.Command(scriptPath)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	fmt.Printf("Launching polyenv shell. Type 'exit' to leave.\n")

	return cmd.Run()
}
