
package downloader

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetDownloadMetadataAttempt(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodHead:
			w.Header().Set("Content-Length", "123")
			w.Header().Set("Content-Disposition", `attachment; filename="file.zip"`)
			w.Header().Set("ETag", `"abc123"`)
			w.WriteHeader(http.StatusOK)

		case http.MethodGet:
			if r.Header.Get("Range") != "bytes=0-0" {
				t.Errorf("expected Range bytes=0-0, got %q", r.Header.Get("Range"))
			}

			w.Header().Set("Content-Range", "bytes 0-0/123")
			w.WriteHeader(http.StatusPartialContent)
			_, _ = w.Write([]byte("x"))
		}
	}))
	defer server.Close()

	d := &Downloader{client: server.Client()}

	metadata, err := d.getDownloadMetadataAttempt(t.Context(), RequestInfo{
		URL: server.URL,
	})
	if err != nil {
		t.Fatalf("getDownloadMetadataAttempt failed: %v", err)
	}

	if metadata.name != "file.zip" {
		t.Errorf("expected filename file.zip, got %q", metadata.name)
	}

	if metadata.size != 123 {
		t.Errorf("expected size 123, got %d", metadata.size)
	}

	if metadata.etag != `"abc123"` {
		t.Errorf("expected ETag abc123, got %q", metadata.etag)
	}

	if !metadata.rangeSupported {
		t.Error("expected range support")
	}
}

func TestGetDownloadMetadataWithoutRangeSupport(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodHead:
			w.WriteHeader(http.StatusMethodNotAllowed)

		case http.MethodGet:
			w.Header().Set("Content-Length", "5")
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write([]byte("hello"))
		}
	}))
	defer server.Close()

	d := &Downloader{client: server.Client()}

	metadata, err := d.getDownloadMetadataAttempt(t.Context(), RequestInfo{
		URL: server.URL,
	})
	if err != nil {
		t.Fatalf("getDownloadMetadataAttempt failed: %v", err)
	}

	if metadata.size != 5 {
		t.Errorf("expected size 5, got %d", metadata.size)
	}

	if metadata.rangeSupported {
		t.Error("expected range support to be false")
	}
}

func TestGetDownloadMetadataInvalidContentRange(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Method {
		case http.MethodHead:
			w.Header().Set("Content-Length", "10")
			w.WriteHeader(http.StatusOK)

		case http.MethodGet:
			w.Header().Set("Content-Range", "bytes 1-2/10")
			w.WriteHeader(http.StatusPartialContent)
			_, _ = w.Write([]byte("ab"))
		}
	}))
	defer server.Close()

	d := &Downloader{client: server.Client()}

	metadata, err := d.getDownloadMetadataAttempt(t.Context(), RequestInfo{
		URL: server.URL,
	})
	if err != nil {
		t.Fatalf("getDownloadMetadataAttempt failed: %v", err)
	}

	if metadata.rangeSupported {
		t.Error("expected invalid Content-Range to disable range support")
	}

	if metadata.size != 10 {
		t.Errorf("expected size 10, got %d", metadata.size)
	}
}

func TestParseContentRangeTotal(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  int64
		ok    bool
	}{
		{"valid", "bytes 0-0/123", 123, true},
		{"unknown total", "bytes 0-0/*", -1, false},
		{"missing total", "bytes 0-0", -1, false},
		{"invalid total", "bytes 0-0/abc", -1, false},
		{"negative total", "bytes 0-0/-1", -1, false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			got, ok := parseContentRangeTotal(test.value)

			if got != test.want || ok != test.ok {
				t.Errorf("expected (%d, %v), got (%d, %v)",
					test.want, test.ok, got, ok)
			}
		})
	}
}

func TestVerifyContentRange(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  bool
	}{
		{"valid", "bytes 0-0/123", true},
		{"valid with whitespace", " bytes 0-0/123 ", true},
		{"wrong start", "bytes 1-1/123", false},
		{"wrong end", "bytes 0-1/123", false},
		{"missing total", "bytes 0-0", false},
		{"invalid format", "invalid", false},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := verifyContentRange(test.value); got != test.want {
				t.Errorf("expected %v, got %v", test.want, got)
			}
		})
	}
}
