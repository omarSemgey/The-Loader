package gui

import (
	"fmt"
	"image"
	"log/slog"
	"os"
	"syscall"

	"deedles.dev/tray"
	"github.com/diamondburned/gotk4/pkg/core/glib"
	"github.com/diamondburned/gotk4/pkg/gio/v2"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
	"github.com/omarSemgey/The-Loader/downloadmanager"
)

// newTray creates the status-notifier icon. It returns nil if the tray is unavailable,
// in which case closing the window quits the app instead of hiding it.
func newTray(icon image.Image, w *mainWindow, quit func()) *tray.Item {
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

	return item
}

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

func showDownloadNotification(app *gtk.Application, event downloadmanager.DownloadEvent) {
	fileName := event.FileName
	if fileName == "" {
		fileName = fmt.Sprintf("Download %d", event.DownloadID)
	}

	var title, body string

	switch event.Type {
	case downloadmanager.DownloadEventAdded:
		title = "Download added"
		body = fileName
	case downloadmanager.DownloadEventCompleted:
		title = "Download completed"
		body = fileName
	case downloadmanager.DownloadEventFailed:
		title = "Download failed"
		body = fileName + " could not be downloaded."
	default:
		return
	}

	notification := gio.NewNotification(title)
	notification.SetBody(body)

	app.SendNotification(fmt.Sprintf("download-%d-%d", event.DownloadID, event.Type), notification)
}

func showFileConflictNotification(app *gtk.Application, fileName string) {
	notification := gio.NewNotification("File already exists")
	notification.SetBody(fileName + " already exists in your download directory.")

	app.SendNotification("file-conflict", notification)
}
