//go:build !windows

package gui

import (
	"log/slog"
	"os"
	"syscall"
)

func restartApplication() {
	executable, err := os.Executable()
	if err != nil {
		return
	}

	args := append([]string{executable}, os.Args[1:]...)

	if err := syscall.Exec(executable, args, os.Environ()); err != nil {
		slog.Error("Failed to restart application", "err", err)
	}
}
