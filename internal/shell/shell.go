package shell

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/abazo/polyenv/internal/config"
	"github.com/abazo/polyenv/internal/downloader"
	"github.com/abazo/polyenv/internal/isolate"
)

// MergeEnv overlays local secrets (.env.local) on top of manifest env vars.
func MergeEnv(cfg *config.Config) (map[string]string, error) {
	env := make(map[string]string, len(cfg.Env)+8)
	for k, v := range cfg.Env {
		env[k] = v
	}
	local, err := config.LoadDotEnv(".env.local")
	if err != nil {
		return nil, err
	}
	for k, v := range local {
		env[k] = v
	}
	return env, nil
}

func LaunchShell(env map[string]string, isolated bool) error {
	storePath, err := downloader.GetStorePath()
	if err != nil {
		return err
	}

	shellPath := os.Getenv("SHELL")
	if shellPath == "" {
		shellPath = "/bin/bash"
	}

	var b strings.Builder
	b.WriteString("#!/bin/sh\n")
	b.WriteString("export PATH=\"" + storePath + ":$PATH\"\n")
	b.WriteString("export POLYENV_ACTIVE=1\n")
	if _, ok := env["PS1"]; !ok {
		b.WriteString("if [ -n \"$PS1\" ]; then export PS1=\"(polyenv) $PS1\"; else export PS1='(polyenv) \\u@\\h:\\w$ '; fi\n")
		b.WriteString("if [ -n \"$PROMPT\" ]; then export PROMPT=\"(polyenv) $PROMPT\"; fi\n")
	}
	for key, value := range env {
		b.WriteString(fmt.Sprintf("export %s=%q\n", key, value))
	}
	b.WriteString(fmt.Sprintf("exec %s\n", shellPath))

	scriptPath := filepath.Join(storePath, "polyenv-wrapper.sh")
	if err := os.WriteFile(scriptPath, []byte(b.String()), 0755); err != nil {
		return fmt.Errorf("failed to create wrapper script: %w", err)
	}

	argv := []string{scriptPath}
	if isolated {
		wrapped, err := isolate.Wrap(argv, storePath)
		if err != nil {
			return err
		}
		argv = wrapped
	}

	cmd := exec.Command(argv[0], argv[1:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	fmt.Printf("Launching polyenv shell. Type 'exit' to leave.\n")

	return cmd.Run()
}
