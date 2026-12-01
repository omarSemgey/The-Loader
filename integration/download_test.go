package integration_test

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/omarSemgey/The-Loader/downloadmanager"
)

func TestDownload(t *testing.T) {
	// Isolate application data and configuration from the real user environment.
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))

	expectedContent := []byte("The-Loader integration test download content.")

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", fmt.Sprint(len(expectedContent)))
		w.Header().Set("Accept-Ranges", "none")

		if r.Method == http.MethodHead {
			return
		}

		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		// Deliberately ignore Range requests to exercise sequential downloading.
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(expectedContent)
	}))
	defer server.Close()

	manager, err := downloadmanager.NewManager()
	if err != nil {
		t.Fatalf("failed to create download manager: %v", err)
	}
	t.Cleanup(manager.Shutdown)
	handleFileConflicts(t, manager)

	downloadDirectory := manager.GetConfig().DownloadDirectory
	if downloadDirectory == "" {
		t.Fatal("download directory is empty")
	}

	if err := os.MkdirAll(downloadDirectory, 0755); err != nil {
		t.Fatalf("failed to create download directory: %v", err)
	}

	downloadID, err := manager.AddDownload(server.URL + "/integration-test.bin")
	if err != nil {
		t.Fatalf("AddDownload failed: %v", err)
	}

	if downloadID == 0 {
		t.Fatal("expected a valid download ID")
	}

	// Wait for the download manager to report completion or failure.
	timeout := time.After(20 * time.Second)

	for {
		select {
		case event := <-manager.Events():
			if event.DownloadID != downloadID {
				continue
			}

			switch event.Type {
			case downloadmanager.DownloadEventCompleted:
				goto completed

			case downloadmanager.DownloadEventFailed:
				t.Fatal("download failed")

			}

		case <-timeout:
			t.Fatal("timed out waiting for download completion")
		}
	}

completed:
	downloads, err := manager.GetDownloads()
	if err != nil {
		t.Fatalf("GetDownloads failed: %v", err)
	}

	var downloadedFile string

	for _, download := range downloads {
		if download.Info.ID == downloadID {
			downloadedFile = download.Info.FilePath

			if string(download.Info.State) != "completed" {
				t.Fatalf("expected completed state, got %q", download.Info.State)
			}

			break
		}
	}

	if downloadedFile == "" {
		t.Fatal("download was not found in the database")
	}

	actualContent, err := os.ReadFile(downloadedFile)
	if err != nil {
		t.Fatalf("failed to read downloaded file: %v", err)
	}

	if !bytes.Equal(actualContent, expectedContent) {
		t.Errorf("downloaded file contents do not match")
	}
}
