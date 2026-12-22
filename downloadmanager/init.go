package downloadmanager

import (
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/omarSemgey/The-Loader/configmanager"
	"github.com/omarSemgey/The-Loader/database"
	"github.com/omarSemgey/The-Loader/downloader"
	"github.com/omarSemgey/The-Loader/monitor"
	"github.com/omarSemgey/The-Loader/torrentengine"
)

type DownloadInfo struct {
	Ref             DownloadRef
	Name            string
	State           database.DownloadState
	FileSize        int64
	URL             string // HTTP only
	Chunked         bool   // HTTP only
	Peers   int // torrent only
	Seeders int // torrent only
	Progress        float64
	Speed           int64
	DownloadedBytes int64
	ETA             time.Duration
	ETAAvailable    bool
}

func (m *Manager) ResumeInterruptedDownloads() error {
	downloads, err := m.db.GetRunningDownloads()
	if err != nil {
		return fmt.Errorf("get interrupted downloads: %w", err)
	}

	for _, download := range downloads {
		go func() {
			err := m.downloader.ResumeDownload(download.ID, true)
			if err != nil {
				slog.Error("Could not resume interrupted download", "download_id", download.ID, "error", err)
				err := m.db.SetDownloadFailed(download.ID)
				if err != nil {
					slog.Error("Could not mark download as failed", "download_id", download.ID, "error", err)
				}
			}
		}()
	}

	return nil
}

func initConfigs(configManager *configmanager.ConfigManager) (downloader.DownloaderConfig, monitor.MonitorConfig, torrentengine.TorrentConfig, error) {
	configs, err := configManager.InitConfigs()

	if err != nil {
		return downloader.DownloaderConfig{}, monitor.MonitorConfig{}, torrentengine.TorrentConfig{}, err
	}

	monitorConfig := monitor.MonitorConfig{
		Interval:       configs.MonitorInterval,
		SmoothingAlpha: configs.SpeedSmoothingAlpha,
	}

	downloadConfig := downloader.DownloaderConfig{
		DownloadDirectory: configs.DownloadDirectory,

		MaxConnections:         configs.MaxConnections,
		MaxConcurrentDownloads: configs.MaxConcurrentDownloads,
		ResponseHeaderTimeout:  configs.ResponseHeaderTimeout,
		LimiterBurst:           int(configs.LimiterBurst),

		InitialChunkSize: configs.InitialChunkSize,
		MinChunkSize:     configs.MinChunkSize,
		MaxChunkSize:     configs.MaxChunkSize,

		ProgressCheckpointSize: configs.ProgressCheckpointSize,

		HighLatencyThreshold: configs.HighLatencyThreshold,
		LowLatencyThreshold:  configs.LowLatencyThreshold,

		MetadataRetry: downloader.RetryPolicy{
			MaxAttempts: configs.MetadataMaxAttempts,
			BaseDelay:   configs.MetadataRetryBaseDelay,
			MaxDelay:    configs.MetadataRetryMaxDelay,
		},
		ChunkRetry: downloader.RetryPolicy{
			MaxAttempts: configs.ChunkMaxAttempts,
			BaseDelay:   configs.ChunkRetryBaseDelay,
			MaxDelay:    configs.ChunkRetryMaxDelay,
		},
	}

	torrentConfig := torrentengine.TorrentConfig{
		DownloadDirectory: configs.DownloadDirectory,
		LimiterBurst:      configs.TorrentLimiterBurst,
	}

	return downloadConfig, monitorConfig, torrentConfig, nil
}

func (m *Manager) initSpeedLimits() {
	profiles := m.configManager.GetSpeedProfiles()

	for _, profile := range profiles {
		if profile.Selected {
			m.downloader.SetMaxDownloadSpeed(profile.MaxDownloadSpeed)
			m.torrentEngine.SetMaxDownloadSpeed(profile.MaxDownloadSpeed)
			break
		}
	}
}

func initDB() (*database.Store, error) {
	dataHome := os.Getenv("XDG_DATA_HOME")

	if !filepath.IsAbs(dataHome) {
		home, err := os.UserHomeDir()
		if err != nil {
			return nil, fmt.Errorf("find home directory: %w", err)
		}

		dataHome = filepath.Join(home, ".local", "share")
	}

	dataDirectory := filepath.Join(dataHome, "the-loader")

	if err := os.MkdirAll(dataDirectory, 0700); err != nil {
		return nil, fmt.Errorf("create application data directory: %w", err)
	}

	sqlDB, err := database.InitDB(filepath.Join(dataDirectory, "the-loader.db"))
	if err != nil {
		return nil, err
	}

	return database.NewDB(sqlDB), nil
}

func (m *Manager) InitProgress() error {
	downloads, err := m.db.GetDownloads()
	if err != nil {
		return err
	}

	for _, download := range downloads {
		var downloadedBytes int64

		if download.RangeSupported {
			parts, err := m.db.GetDownloadParts(download.ID)
			if err != nil {
				return fmt.Errorf(
					"get parts for download %d: %w",
					download.ID,
					err,
				)
			}

			for _, part := range parts {
				downloadedBytes += part.CurrentOffset - part.StartOffset
			}
		} else {
			fileInfo, err := os.Stat(download.FilePath)
			if err == nil {
				downloadedBytes = fileInfo.Size()
			} else if !os.IsNotExist(err) {
				return fmt.Errorf(
					"get file size for download %d: %w",
					download.ID,
					err,
				)
			}
		}

		m.monitor.RegisterDownload(download.ID, downloadedBytes, download.FileSize)
	}

	torrents, err := m.db.GetTorrentSummaries()
	if err != nil {
		return err
	}

	for _, torrent := range torrents {
		switch torrent.State {
		case database.Completed:
			m.torrentMonitor.RegisterDownload(torrent.ID, torrent.TotalSize, torrent.TotalSize)
		case database.Failed:
			m.torrentMonitor.RegisterDownload(torrent.ID, 0, torrent.TotalSize)
		case database.Paused:
			m.torrentMonitor.RegisterDownload(torrent.ID, torrent.DownloadedBytes, torrent.TotalSize)
		}
	}

	return nil
}
