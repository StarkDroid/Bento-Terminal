//go:build windows

package main

import (
	"os"
	"os/exec"

	upd "github.com/StarkDroid/Bento-Terminal/internal/update"
)

// restartSelf starts the binary on disk in this console and lets the parent
// exit. It runs after the TUI has restored the terminal.
func restartSelf() error {
	cmd := exec.Command(upd.LaunchPath(), os.Args[1:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Start()
}
