package main

import (
	"fmt"
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"syscall"
	"flag"

	"context"
	"os/signal"

	"github.com/omarSemgey/The-Loader/browser/bridge"
	"github.com/omarSemgey/The-Loader/downloader"
	"github.com/omarSemgey/The-Loader/downloadmanager"
	"github.com/omarSemgey/The-Loader/gui"
	"github.com/omarSemgey/The-Loader/instance"
	"github.com/omarSemgey/The-Loader/logging"
)

func main() {
	startMinimized := flag.Bool("minimized", false, "Start minimized to the system tray")
	flag.Parse()
	lock, err := instance.Acquire()
	if err != nil {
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
		os.Exit(1)
	}

	bridgeCtx, stopBridge := context.WithCancel(context.Background())
	bridgeDone := make(chan error, 1)


	go func() {
		bridgeDone <- startServer(bridgeCtx, downloadManager)
	}()

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	gui.Run(
		*startMinimized,
		ctx,
		downloadManager.AddDownload,
		downloadManager.ToggleDownload,
		downloadManager.DeleteDownload,
		downloadManager.DeleteFile,
		downloadManager.RetryDownload,
		downloadManager.RestartDownload,
		downloadManager.UpdateDownloadURL,
		downloadManager.OpenFile,
		downloadManager.OpenDownloadDirectory,

		func() ([]gui.DownloadInfo, error) {
			downloads, err := downloadManager.GetDownloads()
			if err != nil {
				return nil, err
			}

			result := make([]gui.DownloadInfo, 0, len(downloads))

			for _, download := range downloads {
				result = append(result, gui.DownloadInfo{
					ID:       download.Info.ID,
					URL:      download.Info.URL,
					FilePath: download.Info.FilePath,
					State:    string(download.Info.State),
					Progress: download.Progress,
					Speed:    download.Speed,
				})
			}

			return result, nil
		},

		downloadManager.Events(),
		downloadManager.FileConflicts(),
		downloadManager.SelectSpeedProfile,
		downloadManager.GetConfig,
		downloadManager.UpdateConfigValue,
		downloadManager.CreateSpeedProfile,
		downloadManager.DeleteSpeedProfile,
	)

	stopBridge()

	if err := <-bridgeDone; err != nil {
		slog.Error("Browser bridge shutdown failed", "error", err)
	}

	downloadManager.Shutdown()
}

func startServer(ctx context.Context, downloadManager *downloadmanager.Manager) error{
	runtimeDirectory := os.Getenv("XDG_RUNTIME_DIR")

	if runtimeDirectory == "" {
		slog.Error("The browser bridge is turned off because XDG_RUNTIME_DIR is not set.")
		return fmt.Errorf("XDG_RUNTIME_DIR is not set.")
	}

	socketPath := filepath.Join(runtimeDirectory, "the-loader.sock")

	return bridge.Serve(ctx, socketPath, func(request bridge.DownloadRequest) (int64, error) {
		return downloadManager.AddDownloadWithInfo(downloader.RequestInfo{
			URL:       request.URL,
			Cookie:    request.Cookie,
			Referrer:  request.Referrer,
			UserAgent: request.UserAgent,
			Headers:   request.Headers,
		})
	})
}