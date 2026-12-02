//go:build !windows

package main

import (
	"os"
	"syscall"

	upd "github.com/StarkDroid/Bento-Terminal/internal/update"
)

// restartSelf replaces this process with the binary on disk. It runs after the
// TUI has restored the terminal, so the replacement starts on a clean screen.
func restartSelf() error {
	path := upd.LaunchPath()
	return syscall.Exec(path, append([]string{path}, os.Args[1:]...), os.Environ())
}
