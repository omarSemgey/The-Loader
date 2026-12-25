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
	"github.com/omarSemgey/The-Loader/internal/configmanager"
	"github.com/omarSemgey/The-Loader/internal/downloadmanager"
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


type Dependencies struct {
	AddDownload       func(string) (int64, error)
	AddTorrentFile    func(io.Reader) (int64, error)
	ToggleItem        func(downloadmanager.DownloadRef) error
	RemoveItem        func(downloadmanager.DownloadRef) error
	DeleteItemFiles   func(downloadmanager.DownloadRef) error
	RetryItem         func(downloadmanager.DownloadRef) error
	UpdateDownloadURL func(int64, string) error
	OpenItem          func(downloadmanager.DownloadRef) error
	OpenItemDirectory func(downloadmanager.DownloadRef) error
	GetDownloads      func() ([]DownloadInfo, error)

	DownloadEvents <-chan downloadmanager.DownloadEvent
	FileConflicts  <-chan downloadmanager.FileConflictRequest
	ShowRequests   <-chan struct{}

	SelectSpeedProfile func(int64) error
	GetConfig          func() configmanager.Config
	UpdateConfigValue  func(string, string) error
	CreateSpeedProfile func(string, int64) error
	DeleteSpeedProfile func(int64) error

	GetTorrentFiles  func(int64) (string, []downloadmanager.TorrentFile, error)
	SetTorrentFiles  func(int64, []int, bool) error
	GetTorrentMagnet func(int64) (string, error)
}

func Run(startMinimized bool, ctx context.Context, dependencies Dependencies) {
	h := &dependencies


	trayIcon, _, err := image.Decode(bytes.NewReader(trayIconPNG))
	if err != nil {
		panic(fmt.Errorf("could not decode tray icon: %w", err))
	}

	glib.SetApplicationName("The Loader")
	app := gtk.NewApplication("com.theloader.app", gio.ApplicationHandlesOpen)

	var win *mainWindow

	app.ConnectActivate(func() {
		if win != nil {
			win.window.Present()
			return
		}

		quit := gio.NewSimpleAction("quit", nil)
		quit.ConnectActivate(func(_ *glib.Variant) { app.Quit() })
		app.AddAction(quit)
		app.SetAccelsForAction("app.quit", []string{"<Meta>q"})

		win = newMainWindow(ctx, app, h, trayIcon, dependencies.DownloadEvents, dependencies.FileConflicts, startMinimized)
	})

	go func() {
		for range dependencies.ShowRequests {
			onUI(func() {
				if win == nil {
					return
				}

				win.window.Present()
				win.urlEntry.GrabFocus()
			})
		}
	}()

	app.ConnectOpen(func(files []gio.Filer, _ string) {
		app.Activate()
		var paths []string
		for _, file := range files {
			paths = append(paths, file.Path())
		}
		win.addTorrentFiles(paths)
	})

	installURLHandler(func(url string) {
		onUI(func() {
			if win == nil {
				return
			}
			win.window.Present()
			runAsync(func() error { _, err := h.AddDownload(url); return err }, func(err error) {
				if err != nil {
					win.status.failed("Could not add link", err)
				}
			})
		})
	})

	app.Run([]string{os.Args[0]})

	if win != nil && win.trayItem != nil {
		win.trayItem.close()
	}
}
