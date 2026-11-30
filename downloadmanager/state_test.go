package downloadmanager

import (
	"testing"

	"github.com/omarSemgey/The-Loader/database"
	"github.com/omarSemgey/The-Loader/monitor"
)

func newTestStateManager() *Manager {
	return &Manager{
		monitor: &monitor.Monitor{},
	}
}

func TestGetProgress(t *testing.T) {
	m := newTestStateManager()
	m.monitor.RegisterDownload(1, 50, 100)

	progress, err := m.GetProgress(1)
	if err != nil {
		t.Fatalf("GetProgress failed: %v", err)
	}

	if progress != 50 {
		t.Errorf("expected progress 50, got %f", progress)
	}
}

func TestGetProgressNotFound(t *testing.T) {
	m := newTestStateManager()

	_, err := m.GetProgress(1)
	if err == nil {
		t.Fatal("expected error for unregistered download")
	}
}

func TestGetDownloadSpeed(t *testing.T) {
	m := newTestStateManager()
	m.monitor.RegisterDownload(1, 0, 100)

	speed, err := m.GetDownloadSpeed(1)
	if err != nil {
		t.Fatalf("GetDownloadSpeed failed: %v", err)
	}

	if speed != 0 {
		t.Errorf("expected speed 0, got %d", speed)
	}
}

func TestGetDownloadSpeedNotFound(t *testing.T) {
	m := newTestStateManager()

	_, err := m.GetDownloadSpeed(1)
	if err == nil {
		t.Fatal("expected error for unregistered download")
	}
}

func TestStateMethodsAfterShutdown(t *testing.T) {
	m := &Manager{}
	m.shuttingDown.Store(true)

	if progress, err := m.GetProgress(1); err != nil || progress != 0 {
		t.Errorf("GetProgress: expected 0, nil; got %f, %v", progress, err)
	}

	if speed, err := m.GetDownloadSpeed(1); err != nil || speed != 0 {
		t.Errorf("GetDownloadSpeed: expected 0, nil; got %d, %v", speed, err)
	}

	if err := m.ToggleDownload(1); err != nil {
		t.Errorf("ToggleDownload: expected nil, got %v", err)
	}

	if err := m.RetryDownload(1); err != nil {
		t.Errorf("RetryDownload: expected nil, got %v", err)
	}

	if id, err := m.RestartDownload(1); err != nil || id != 0 {
		t.Errorf("RestartDownload: expected 0, nil; got %d, %v", id, err)
	}

	if err := m.UpdateDownloadURL(1, "https://example.com"); err != nil {
		t.Errorf("UpdateDownloadURL: expected nil, got %v", err)
	}

	if err := m.UpdateDownloadInfo(1, database.DownloadRequestInfo{}); err != nil {
		t.Errorf("UpdateDownloadInfo: expected nil, got %v", err)
	}

	if err := m.DeleteFile(1); err != nil {
		t.Errorf("DeleteFile: expected nil, got %v", err)
	}

	if err := m.DeleteDownload(1); err != nil {
		t.Errorf("DeleteDownload: expected nil, got %v", err)
	}
}