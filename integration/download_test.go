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

	"github.com/omarSemgey/The-Loader/internal/downloadmanager"
)

func TestDownload(t *testing.T) {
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

	waitForDownloadCompletion(t, manager, downloadID, 20*time.Second)

	if !bytes.Equal(readCompletedDownload(t, manager, downloadID), expectedContent) {
		t.Errorf("downloaded file contents do not match")
	}
}
