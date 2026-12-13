package configmanager

import (
	"testing"
	"time"
)

func copyDefaultValues() map[string]string {
	values := make(map[string]string, len(defaultValues))

	for key, value := range defaultValues {
		values[key] = value
	}

	return values
}

func TestParseConfig(t *testing.T) {
	manager := &ConfigManager{}
	config, err := manager.parseConfig(copyDefaultValues())

	if err != nil {
		t.Fatalf("parseConfig failed: %v", err)
	}

	if config.MaxConnections != 8 {
		t.Errorf("expected 8 connections, got %d", config.MaxConnections)
	}

	if config.ResponseHeaderTimeout != 20*time.Second {
		t.Errorf("unexpected response header timeout: %v", config.ResponseHeaderTimeout)
	}

	if config.MonitorInterval != time.Second {
		t.Errorf("unexpected monitor interval: %v", config.MonitorInterval)
	}

	if config.SpeedSmoothingAlpha != 0.3 {
		t.Errorf("expected alpha 0.3, got %f", config.SpeedSmoothingAlpha)
	}

	if config.TorrentLimiterBurst != 262144 {
		t.Errorf("expected torrent limiter burst 262144, got %d", config.TorrentLimiterBurst)
	}
}

func TestParseConfigInvalidInteger(t *testing.T) {
	values := copyDefaultValues()
	values["max_connections"] = "abc"

	_, err := (&ConfigManager{}).parseConfig(values)

	if err == nil {
		t.Fatal("expected parsing error")
	}
}

func TestParseConfigEmptyDownloadDirectory(t *testing.T) {
	values := copyDefaultValues()
	values["download_directory"] = ""

	_, err := (&ConfigManager{}).parseConfig(values)

	if err == nil {
		t.Fatal("expected parsing error")
	}
}

func TestParseConfigMissingValue(t *testing.T) {
	values := copyDefaultValues()
	delete(values, "max_connections")

	_, err := (&ConfigManager{}).parseConfig(values)

	if err == nil {
		t.Fatal("expected parsing error")
	}
}
