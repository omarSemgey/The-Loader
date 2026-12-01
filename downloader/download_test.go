package downloader

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/omarSemgey/The-Loader/database"
)

func TestCalculateChunkSize(t *testing.T) {
	tests := []struct {
		name         string
		config       DownloaderConfig
		partSize     int64
		responseTime time.Duration
		want         int64
	}{
		{
			name: "normal latency",
			config: DownloaderConfig{
				InitialChunkSize:     1024,
				MinChunkSize:         256,
				MaxChunkSize:         4096,
				HighLatencyThreshold: time.Second,
				LowLatencyThreshold:  100 * time.Millisecond,
			},
			partSize:     10000,
			responseTime: 500 * time.Millisecond,
			want:         1024,
		},
		{
			name: "high latency",
			config: DownloaderConfig{
				InitialChunkSize:     1024,
				MinChunkSize:         256,
				MaxChunkSize:         4096,
				HighLatencyThreshold: time.Second,
				LowLatencyThreshold:  100 * time.Millisecond,
			},
			partSize:     10000,
			responseTime: 2 * time.Second,
			want:         2048,
		},
		{
			name: "low latency",
			config: DownloaderConfig{
				InitialChunkSize:     1024,
				MinChunkSize:         256,
				MaxChunkSize:         4096,
				HighLatencyThreshold: time.Second,
				LowLatencyThreshold:  100 * time.Millisecond,
			},
			partSize:     10000,
			responseTime: 50 * time.Millisecond,
			want:         512,
		},
		{
			name: "maximum limit",
			config: DownloaderConfig{
				InitialChunkSize:     4096,
				MinChunkSize:         256,
				MaxChunkSize:         4096,
				HighLatencyThreshold: time.Second,
				LowLatencyThreshold:  100 * time.Millisecond,
			},
			partSize:     10000,
			responseTime: 2 * time.Second,
			want:         4096,
		},
		{
			name: "minimum limit",
			config: DownloaderConfig{
				InitialChunkSize:     256,
				MinChunkSize:         256,
				MaxChunkSize:         4096,
				HighLatencyThreshold: time.Second,
				LowLatencyThreshold:  100 * time.Millisecond,
			},
			partSize:     10000,
			responseTime: 50 * time.Millisecond,
			want:         256,
		},
		{
			name: "smaller than chunk size",
			config: DownloaderConfig{
				InitialChunkSize:     1024,
				MinChunkSize:         256,
				MaxChunkSize:         4096,
				HighLatencyThreshold: time.Second,
				LowLatencyThreshold:  100 * time.Millisecond,
			},
			partSize:     300,
			responseTime: 500 * time.Millisecond,
			want:         300,
		},
		{
			name: "zero part size",
			config: DownloaderConfig{
				InitialChunkSize:     1024,
				MinChunkSize:         256,
				MaxChunkSize:         4096,
				HighLatencyThreshold: time.Second,
				LowLatencyThreshold:  100 * time.Millisecond,
			},
			partSize:     0,
			responseTime: 500 * time.Millisecond,
			want:         0,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			d := &Downloader{config: test.config}

			got := d.calculateChunkSize(test.partSize, test.responseTime)

			if got != test.want {
				t.Errorf("expected %d, got %d", test.want, got)
			}
		})
	}
}

func TestValidateContentRange(t *testing.T) {
	d := &Downloader{}

	tests := []struct {
		name         string
		contentRange string
		start        int64
		end          int64
		total        int64
		wantErr      bool
	}{
		{"valid range", "bytes 0-99/1000", 0, 99, 1000, false},
		{"wrong start", "bytes 1-99/1000", 0, 99, 1000, true},
		{"wrong end", "bytes 0-98/1000", 0, 99, 1000, true},
		{"wrong total", "bytes 0-99/2000", 0, 99, 1000, true},
		{"invalid format", "invalid", 0, 99, 1000, true},
		{"missing total", "bytes 0-99/*", 0, 99, 1000, true},
		{"empty header", "", 0, 99, 1000, true},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := &http.Response{
				Header: http.Header{
					"Content-Range": []string{test.contentRange},
				},
			}

			err := d.validateContentRange(
				response,
				test.start,
				test.end,
				test.total,
			)

			if test.wantErr {
				if !errors.Is(err, ErrBadRange) {
					t.Errorf("expected ErrBadRange, got %v", err)
				}
			} else if err != nil {
				t.Errorf("expected no error, got %v", err)
			}
		})
	}
}

func TestDownloadPartInvalidChunkSize(t *testing.T) {
	d := &Downloader{}

	download := database.Download{
		ID:        1,
		ChunkSize: 0,
	}

	part := database.DownloadPart{
		ID:            1,
		CurrentOffset: 0,
		EndOffset:     100,
	}

	err := d.downloadPart(
		t.Context(),
		download,
		part,
		RequestInfo{},
		nil,
	)

	if err == nil {
		t.Fatal("expected invalid chunk size error")
	}
}
