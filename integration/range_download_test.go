
package integration_test

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"sync/atomic"
	"testing"
	"time"

	"github.com/omarSemgey/The-Loader/downloadmanager"
)

func TestRangeDownload(t *testing.T) {
	expectedContent := bytes.Repeat([]byte("range download integration test\n"), 512*1024)

	var rangeRequests atomic.Int64

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Accept-Ranges", "bytes")
		w.Header().Set("Content-Length", fmt.Sprint(len(expectedContent)))

		if r.Method == http.MethodHead {
			return
		}

		start, end, ok := parseTestRange(r.Header.Get("Range"), len(expectedContent))
		if !ok {
			http.Error(w, "invalid range", http.StatusBadRequest)
			return
		}

		rangeRequests.Add(1)

		w.Header().Set("Content-Range", fmt.Sprintf(
			"bytes %d-%d/%d",
			start,
			end,
			len(expectedContent),
		))
		w.Header().Set("Content-Length", fmt.Sprint(end-start+1))
		w.WriteHeader(http.StatusPartialContent)
		_, _ = w.Write(expectedContent[start : end+1])
	}))
	defer server.Close()

	manager := newRangeTestManager(t)

	downloadID, err := manager.AddDownload(server.URL + "/range-test.bin")
	if err != nil {
		t.Fatalf("failed to add download: %v", err)
	}

	waitForDownloadCompletion(t, manager, downloadID, 30*time.Second)

	if rangeRequests.Load() < 2 {
		t.Fatalf(
			"expected multiple range requests, got %d",
			rangeRequests.Load(),
		)
	}

	download := getRangeTestDownload(t, manager, downloadID)

	if string(download.Info.State) != "completed" {
		t.Fatalf("expected completed state, got %s", download.Info.State)
	}

	actualContent, err := os.ReadFile(download.Info.FilePath)
	if err != nil {
		t.Fatalf("failed to read downloaded file: %v", err)
	}

	if !bytes.Equal(actualContent, expectedContent) {
		t.Fatal("downloaded file does not match expected content")
	}
}

func TestPauseResumeRangeDownload(t *testing.T) {
	expectedContent := bytes.Repeat([]byte("pause resume range integration test\n"), 512*1024)

	var (
		blockInitialRequests atomic.Bool
		rangeRequests        atomic.Int64
		cancelledRequests    atomic.Int64
	)

	blockInitialRequests.Store(true)

	started := make(chan struct{}, 32)
	cancelled := make(chan struct{}, 32)

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Accept-Ranges", "bytes")
		w.Header().Set("Content-Length", fmt.Sprint(len(expectedContent)))
		w.Header().Set("ETag", `"pause-resume-test"`)

		if r.Method == http.MethodHead {
			return
		}

		start, end, ok := parseTestRange(r.Header.Get("Range"), len(expectedContent))
		if !ok {
			http.Error(w, "invalid range", http.StatusBadRequest)
			return
		}

		// The initial metadata probe requests exactly byte 0.
		if start == 0 && end == 0 {
			w.Header().Set("Content-Range", fmt.Sprintf(
				"bytes 0-0/%d",
				len(expectedContent),
			))
			w.Header().Set("Content-Length", "1")
			w.WriteHeader(http.StatusPartialContent)
			_, _ = w.Write(expectedContent[:1])
			return
		}

		rangeRequests.Add(1)

		w.Header().Set("Content-Range", fmt.Sprintf(
			"bytes %d-%d/%d",
			start,
			end,
			len(expectedContent),
		))
		w.Header().Set("Content-Length", fmt.Sprint(end-start+1))
		w.WriteHeader(http.StatusPartialContent)

		// During the initial download, send some data and then wait
		// for the manager to cancel the request when pausing.
		if blockInitialRequests.Load() {
			partialSize := 64 * 1024
			if end-start+1 < partialSize {
				partialSize = end - start + 1
			}

			_, _ = w.Write(expectedContent[start : start+partialSize])

			if flusher, ok := w.(http.Flusher); ok {
				flusher.Flush()
			}

			select {
			case started <- struct{}{}:
			default:
			}

			<-r.Context().Done()

			cancelledRequests.Add(1)
			select {
			case cancelled <- struct{}{}:
			default:
			}

			return
		}

		_, _ = w.Write(expectedContent[start : end+1])
	}))
	defer server.Close()

	manager := newRangeTestManager(t)

	downloadID, err := manager.AddDownload(server.URL + "/pause-resume-test.bin")
	if err != nil {
		t.Fatalf("failed to add download: %v", err)
	}

	// Wait until the server has started sending an actual chunk.
	select {
	case <-started:
	case <-time.After(15 * time.Second):
		t.Fatal("timed out waiting for chunk download to start")
	}

	// Wait until the monitor has observed downloaded bytes.
	waitForRangeTestCondition(t, 10*time.Second, func() bool {
		progress, err := manager.GetProgress(downloadID)
		return err == nil && progress > 0
	})

	if err := manager.ToggleDownload(downloadID); err != nil {
		t.Fatalf("failed to pause download: %v", err)
	}

	// Allow subsequent requests to complete normally after resuming.
	blockInitialRequests.Store(false)

	// Confirm that the downloader actually cancelled its active requests.
	select {
	case <-cancelled:
	case <-time.After(10 * time.Second):
		t.Fatal("timed out waiting for chunk requests to be cancelled")
	}

	waitForRangeTestCondition(t, 10*time.Second, func() bool {
		download := getRangeTestDownloadWithoutFatal(manager, downloadID)
		return download != nil && string(download.Info.State) == "paused"
	})

	if err := manager.ToggleDownload(downloadID); err != nil {
		t.Fatalf("failed to resume download: %v", err)
	}

	waitForDownloadCompletion(t, manager, downloadID, 60*time.Second)

	download := getRangeTestDownload(t, manager, downloadID)

	if string(download.Info.State) != "completed" {
		t.Fatalf("expected completed state, got %s", download.Info.State)
	}

	actualContent, err := os.ReadFile(download.Info.FilePath)
	if err != nil {
		t.Fatalf("failed to read downloaded file: %v", err)
	}

	if !bytes.Equal(actualContent, expectedContent) {
		t.Fatal("downloaded file does not match expected content")
	}

	if rangeRequests.Load() == 0 {
		t.Fatal("expected range requests, got none")
	}

	if cancelledRequests.Load() == 0 {
		t.Fatal("expected at least one cancelled chunk request")
	}
}

func newRangeTestManager(t *testing.T) *downloadmanager.Manager {
	t.Helper()

	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))

	manager, err := downloadmanager.NewManager()
	if err != nil {
		t.Fatalf("failed to create download manager: %v", err)
	}
	t.Cleanup(manager.Shutdown)
	handleFileConflicts(t, manager)

	if err := os.MkdirAll(manager.GetConfig().DownloadDirectory, 0755); err != nil {
		t.Fatalf("failed to create download directory: %v", err)
	}

	return manager
}

func parseTestRange(header string, fileSize int) (int, int, bool) {
	var start, end int

	if _, err := fmt.Sscanf(header, "bytes=%d-%d", &start, &end); err != nil {
		return 0, 0, false
	}

	if start < 0 || end < start || end >= fileSize {
		return 0, 0, false
	}

	return start, end, true
}

func waitForDownloadCompletion(
	t *testing.T,
	manager *downloadmanager.Manager,
	downloadID int64,
	timeout time.Duration,
) {
	t.Helper()

	timer := time.NewTimer(timeout)
	defer timer.Stop()

	for {
		select {
		case event := <-manager.Events():
			if event.DownloadID != downloadID {
				continue
			}

			switch event.Type {
			case downloadmanager.DownloadEventCompleted:
				return
			case downloadmanager.DownloadEventFailed:
				t.Fatalf("download %d failed", downloadID)
			}

		case <-timer.C:
			t.Fatalf("timed out waiting for download %d to complete", downloadID)
		}
	}
}

func waitForRangeTestCondition(
	t *testing.T,
	timeout time.Duration,
	condition func() bool,
) {
	t.Helper()

	deadline := time.Now().Add(timeout)

	for time.Now().Before(deadline) {
		if condition() {
			return
		}

		time.Sleep(20 * time.Millisecond)
	}

	t.Fatal("timed out waiting for condition")
}

func getRangeTestDownload(
	t *testing.T,
	manager *downloadmanager.Manager,
	downloadID int64,
) downloadmanager.DownloadInfo {
	t.Helper()

	download := getRangeTestDownloadWithoutFatal(manager, downloadID)
	if download == nil {
		t.Fatalf("download %d not found", downloadID)
	}

	return *download
}

func getRangeTestDownloadWithoutFatal(
	manager *downloadmanager.Manager,
	downloadID int64,
) *downloadmanager.DownloadInfo {
	downloads, err := manager.GetDownloads()
	if err != nil {
		return nil
	}

	for i := range downloads {
		if downloads[i].Info.ID == downloadID {
			return &downloads[i]
		}
	}

	return nil
}
