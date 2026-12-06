package gui

import (
	"testing"
	"time"
)

func TestFormatSpeed(t *testing.T) {
	tests := []struct {
		name  string
		speed int64
		want  string
	}{
		{"bytes", 512, "512 B/s"},
		{"kilobytes", 1024, "1.00 KB/s"},
		{"fractional kilobytes", 1536, "1.50 KB/s"},
		{"megabytes", 1024 * 1024, "1.00 MB/s"},
		{"fractional megabytes", 1572864, "1.50 MB/s"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := formatSpeed(tt.speed); got != tt.want {
				t.Errorf("formatSpeed(%d) = %q, want %q", tt.speed, got, tt.want)
			}
		})
	}
}

func TestFormatMaxDownloadSpeed(t *testing.T) {
	tests := []struct {
		name  string
		speed int64
		want  string
	}{
		{"zero means unlimited", 0, "Unlimited"},
		{"negative means unlimited", -1, "Unlimited"},
		{"positive speed", 1024, "1.00 KB/s"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := formatMaxDownloadSpeed(tt.speed); got != tt.want {
				t.Errorf("formatMaxDownloadSpeed(%d) = %q, want %q", tt.speed, got, tt.want)
			}
		})
	}
}

func TestFormatBytes(t *testing.T) {
	tests := []struct {
		name  string
		bytes int64
		want  string
	}{
		{"bytes", 512, "512 B"},
		{"bytes", -1, "unknown"},
		{"kilobytes", 1024, "1.00 KB"},
		{"fractional kilobytes", 1536, "1.50 KB"},
		{"megabytes", 1024 * 1024, "1.00 MB"},
		{"fractional megabytes", 1572864, "1.50 MB"},
		{"gigabytes", 1024 * 1024 * 1024, "1.00 GB"},
		{"terabytes", 1024 * 1024 * 1024 * 1024, "1.00 TB"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := formatBytes(tt.bytes); got != tt.want {
				t.Errorf("formatBytes(%d) = %q, want %q",
					tt.bytes, got, tt.want)
			}
		})
	}
}

func TestFormatETA(t *testing.T) {
    tests := []struct {
        name string
        eta  time.Duration
        want string
    }{
        {"seconds", 45 * time.Second, "45s left"},
        {"minutes", 2*time.Minute + 30*time.Second, "2m 30s left"},
        {"hours", 2*time.Hour + 15*time.Minute, "2h 15m left"},
        {"days", 2*24*time.Hour + 8*time.Hour, "2d 8h left"},
        {"weeks", 3*7*24*time.Hour + 2*24*time.Hour, "3w 2d left"},
        {"zero", 0, "0s left"},
        {"negative", -time.Second, "0s left"},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            if got := formatETA(tt.eta); got != tt.want {
                t.Errorf("formatETA(%v) = %q, want %q", tt.eta, got, tt.want)
            }
        })
    }
}