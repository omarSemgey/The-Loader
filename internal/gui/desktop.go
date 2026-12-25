package gui

import (
	"fmt"
	"log/slog"
	"os/exec"
	"runtime"

	"github.com/diamondburned/gotk4/pkg/gio/v2"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
	"github.com/omarSemgey/The-Loader/internal/downloadmanager"
)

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
