//go:build windows

package main

import (
	"os"
	"os/exec"

	upd "github.com/StarkDroid/Bento-Terminal/internal/update"
)

func restartSelf() error {
	cmd := exec.Command(upd.LaunchPath(), os.Args[1:]...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Start()
}
