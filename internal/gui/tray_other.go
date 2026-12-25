//go:build !windows

package gui

import (
	"image"
	"log/slog"
	"runtime"

	"deedles.dev/tray"
	"github.com/diamondburned/gotk4/pkg/core/glib"
)

type linuxTray struct{ item *tray.Item }

func (t linuxTray) close() { t.item.Close() }

func newTray(icon image.Image, w *mainWindow, quit func()) trayHandle {
	if runtime.GOOS == "darwin" {
		return nil
	}
	item, err := tray.New(
		tray.ItemID("the-loader"),
		tray.ItemTitle("The Loader"),
		tray.ItemIconPixmap(icon),
		tray.ItemHandler(tray.ActivateHandler(func(_, _ int) error {
			glib.IdleAdd(func() bool {
				w.window.Present()
				w.urlEntry.GrabFocus()
				return false
			})
			return nil
		})),
	)
	if err != nil {
		slog.Error("Could not create tray icon", "err", err)
		return nil
	}

	_, err = item.Menu().AddChild(
		tray.MenuItemLabel("Quit"),
		tray.MenuItemHandler(tray.ClickedHandler(func(_ any, _ uint32) error {
			onUI(quit)
			return nil
		})),
	)
	if err != nil {
		slog.Error("Could not create tray menu", "err", err)
	}

	return linuxTray{item}
}
