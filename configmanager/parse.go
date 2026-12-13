package configmanager

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type valueParser struct {
	values map[string]string
	err    error
}

func (parser *valueParser) fail(key string, err error) {
	if parser.err == nil {
		parser.err = fmt.Errorf("parse %s: %w", key, err)
	}
}

func (parser *valueParser) nonEmptyText(key string) string {
	value := parser.values[key]
	if strings.TrimSpace(value) == "" {
		parser.fail(key, errors.New("value cannot be empty"))
	}
	return value
}

func (parser *valueParser) integer(key string) int {
	number, err := strconv.Atoi(parser.values[key])
	if err != nil {
		parser.fail(key, err)
	}
	return number
}

func (parser *valueParser) integer64(key string) int64 {
	number, err := strconv.ParseInt(parser.values[key], 10, 64)
	if err != nil {
		parser.fail(key, err)
	}
	return number
}

func (parser *valueParser) float(key string) float64 {
	number, err := strconv.ParseFloat(parser.values[key], 64)
	if err != nil {
		parser.fail(key, err)
	}
	return number
}

func (parser *valueParser) duration(key string, unit time.Duration) time.Duration {
	return time.Duration(parser.integer64(key)) * unit
}

func (c *ConfigManager) parseConfig(values map[string]string) (Config, error) {
	parser := valueParser{values: values}

	config := Config{
		DownloadDirectory: parser.nonEmptyText("download_directory"),

		MaxConnections:         parser.integer("max_connections"),
		MaxConcurrentDownloads: parser.integer("max_concurrent_downloads"),

		ResponseHeaderTimeout: parser.duration("response_header_timeout", time.Second),
		LimiterBurst:          parser.integer("limiter_burst"),
		TorrentLimiterBurst:   parser.integer("torrent_limiter_burst"),

		InitialChunkSize: parser.integer64("initial_chunk_size"),
		MinChunkSize:     parser.integer64("min_chunk_size"),
		MaxChunkSize:     parser.integer64("max_chunk_size"),

		ProgressCheckpointSize: parser.integer64("progress_checkpoint_size"),

		HighLatencyThreshold: parser.duration("high_latency_threshold", time.Millisecond),
		LowLatencyThreshold:  parser.duration("low_latency_threshold", time.Millisecond),

		MetadataMaxAttempts:    parser.integer("metadata_max_attempts"),
		MetadataRetryBaseDelay: parser.duration("metadata_retry_base_delay", time.Millisecond),
		MetadataRetryMaxDelay:  parser.duration("metadata_retry_max_delay", time.Millisecond),

		ChunkMaxAttempts:    parser.integer("chunk_max_attempts"),
		ChunkRetryBaseDelay: parser.duration("chunk_retry_base_delay", time.Millisecond),
		ChunkRetryMaxDelay:  parser.duration("chunk_retry_max_delay", time.Millisecond),

		MonitorInterval:     parser.duration("monitor_interval", time.Millisecond),
		SpeedSmoothingAlpha: parser.float("speed_smoothing_alpha"),
	}

	if parser.err != nil {
		return Config{}, parser.err
	}

	return config, nil
}
