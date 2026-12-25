package integration_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/omarSemgey/The-Loader/internal/downloadmanager"
	"github.com/omarSemgey/The-Loader/internal/httpengine"
)

func handleFileConflicts(t *testing.T, manager *downloadmanager.Manager) {
	t.Helper()

	done := make(chan struct{})

	t.Cleanup(func() { close(done) })

	go func() {
		for {
			select {
			case request := <-manager.FileConflicts():
				select {
				case request.Response <- httpengine.FileConflictKeepBoth:
				case <-done:
					return
				}

			case <-done:
				return
			}
		}
	}()
}

func readCompletedDownload(t *testing.T, manager *downloadmanager.Manager, downloadID int64) []byte {
	t.Helper()

	download := getRangeTestDownload(t, manager, downloadID)
	if string(download.State) != "completed" {
		t.Fatalf("download %d: expected completed state, got %q", downloadID, download.State)
	}

	content, err := os.ReadFile(filepath.Join(manager.GetConfig().DownloadDirectory, download.Name))
	if err != nil {
		t.Fatalf("failed to read download %d: %v", downloadID, err)
	}

	return content
}

func waitForDownloadsCompletion(t *testing.T, manager *downloadmanager.Manager, downloadIDs ...int64) {
	t.Helper()

	pending := make(map[int64]struct{}, len(downloadIDs))
	for _, id := range downloadIDs {
		pending[id] = struct{}{}
	}

	timer := time.NewTimer(30 * time.Second)
	defer timer.Stop()

	for len(pending) > 0 {
		select {
		case event := <-manager.Events():
			if _, exists := pending[event.DownloadID]; !exists {
				continue
			}

			switch event.Type {
			case downloadmanager.DownloadEventCompleted:
				delete(pending, event.DownloadID)

			case downloadmanager.DownloadEventFailed:
				t.Fatalf("download %d failed", event.DownloadID)
			}

		case <-timer.C:
			t.Fatalf("timed out waiting for downloads: %v", pending)
		}
	}
}
