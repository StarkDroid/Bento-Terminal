//go:build !windows

package main

import (
	"os"
	"syscall"

	upd "github.com/StarkDroid/Bento-Terminal/internal/update"
)

func restartSelf() error {
	path := upd.LaunchPath()
	return syscall.Exec(path, append([]string{path}, os.Args[1:]...), os.Environ())
}
