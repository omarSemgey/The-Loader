package configmanager

import (
	"testing"
	"time"
)

func validTestConfig() Config {
	return Config{
		MaxConnections:         8,
		MaxConcurrentDownloads: 3,
		LimiterBurst:           512000,
		MinChunkSize:           1048576,
		MaxChunkSize:           16777216,
		ProgressCheckpointSize: 1048576,
		MonitorInterval:        time.Second,
		MetadataMaxAttempts:    3,
		MetadataRetryBaseDelay: 500 * time.Millisecond,
		MetadataRetryMaxDelay:  5 * time.Second,
		ChunkMaxAttempts:       5,
		ChunkRetryBaseDelay:    time.Second,
		ChunkRetryMaxDelay:     30 * time.Second,
		SpeedSmoothingAlpha:    0.3,
	}
}

func TestValidateConfig(t *testing.T) {
	if err := validateConfig(validTestConfig()); err != nil {
		t.Fatalf("expected valid config, got: %v", err)
	}
}

func TestValidateConfigNonPositiveValues(t *testing.T) {
	tests := []struct {
		name string
		edit func(*Config)
	}{
		{"max connections", func(c *Config) { c.MaxConnections = 0 }},
		{"max concurrent downloads", func(c *Config) { c.MaxConcurrentDownloads = 0 }},
		{"limiter burst", func(c *Config) { c.LimiterBurst = 0 }},
		{"torrent limiter burst", func(c *Config) { c.TorrentLimiterBurst = 0 }},
		{"min chunk size", func(c *Config) { c.MinChunkSize = 0 }},
		{"monitor interval", func(c *Config) { c.MonitorInterval = 0 }},
		{"metadata attempts", func(c *Config) { c.MetadataMaxAttempts = 0 }},
		{"metadata retry delay", func(c *Config) { c.MetadataRetryBaseDelay = 0 }},
		{"chunk attempts", func(c *Config) { c.ChunkMaxAttempts = 0 }},
		{"chunk retry delay", func(c *Config) { c.ChunkRetryBaseDelay = 0 }},
		{"progress checkpoint size", func(c *Config) { c.ProgressCheckpointSize = 0 }},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			config := validTestConfig()
			test.edit(&config)

			if err := validateConfig(config); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestValidateConfigInvalidChunkSizes(t *testing.T) {
	config := validTestConfig()
	config.MaxChunkSize = config.MinChunkSize - 1

	if err := validateConfig(config); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestValidateConfigInvalidMetadataRetryDelay(t *testing.T) {
	config := validTestConfig()
	config.MetadataRetryMaxDelay = config.MetadataRetryBaseDelay - 1

	if err := validateConfig(config); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestValidateConfigInvalidChunkRetryDelay(t *testing.T) {
	config := validTestConfig()
	config.ChunkRetryMaxDelay = config.ChunkRetryBaseDelay - 1

	if err := validateConfig(config); err == nil {
		t.Fatal("expected validation error")
	}
}

func TestValidateConfigInvalidSpeedSmoothingAlpha(t *testing.T) {
	tests := []float64{0, -0.1, 1.1}

	for _, alpha := range tests {
		t.Run("alpha", func(t *testing.T) {
			config := validTestConfig()
			config.SpeedSmoothingAlpha = alpha

			if err := validateConfig(config); err == nil {
				t.Fatalf("expected error for alpha %f", alpha)
			}
		})
	}
}
