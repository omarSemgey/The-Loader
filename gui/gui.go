package gui

import (
	"bytes"
	"context"
	_ "embed"
	"fmt"
	"image"
	_ "image/png"
	"io"
	"os"

	"github.com/diamondburned/gotk4/pkg/gio/v2"
	"github.com/diamondburned/gotk4/pkg/glib/v2"
	"github.com/diamondburned/gotk4/pkg/gtk/v4"
	"github.com/omarSemgey/The-Loader/configmanager"
	"github.com/omarSemgey/The-Loader/downloadmanager"
)

//go:embed assets/tray-icon.png
var trayIconPNG []byte

type DownloadInfo = downloadmanager.DownloadInfo

type SpeedProfile struct {
	ID               int64
	Name             string
	MaxDownloadSpeed int64
	Selected         bool
}

type handlers struct {
	add                func(string) (int64, error)
	addTorrentFile     func(io.Reader) (int64, error)
	toggle             func(downloadmanager.DownloadRef) error
	remove             func(downloadmanager.DownloadRef) error
	deleteFile         func(downloadmanager.DownloadRef) error
	retry              func(downloadmanager.DownloadRef) error
	updateURL          func(int64, string) error
	openFile           func(downloadmanager.DownloadRef) error
	openDirectory      func(downloadmanager.DownloadRef) error
	getDownloads       func() ([]DownloadInfo, error)
	selectSpeedProfile func(int64) error
	getConfig          func() configmanager.Config
	updateConfigValue  func(string, string) error
	createSpeedProfile func(string, int64) error
	deleteSpeedProfile func(int64) error
	getTorrentFiles    func(int64) (string, []downloadmanager.TorrentFile, error)
	setTorrentFiles    func(int64, []int, bool) error
	getTorrentMagnet func(int64) (string, error)
}

func Run(
	startMinimized bool,
	ctx context.Context,
	onAdd func(string) (int64, error),
	onToggle func(downloadmanager.DownloadRef) error,
	onDelete func(downloadmanager.DownloadRef) error,
	onDeleteFile func(downloadmanager.DownloadRef) error,
	onRetry func(downloadmanager.DownloadRef) error,
	onUpdateURL func(int64, string) error,
	onOpenFile func(downloadmanager.DownloadRef) error,
	onOpenDirectory func(downloadmanager.DownloadRef) error,
	onGetDownloads func() ([]DownloadInfo, error),
	onDownloadEvents <-chan downloadmanager.DownloadEvent,
	onFileConflicts <-chan downloadmanager.FileConflictRequest,
	onSelectSpeedProfile func(int64) error,
	onGetConfig func() configmanager.Config,
	onUpdateConfigValue func(string, string) error,
	onCreateSpeedProfile func(string, int64) error,
	onDeleteSpeedProfile func(int64) error,
	showRequests <-chan struct{},
	onAddTorrentFile func(io.Reader) (int64, error),
	onGetTorrentFiles func(int64) (string, []downloadmanager.TorrentFile, error),
	onSetTorrentFiles func(int64, []int, bool) error,
	onGetTorrentMagnet func(int64) (string, error),
) {
	h := &handlers{
		add:                onAdd,
		addTorrentFile:     onAddTorrentFile,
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
		getTorrentFiles:    onGetTorrentFiles,
		setTorrentFiles:    onSetTorrentFiles,
		getTorrentMagnet: onGetTorrentMagnet,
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
