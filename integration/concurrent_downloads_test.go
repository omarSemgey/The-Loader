
package integration_test

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/omarSemgey/The-Loader/downloadmanager"
)

func TestConcurrentDownloads(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))

	files := map[string][]byte{
		"/first.bin":  bytes.Repeat([]byte("first download "), 64*1024),
		"/second.bin": bytes.Repeat([]byte("second download "), 64*1024),
	}

	var activeRequests atomic.Int32
	var maxConcurrent atomic.Int32
	var actualRequests atomic.Int32

	bothStarted := make(chan struct{})
	var releaseOnce sync.Once

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		content, exists := files[r.URL.Path]
		if !exists {
			http.NotFound(w, r)
			return
		}

		w.Header().Set("Content-Length", fmt.Sprint(len(content)))
		w.Header().Set("Accept-Ranges", "none")

		if r.Method == http.MethodHead {
			return
		}

		// The metadata probe uses a Range header.
		// Returning 200 tells the downloader to use sequential downloading.
		if r.Header.Get("Range") != "" {
			w.WriteHeader(http.StatusOK)
			return
		}

		// This is an actual download request.
		actualRequests.Add(1)

		active := activeRequests.Add(1)
		defer activeRequests.Add(-1)

		for {
			currentMax := maxConcurrent.Load()
			if active <= currentMax {
				break
			}

			if maxConcurrent.CompareAndSwap(currentMax, active) {
				break
			}
		}

		if actualRequests.Load() >= 2 {
			releaseOnce.Do(func() {
				close(bothStarted)
			})
		}

		select {
		case <-bothStarted:
		case <-r.Context().Done():
			return
		case <-time.After(15 * time.Second):
			http.Error(w, "timed out waiting for concurrent download", http.StatusGatewayTimeout)
			return
		}

		_, _ = w.Write(content)
	}))
	defer server.Close()

	manager, err := downloadmanager.NewManager()
	if err != nil {
		t.Fatalf("failed to create manager: %v", err)
	}
	t.Cleanup(manager.Shutdown)
	handleFileConflicts(t, manager)
	
	firstID, err := manager.AddDownload(server.URL + "/first.bin")
	if err != nil {
		t.Fatalf("failed to add first download: %v", err)
	}

	secondID, err := manager.AddDownload(server.URL + "/second.bin")
	if err != nil {
		t.Fatalf("failed to add second download: %v", err)
	}

	// Both actual download requests must overlap.
	select {
	case <-bothStarted:
	case <-time.After(20 * time.Second):
		t.Fatal("downloads did not run concurrently")
	}

	waitForDownloadsCompletion(t, manager, firstID, secondID)

	if got := maxConcurrent.Load(); got < 2 {
		t.Errorf("expected at least 2 concurrent downloads, got %d", got)
	}

	if got := actualRequests.Load(); got != 2 {
		t.Errorf("expected 2 actual download requests, got %d", got)
	}

	downloads, err := manager.GetDownloads()
	if err != nil {
		t.Fatalf("failed to get downloads: %v", err)
	}

	expected := map[int64][]byte{
		firstID:  files["/first.bin"],
		secondID: files["/second.bin"],
	}

	for _, download := range downloads {
		want, exists := expected[download.Info.ID]
		if !exists {
			continue
		}

		if string(download.Info.State) != "completed" {
			t.Errorf(
				"download %d: expected completed state, got %q",
				download.Info.ID,
				download.Info.State,
			)
		}

		actual, err := os.ReadFile(download.Info.FilePath)
		if err != nil {
			t.Fatalf("failed to read download %d: %v", download.Info.ID, err)
		}

		if !bytes.Equal(actual, want) {
			t.Errorf("download %d: file contents do not match", download.Info.ID)
		}

		delete(expected, download.Info.ID)
	}

	for id := range expected {
		t.Errorf("download %d was not found in manager results", id)
	}
}
