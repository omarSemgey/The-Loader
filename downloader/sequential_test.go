package downloader

import (
	"bytes"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"sync/atomic"
	"testing"
	"time"

	"github.com/omarSemgey/The-Loader/limiter"
	"github.com/omarSemgey/The-Loader/monitor"
)

func TestSequentialRetryRewindsFile(t *testing.T) {
	content := bytes.Repeat([]byte("sequential retry test\n"), 1000)

	var requests atomic.Int32

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Length", strconv.Itoa(len(content)))

		if requests.Add(1) == 1 {
			w.Write(content[:len(content)/2])
			w.(http.Flusher).Flush()
			panic(http.ErrAbortHandler)
		}

		w.Write(content)
	}))
	defer server.Close()

	d := &Downloader{
		client:       server.Client(),
		monitor:      &monitor.Monitor{},
		speedLimiter: limiter.New(64 * 1024),
		config: DownloaderConfig{
			ChunkRetry: RetryPolicy{MaxAttempts: 3, BaseDelay: time.Millisecond, MaxDelay: time.Millisecond},
		},
	}

	filePath := filepath.Join(t.TempDir(), "file.bin")

	file, err := os.Create(filePath)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	err = d.startSequentialDownload(t.Context(), 1, RequestInfo{URL: server.URL}, file)
	if err != nil {
		t.Fatalf("startSequentialDownload failed: %v", err)
	}

	got, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatal(err)
	}

	if !bytes.Equal(got, content) {
		t.Errorf("expected %d bytes of intact content, got %d bytes", len(content), len(got))
	}

	if requests.Load() != 2 {
		t.Errorf("expected 2 requests, got %d", requests.Load())
	}
}
