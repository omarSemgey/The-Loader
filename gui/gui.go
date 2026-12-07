package gui

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"image"
	_ "image/png"
	"os"
	"time"

	"github.com/diamondburned/gotk4/pkg/gio/v2"
	"github.com/diamondburned/gotk4/pkg/glib/v2"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
	"github.com/omarSemgey/The-Loader/configmanager"
	"github.com/omarSemgey/The-Loader/database"
	"github.com/omarSemgey/The-Loader/downloadmanager"
)

//go:embed assets/tray-icon.png
var trayIconPNG []byte

type DownloadInfo struct {
	Info database.Download
	Progress float64
	Speed int64
	DownloadedBytes int64
	ETA time.Duration
	ETAAvailable bool
}

type SpeedProfile struct {
	ID               int64
	Name             string
	MaxDownloadSpeed int64
	Selected         bool
}

type handlers struct {
	add                func(string) (int64, error)
	toggle             func(int64) error
	remove             func(int64) error
	deleteFile         func(int64) error
	retry              func(int64) error
	updateURL          func(int64, string) error
	openFile           func(int64) error
	openDirectory      func(int64) error
	getDownloads       func() ([]DownloadInfo, error)
	selectSpeedProfile func(int64) error
	getConfig          func() configmanager.Config
	updateConfigValue  func(string, string) error
	createSpeedProfile func(string, int64) error
	deleteSpeedProfile func(int64) error
}

func Run(
	startMinimized bool,
	ctx context.Context,
	onAdd func(string) (int64, error),
	onToggle func(int64) error,
	onDelete func(int64) error,
	onDeleteFile func(int64) error,
	onRetry func(int64) error,
	onUpdateURL func(int64, string) error,
	onOpenFile func(int64) error,
	onOpenDirectory func(int64) error,
	onGetDownloads func() ([]DownloadInfo, error),
	onDownloadEvents <-chan downloadmanager.DownloadEvent,
	onFileConflicts <-chan downloadmanager.FileConflictRequest,
	onSelectSpeedProfile func(int64) error,
	onGetConfig func() configmanager.Config,
	onUpdateConfigValue func(string, string) error,
	onCreateSpeedProfile func(string, int64) error,
	onDeleteSpeedProfile func(int64) error,
	showRequests <-chan struct{},
) {
	h := &handlers{
		add:                onAdd,
		toggle:             onToggle,
		remove:             onDelete,
		deleteFile:         onDeleteFile,
		retry:              onRetry,
		updateURL:          onUpdateURL,
		openFile:           onOpenFile,
		openDirectory:      onOpenDirectory,
		getDownloads:       onGetDownloads,
		selectSpeedProfile: onSelectSpeedProfile,
		getConfig:          onGetConfig,
		updateConfigValue:  onUpdateConfigValue,
		createSpeedProfile: onCreateSpeedProfile,
		deleteSpeedProfile: onDeleteSpeedProfile,
	}

	trayIcon, _, err := image.Decode(bytes.NewReader(trayIconPNG))
	if err != nil {
		panic(fmt.Errorf("could not decode tray icon: %w", err))
	}

	glib.SetApplicationName("The Loader")
	app := gtk.NewApplication("com.theloader.app", gio.ApplicationFlagsNone)

	var win *mainWindow

	app.ConnectActivate(func() {
		if win != nil {
			win.window.Present()
			return
		}

		win = newMainWindow(ctx, app, h, trayIcon, onDownloadEvents, onFileConflicts, startMinimized)
	})

	go func() {
		for range showRequests {
			onUI(func() {
				if win == nil {
					return
				}

				win.window.Present()
				win.urlEntry.GrabFocus()
			})
		}
	}()

	app.Run([]string{os.Args[0]})

	if win != nil && win.trayItem != nil {
		win.trayItem.Close()
	}
}
