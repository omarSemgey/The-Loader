package gui

import (
	"image"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/omarSemgey/The-Loader/internal/wintray"
)

type windowsTray struct{ tray *wintray.Tray }

func (t windowsTray) close() { t.tray.Close() }

// The icon comes from the .ico the installer puts next to the bin folder, so the image is unused.
func newTray(_ image.Image, w *mainWindow, quit func()) trayHandle {
	iconPath := ""
	if executable, err := os.Executable(); err == nil {
		iconPath = filepath.Join(filepath.Dir(executable), "..", "the-loader.ico")
	}

	show := func() {
		onUI(func() {
			w.window.Present()
			w.urlEntry.GrabFocus()
		})
	}

	tray, err := wintray.Start(iconPath, "The Loader", show, func() { onUI(quit) })
	if err != nil {
		slog.Error("Could not create tray icon", "err", err)
		return nil
	}

	return windowsTray{tray}
}
