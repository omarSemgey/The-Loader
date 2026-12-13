package gui

import (
	"testing"
	"time"

	"github.com/omarSemgey/The-Loader/configmanager"
)

func TestConvertSettingValue(t *testing.T) {
	tests := []struct {
		name    string
		spec    settingSpec
		value   string
		want    string
		wantErr bool
	}{
		{
			name:  "no conversion",
			spec:  settingSpec{scale: 0},
			value: "hello",
			want:  "hello",
		},
		{
			name:  "scale one",
			spec:  settingSpec{scale: 1},
			value: "123",
			want:  "123",
		},
		{
			name:  "KiB to bytes",
			spec:  settingSpec{unit: unitKiB, scale: kibibytesToBytes},
			value: "1.5",
			want:  "1536",
		},
		{
			name:  "seconds to milliseconds",
			spec:  settingSpec{unit: unitSeconds, scale: secondsToMilliseconds},
			value: "1.5",
			want:  "1500",
		},
		{
			name:  "round fractional result",
			spec:  settingSpec{scale: secondsToMilliseconds},
			value: "1.2345",
			want:  "1235",
		},
		{
			name:    "invalid number",
			spec:    settingSpec{unit: unitKiB, scale: kibibytesToBytes},
			value:   "abc",
			wantErr: true,
		},
		{
			name:    "NaN",
			spec:    settingSpec{unit: unitKiB, scale: kibibytesToBytes},
			value:   "NaN",
			wantErr: true,
		},
		{
			name:    "positive infinity",
			spec:    settingSpec{unit: unitKiB, scale: kibibytesToBytes},
			value:   "+Inf",
			wantErr: true,
		},
		{
			name:    "overflow",
			spec:    settingSpec{scale: kibibytesToBytes},
			value:   "1e+300",
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := convertSettingValue(tt.spec, tt.value)

			if (err != nil) != tt.wantErr {
				t.Fatalf("convertSettingValue() error = %v, wantErr %v", err, tt.wantErr)
			}

			if err == nil && got != tt.want {
				t.Errorf("convertSettingValue() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestSettingsGroups(t *testing.T) {
	config := configmanager.Config{
		DownloadDirectory:      "/downloads",
		MaxConnections:         8,
		MaxConcurrentDownloads: 3,
		ResponseHeaderTimeout:  20 * time.Second,
		LimiterBurst:           512 * 1024,
		TorrentLimiterBurst:    256 * 1024,

		InitialChunkSize:       4 * 1024 * 1024,
		MinChunkSize:           1024 * 1024,
		MaxChunkSize:           16 * 1024 * 1024,
		ProgressCheckpointSize: 256 * 1024,
		HighLatencyThreshold:   300 * time.Millisecond,
		LowLatencyThreshold:    100 * time.Millisecond,

		MetadataMaxAttempts:    3,
		MetadataRetryBaseDelay: 500 * time.Millisecond,
		MetadataRetryMaxDelay:  5 * time.Second,

		ChunkMaxAttempts:    5,
		ChunkRetryBaseDelay: time.Second,
		ChunkRetryMaxDelay:  30 * time.Second,

		MonitorInterval:     time.Second,
		SpeedSmoothingAlpha: 0.3,
	}

	groups := settingsGroups(config)

	if len(groups) != 6 {
		t.Fatalf("expected 6 settings groups, got %d", len(groups))
	}

	expected := map[string]string{
		"download_directory":        "/downloads",
		"max_connections":           "8",
		"max_concurrent_downloads":  "3",
		"response_header_timeout":   "20",
		"limiter_burst":             "512",
		"initial_chunk_size":        "4096",
		"min_chunk_size":            "1024",
		"max_chunk_size":            "16384",
		"progress_checkpoint_size":  "256",
		"high_latency_threshold":    "0.3",
		"low_latency_threshold":     "0.1",
		"metadata_max_attempts":     "3",
		"metadata_retry_base_delay": "0.5",
		"metadata_retry_max_delay":  "5",
		"chunk_max_attempts":        "5",
		"chunk_retry_base_delay":    "1",
		"chunk_retry_max_delay":     "30",
		"monitor_interval":          "1",
		"speed_smoothing_alpha":     "0.3",
		"torrent_limiter_burst":     "256",
	}

	found := make(map[string]bool)

	for _, group := range groups {
		for _, spec := range group.settings {
			want, exists := expected[spec.key]
			if !exists {
				t.Errorf("unexpected setting key %q", spec.key)
				continue
			}

			if spec.value != want {
				t.Errorf("%s: expected %q, got %q",
					spec.key, want, spec.value)
			}

			if found[spec.key] {
				t.Errorf("duplicate setting key %q", spec.key)
			}

			found[spec.key] = true
		}
	}

	for key := range expected {
		if !found[key] {
			t.Errorf("missing setting key %q", key)
		}
	}
}
