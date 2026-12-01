package gui

import "testing"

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
