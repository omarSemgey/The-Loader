package downloadmanager

import (
	"testing"
	"time"

	"github.com/omarSemgey/The-Loader/configmanager"
	"github.com/omarSemgey/The-Loader/database"
	"github.com/omarSemgey/The-Loader/downloader"
	"github.com/omarSemgey/The-Loader/limiter"
	"github.com/omarSemgey/The-Loader/monitor"
	"github.com/omarSemgey/The-Loader/torrentengine"
)

func TestShutdown(t *testing.T) {
	sqlDB, err := database.InitDB(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatalf("failed to initialize database: %v", err)
	}

	db := database.NewDB(sqlDB)

	cm, err := configmanager.NewConfigManager(db)
	if err != nil {
		t.Fatalf("failed to create config manager: %v", err)
	}

	downloadMonitor := monitor.NewMonitor(monitor.MonitorConfig{
		Interval: time.Second,
	})
	d := downloader.NewDownloader(db, downloadMonitor, downloader.DownloaderConfig{}, limiter.New(512*1024))

	torrentMonitor := monitor.NewMonitor(monitor.MonitorConfig{
		Interval: time.Second,
	})

	torrentEngine, err := torrentengine.NewTorrentEngine(torrentengine.TorrentConfig{DownloadDirectory: t.TempDir()}, db, torrentMonitor, limiter.New(512*1024))

	if err != nil {
		t.Fatalf("failed to create torrent engine: %v", err)
	}

	m := newTestManager(db, cm, d, downloadMonitor)
	m.torrentEngine = torrentEngine
	m.torrentMonitor = torrentMonitor

	m.Shutdown()

	if !m.shuttingDown.Load() {
		t.Error("expected manager to be shutting down")
	}

	if err := sqlDB.Ping(); err == nil {
		t.Error("expected database to be closed")
	}

	m.Shutdown()
}
