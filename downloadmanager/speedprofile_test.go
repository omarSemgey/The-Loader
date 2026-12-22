package downloadmanager

import (
	"testing"
	"time"

	"github.com/omarSemgey/The-Loader/downloader"
	"github.com/omarSemgey/The-Loader/limiter"
	"github.com/omarSemgey/The-Loader/monitor"
	"github.com/omarSemgey/The-Loader/torrentengine"
)

func newTestSpeedProfileManager(t *testing.T) *Manager {
	t.Helper()

	cm, db := newTestConfigManagerWithDB(t)

	d := downloader.NewDownloader(nil, nil, downloader.DownloaderConfig{}, limiter.New(512*1024))

	torrentMonitor := monitor.NewMonitor(monitor.MonitorConfig{
		Interval: time.Second,
	})

	torrentEngine, err := torrentengine.NewTorrentEngine(torrentengine.TorrentConfig{DownloadDirectory: t.TempDir()}, db, torrentMonitor, limiter.New(512*1024))
	if err != nil {
		t.Fatalf("failed to create torrent engine: %v", err)
	}

	t.Cleanup(torrentEngine.CloseTorrentEngine)

	return &Manager{
		db:             db,
		configManager:  cm,
		downloader:     d,
		torrentEngine:  torrentEngine,
		torrentMonitor: torrentMonitor,
		speedLimiter: limiter.New(512*1024),
	}
}

func findTestSpeedProfile(t *testing.T, m *Manager, name string) int64 {
	t.Helper()

	for _, profile := range m.GetSpeedProfiles() {
		if profile.Name == name {
			return profile.ID
		}
	}

	t.Fatalf("speed profile %q not found", name)
	return 0
}

func TestCreateSpeedProfile(t *testing.T) {
	m := newTestSpeedProfileManager(t)

	err := m.CreateSpeedProfile("Fast", 1024*1024)
	if err != nil {
		t.Fatalf("CreateSpeedProfile failed: %v", err)
	}

	profiles := m.GetSpeedProfiles()

	found := false
	for _, profile := range profiles {
		if profile.Name == "Fast" && profile.MaxDownloadSpeed == 1024*1024 {
			found = true
			break
		}
	}

	if !found {
		t.Fatal("created speed profile was not found")
	}
}

func TestSelectSpeedProfile(t *testing.T) {
	m := newTestSpeedProfileManager(t)

	if err := m.CreateSpeedProfile("Fast", 1024*1024); err != nil {
		t.Fatalf("failed to create speed profile: %v", err)
	}

	id := findTestSpeedProfile(t, m, "Fast")

	if err := m.SelectSpeedProfile(id); err != nil {
		t.Fatalf("SelectSpeedProfile failed: %v", err)
	}

	profiles := m.GetSpeedProfiles()

	for _, profile := range profiles {
		if profile.ID == id {
			if !profile.Selected {
				t.Fatal("expected selected profile to be marked selected")
			}
			return
		}
	}

	t.Fatal("selected profile was not found")
}

func TestSelectSpeedProfileNotFound(t *testing.T) {
	m := newTestSpeedProfileManager(t)

	err := m.SelectSpeedProfile(-1)
	if err == nil {
		t.Fatal("expected error when selecting nonexistent profile")
	}
}

func TestDeleteSpeedProfile(t *testing.T) {
	m := newTestSpeedProfileManager(t)

	if err := m.CreateSpeedProfile("Fast", 1024*1024); err != nil {
		t.Fatalf("failed to create speed profile: %v", err)
	}

	id := findTestSpeedProfile(t, m, "Fast")

	if err := m.DeleteSpeedProfile(id); err != nil {
		t.Fatalf("DeleteSpeedProfile failed: %v", err)
	}

	for _, profile := range m.GetSpeedProfiles() {
		if profile.ID == id {
			t.Fatal("deleted speed profile still exists")
		}
	}
}

func TestSpeedProfileMethodsAfterShutdown(t *testing.T) {
	m := &Manager{}
	m.shuttingDown.Store(true)

	if err := m.CreateSpeedProfile("Fast", 1024); err != nil {
		t.Errorf("expected no error creating profile after shutdown, got %v", err)
	}

	if err := m.DeleteSpeedProfile(1); err != nil {
		t.Errorf("expected no error deleting profile after shutdown, got %v", err)
	}

	if err := m.SelectSpeedProfile(1); err != nil {
		t.Errorf("expected no error selecting profile after shutdown, got %v", err)
	}

	if profiles := m.GetSpeedProfiles(); profiles != nil {
		t.Errorf("expected nil profiles after shutdown, got %v", profiles)
	}
}
