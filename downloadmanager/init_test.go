package downloadmanager

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/omarSemgey/The-Loader/configmanager"
	"github.com/omarSemgey/The-Loader/database"
)

func TestInitConfigs(t *testing.T) {
	sqlDB, err := database.InitDB(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("failed to initialize database: %v", err)
	}
	defer sqlDB.Close()

	db := database.NewDB(sqlDB)

	cm, err := configmanager.NewConfigManager(db)
	if err != nil {
		t.Fatalf("failed to create config manager: %v", err)
	}

	downloadConfig, monitorConfig, torrentConfig, err := initConfigs(cm)
	if err != nil {
		t.Fatalf("initConfigs failed: %v", err)
	}

	config := cm.GetConfig()

	if downloadConfig.DownloadDirectory != config.DownloadDirectory {
		t.Errorf("expected download directory %q, got %q", config.DownloadDirectory, downloadConfig.DownloadDirectory)
	}

	if downloadConfig.MaxConnections != config.MaxConnections {
		t.Errorf("expected max connections %d, got %d",
			config.MaxConnections, downloadConfig.MaxConnections)
	}

	if downloadConfig.MaxConcurrentDownloads != config.MaxConcurrentDownloads {
		t.Errorf("expected max concurrent downloads %d, got %d",
			config.MaxConcurrentDownloads, downloadConfig.MaxConcurrentDownloads)
	}

	if downloadConfig.InitialChunkSize != config.InitialChunkSize {
		t.Errorf("expected initial chunk size %d, got %d",
			config.InitialChunkSize, downloadConfig.InitialChunkSize)
	}

	if downloadConfig.MetadataRetry.MaxAttempts != config.MetadataMaxAttempts {
		t.Errorf("expected metadata max attempts %d, got %d", config.MetadataMaxAttempts, downloadConfig.MetadataRetry.MaxAttempts)
	}

	if downloadConfig.ChunkRetry.MaxAttempts != config.ChunkMaxAttempts {
		t.Errorf("expected chunk max attempts %d, got %d", config.ChunkMaxAttempts, downloadConfig.ChunkRetry.MaxAttempts)
	}

	if monitorConfig.Interval != config.MonitorInterval {
		t.Errorf("expected monitor interval %v, got %v", config.MonitorInterval, monitorConfig.Interval)
	}

	if monitorConfig.SmoothingAlpha != config.SpeedSmoothingAlpha {
		t.Errorf("expected smoothing alpha %f, got %f", config.SpeedSmoothingAlpha, monitorConfig.SmoothingAlpha)
	}

	if torrentConfig.DownloadDirectory != config.DownloadDirectory {
		t.Errorf("expected torrent download directory %q, got %q", config.DownloadDirectory, torrentConfig.DownloadDirectory)
	}

	if torrentConfig.LimiterBurst != config.TorrentLimiterBurst {
		t.Errorf("expected torrent limiter burst %d, got %d", config.TorrentLimiterBurst, torrentConfig.LimiterBurst)
	}
}

func TestInitDB(t *testing.T) {
	dataHome := t.TempDir()
	t.Setenv("XDG_DATA_HOME", dataHome)

	db, err := initDB()
	if err != nil {
		t.Fatalf("initDB failed: %v", err)
	}
	defer db.Close()

	databasePath := filepath.Join(dataHome, "the-loader", "the-loader.db")

	if _, err := os.Stat(databasePath); err != nil {
		t.Fatalf("expected database at %q: %v", databasePath, err)
	}
}
