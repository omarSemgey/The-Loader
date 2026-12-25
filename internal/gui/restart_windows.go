package gui

import (
	"log/slog"
	"os"
	"os/exec"

	"github.com/diamondburned/gotk4/pkg/gio/v2"
	"github.com/omarSemgey/The-Loader/internal/instance"
)

func restartApplication() {
	executable, err := os.Executable()
	if err != nil {
		return
	}

	cmd := exec.Command(executable)
	cmd.Env = append(os.Environ(), instance.RestartEnv+"=1")

	if err := cmd.Start(); err != nil {
		slog.Error("Failed to restart application", "err", err)
		return
	}

	gio.ApplicationGetDefault().Quit()
}
