package downloadmanager

import (
	"testing"
	"time"

	"github.com/omarSemgey/The-Loader/internal/configmanager"
	"github.com/omarSemgey/The-Loader/internal/database"
	"github.com/omarSemgey/The-Loader/internal/httpengine"
	"github.com/omarSemgey/The-Loader/internal/limiter"
	"github.com/omarSemgey/The-Loader/internal/monitor"
	"github.com/omarSemgey/The-Loader/internal/torrentengine"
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

	downloadMonitor := monitor.New(monitor.Config{
		Interval: time.Second,
	})
	d := httpengine.New(db, downloadMonitor, httpengine.Config{}, limiter.New(512*1024))

	torrentMonitor := monitor.New(monitor.Config{
		Interval: time.Second,
	})

	torrentEngine, err := torrentengine.New(torrentengine.Config{DownloadDirectory: t.TempDir()}, db, torrentMonitor, limiter.New(512*1024))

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
