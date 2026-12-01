package integration_test

import (
	"bytes"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/omarSemgey/The-Loader/downloadmanager"
)

func TestDownloadRecoversFromTransientFailure(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_DATA_HOME", filepath.Join(home, ".local", "share"))

	expectedContent := bytes.Repeat(
		[]byte("The-Loader failure recovery integration test.\n"),
		64*1024,
	)

	var failedOnce atomic.Bool
	var failedRequests atomic.Int32
	var successfulRangeRequests atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Accept-Ranges", "bytes")
		w.Header().Set("Content-Length", strconv.Itoa(len(expectedContent)))
		w.Header().Set("ETag", `"integration-test"`)

		if r.Method == http.MethodHead {
			return
		}

		if r.Method != http.MethodGet {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}

		rangeHeader := r.Header.Get("Range")

		if rangeHeader == "" {
			http.Error(w, "range request required", http.StatusBadRequest)
			return
		}

		// Parse the requested byte range.
		var start, end int
		if _, err := fmt.Sscanf(rangeHeader, "bytes=%d-%d", &start, &end); err != nil {
			http.Error(w, "invalid range", http.StatusBadRequest)
			return
		}

		if start < 0 || end < start || end >= len(expectedContent) {
			http.Error(w, "range not satisfiable", http.StatusRequestedRangeNotSatisfiable)
			return
		}

		// Metadata retrieval probes the server with bytes=0-0.
		// Respond successfully without counting this as a download attempt.
		if rangeHeader == "bytes=0-0" {
			w.Header().Set("Content-Range", fmt.Sprintf(
				"bytes 0-0/%d", len(expectedContent),
			))
			w.Header().Set("Content-Length", "1")
			w.WriteHeader(http.StatusPartialContent)
			_, _ = w.Write(expectedContent[:1])
			return
		}

		// Fail exactly one actual chunk request.
		if failedOnce.CompareAndSwap(false, true) {
			failedRequests.Add(1)
			http.Error(w, "temporary server failure", http.StatusServiceUnavailable)
			return
		}

		successfulRangeRequests.Add(1)

		w.Header().Set("Content-Range", fmt.Sprintf(
			"bytes %d-%d/%d",
			start,
			end,
			len(expectedContent),
		))
		w.Header().Set("Content-Length", strconv.Itoa(end-start+1))

		w.WriteHeader(http.StatusPartialContent)
		_, _ = w.Write(expectedContent[start : end+1])
	}))
	defer server.Close()

	manager, err := downloadmanager.NewManager()
	if err != nil {
		t.Fatalf("failed to create download manager: %v", err)
	}
	t.Cleanup(manager.Shutdown)
	handleFileConflicts(t, manager)

	downloadID, err := manager.AddDownload(server.URL + "/failure-recovery.bin")
	if err != nil {
		t.Fatalf("AddDownload failed: %v", err)
	}

	if downloadID == 0 {
		t.Fatal("expected a valid download ID")
	}

	waitForDownloadCompletion(t, manager, downloadID, 60*time.Second)

	if got := failedRequests.Load(); got != 1 {
		t.Fatalf("expected exactly 1 injected failure, got %d", got)
	}

	if got := successfulRangeRequests.Load(); got == 0 {
		t.Fatal("expected successful range requests after the failure")
	}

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
		t.Fatal("downloaded file contents do not match")
	}

	if strings.Contains(string(actualContent), "temporary server failure") {
		t.Fatal("temporary error response was written into the downloaded file")
	}
}
