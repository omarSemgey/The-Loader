package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/omarSemgey/The-Loader/internal/bridge"
	"github.com/omarSemgey/The-Loader/internal/downloadmanager"
	"github.com/omarSemgey/The-Loader/internal/gui"
	"github.com/omarSemgey/The-Loader/internal/httpengine"
	"github.com/omarSemgey/The-Loader/internal/instance"
	"github.com/omarSemgey/The-Loader/internal/logging"
	"github.com/omarSemgey/The-Loader/internal/paths"
)

func main() {
	startMinimized := flag.Bool("minimized", false, "Start minimized to the system tray")
	flag.Parse()

	// Capture the URI or other argument passed by the desktop entry.
	request := ""
	if args := flag.Args(); len(args) > 0 {
		request = args[0]
	}

	lock, err := instance.Acquire()
	if err != nil {
		if errors.Is(err, instance.ErrAlreadyRunning) {
			if notifyErr := instance.NotifyExisting(request); notifyErr != nil {
				log.Fatal(notifyErr)
			}
			return
		}

		log.Fatal(err)
	}
	defer lock.Close()

	closeLogging, err := logging.Setup("the-loader")
	if err != nil {
		log.Fatal(err)
	}
	defer closeLogging()

	os.Setenv("G_MESSAGES_DEBUG", "")
	os.Setenv("G_LOG_LEVEL", "warning")

	downloadManager, err := downloadmanager.NewManager()
	if err != nil {
		slog.Error("The download manager could not start, so the app is closing.", "error", err)
		return
	}
	defer downloadManager.Shutdown()

	addMagnet := func(uri string) error {
		_, err := downloadManager.AddTorrentWithMagnet(uri)
		return err
	}

	showRequests := make(chan struct{}, 1)

	instanceListener, err := instance.StartServer(showRequests, addMagnet)
	if err != nil {
		slog.Error("Could not start the instance server.", "error", err)
		return
	}

	defer func() {
		_ = instanceListener.Close()
		_ = os.Remove(filepath.Join(paths.RuntimeDir(), "the-loader-instance.sock"))
	}()

	if request != "" {
		if err := instance.HandleRequest(request, showRequests, addMagnet); err != nil {
			slog.Error("Could not handle the incoming request.", "error", err)
		}
	}

	bridgeCtx, stopBridge := context.WithCancel(context.Background())
	bridgeDone := make(chan error, 1)

	go func() {
		bridgeDone <- startServer(bridgeCtx, downloadManager)
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	gui.Run(*startMinimized, ctx, gui.Dependencies{
		AddDownload:       downloadManager.AddDownload,
		ToggleItem:        downloadManager.ToggleItem,
		RemoveItem:        downloadManager.RemoveItem,
		DeleteItemFiles:   downloadManager.DeleteItemFiles,
		RetryItem:         downloadManager.RetryItem,
		UpdateDownloadURL: downloadManager.UpdateDownloadURL,
		OpenItem:          downloadManager.OpenItem,
		OpenItemDirectory: downloadManager.OpenItemDirectory,
		GetDownloads:      downloadManager.GetDownloads,

		DownloadEvents: downloadManager.Events(),
		FileConflicts:  downloadManager.FileConflicts(),
		ShowRequests:   showRequests,

		SelectSpeedProfile: downloadManager.SelectSpeedProfile,
		GetConfig:          downloadManager.GetConfig,
		UpdateConfigValue:  downloadManager.UpdateConfigValue,
		CreateSpeedProfile: downloadManager.CreateSpeedProfile,
		DeleteSpeedProfile: downloadManager.DeleteSpeedProfile,

		AddTorrentFile:   downloadManager.AddTorrentWithFile,
		GetTorrentFiles:  downloadManager.GetTorrentFiles,
		SetTorrentFiles:  downloadManager.SetTorrentFiles,
		GetTorrentMagnet: downloadManager.GetTorrentMagnet,
	})

	stopBridge()

	if err := <-bridgeDone; err != nil {
		slog.Error("Browser bridge shutdown failed", "error", err)
	}
}

func startServer(ctx context.Context, downloadManager *downloadmanager.Manager) error {
	runtimeDirectory := paths.RuntimeDir()

	if runtimeDirectory == "" {
		slog.Error("The browser bridge is turned off because XDG_RUNTIME_DIR is not set.")
		return fmt.Errorf("XDG_RUNTIME_DIR is not set")
	}

	socketPath := filepath.Join(runtimeDirectory, "the-loader.sock")

	return bridge.Serve(ctx, socketPath, func(request bridge.DownloadRequest) (int64, error) {
		return downloadManager.AddDownloadWithInfo(httpengine.RequestInfo{
			URL:       request.URL,
			Cookie:    request.Cookie,
			Referrer:  request.Referrer,
			UserAgent: request.UserAgent,
			Headers:   request.Headers,
		})
	})
}
