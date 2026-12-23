// Package isolate wraps commands in Linux namespaces using bubblewrap
// (bwrap), so the polyenv environment runs with private mount, PID, IPC,
// UTS and user namespaces, a private /tmp, and a sandboxed HOME pointing
// to a scratch directory inside the polyenv store.
//
// Namespace isolation is optional: it only activates when the user passes
// --isolate and bwrap is installed. It complements (not replaces) PATH
// isolation, which remains the primary mechanism keeping the environment
// self-contained.
package isolate

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
)

// Available reports whether bubblewrap is installed and runnable.
func Available() bool {
	_, err := exec.LookPath("bwrap")
	return err == nil
}

// ScratchDir returns the writable HOME used inside the sandbox. It lives
// inside the store so it persists across runs but stays out of the host
// home directory.
func ScratchDir(storePath string) string {
	return filepath.Join(storePath, ".home")
}

// Wrap returns argv prefixed with a bwrap invocation that runs the command
// inside fresh namespaces. The host filesystem is mounted read-only;
// storePath stays writable and becomes the sandbox HOME, so credentials
// and dotfiles in the real home directory are not exposed through $HOME.
func Wrap(argv []string, storePath string) ([]string, error) {
	if len(argv) == 0 {
		return nil, fmt.Errorf("no command to isolate")
	}
	if !Available() {
		return nil, fmt.Errorf("namespace isolation requires bubblewrap (bwrap); install it and retry, or drop --isolate")
	}

	scratch := ScratchDir(storePath)
	if err := os.MkdirAll(scratch, 0700); err != nil {
		return nil, fmt.Errorf("failed to create sandbox home: %w", err)
	}

	args := []string{
		"--unshare-all",       // user, ipc, pid, uts namespaces (net re-shared below)
		"--share-net",         // keep network access for downloads/API calls
		"--die-with-parent",   // kill the sandbox if polyenv exits
		"--new-session",       // detach from the controlling terminal's session
		"--ro-bind", "/", "/", // host filesystem read-only inside the sandbox
		"--dev", "/dev", // minimal /dev (null, zero, random...)
		"--proc", "/proc", // fresh /proc for the new PID namespace
		"--tmpfs", "/tmp", // private temporary directory
		"--bind", storePath, storePath, // polyenv store stays writable
		"--setenv", "HOME", scratch,
		"--setenv", "POLYENV_ISOLATED", "1",
		"--",
	}
	args = append(args, argv...)
	return append([]string{"bwrap"}, args...), nil
}
