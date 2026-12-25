package gui

import (
	"fmt"
	"image"
	"log/slog"
	"os"
	"os/exec"
	"runtime"
	"syscall"

	"deedles.dev/tray"
	"github.com/diamondburned/gotk4/pkg/core/glib"
	"github.com/diamondburned/gotk4/pkg/gio/v2"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
	"github.com/omarSemgey/The-Loader/internal/downloadmanager"
)

func newTray(icon image.Image, w *mainWindow, quit func()) *tray.Item {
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
		label := "Download"
		if event.Kind == downloadmanager.KindTorrent {
			label = "Torrent"
		}

		fileName = fmt.Sprintf("%s %d", label, event.DownloadID)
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

	sendNotification(app, fmt.Sprintf("download-%d-%d-%d", event.Kind, event.DownloadID, event.Type), title, body)
}

func showFileConflictNotification(app *gtk.Application, fileName string) {
    sendNotification(app, "file-conflict", "File already exists", fileName+" already exists in your download directory.")
}

func sendNotification(app *gtk.Application, id, title, body string) {
	if runtime.GOOS == "darwin" {
		script := "on run argv\ndisplay notification (item 2 of argv) with title (item 1 of argv)\nend run"
		cmd := exec.Command("osascript", "-e", script, title, body)
		if err := cmd.Start(); err != nil {
			slog.Warn("Could not send notification", "error", err)
			return
		}
		go cmd.Wait()
		return
	}
	notification := gio.NewNotification(title)
	notification.SetBody(body)
	app.SendNotification(id, notification)
}
