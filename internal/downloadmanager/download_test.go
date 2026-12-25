package downloadmanager

import (
	"testing"

	"github.com/omarSemgey/The-Loader/internal/httpengine"
)

func TestAddDownloadAfterShutdown(t *testing.T) {
	m := &Manager{}
	m.shuttingDown.Store(true)

	id, err := m.AddDownload("https://example.com/file.zip")

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if id != 0 {
		t.Errorf("expected ID 0, got %d", id)
	}
}

func TestAddDownloadWithInfoAfterShutdown(t *testing.T) {
	m := &Manager{}
	m.shuttingDown.Store(true)

	id, err := m.AddDownloadWithInfo(httpengine.RequestInfo{
		URL: "https://example.com/file.zip",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if id != 0 {
		t.Errorf("expected ID 0, got %d", id)
	}
}

func TestGetDownloadsAfterShutdown(t *testing.T) {
	m := &Manager{}
	m.shuttingDown.Store(true)

	downloads, err := m.GetDownloads()

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}

	if downloads != nil {
		t.Errorf("expected nil downloads, got %v", downloads)
	}
}

func TestGetDownloadsEmpty(t *testing.T) {
	m := newEventTestManager(t)

	downloads, err := m.GetDownloads()
	if err != nil {
		t.Fatalf("GetDownloads failed: %v", err)
	}

	if len(downloads) != 0 {
		t.Errorf("expected 0 downloads, got %d", len(downloads))
	}
}
