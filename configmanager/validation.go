package configmanager

import (
	"errors"
	"fmt"
)

func validateConfig(config Config) error {
	var problems []error

	requirePositive := func(name string, value int64) {
		if value <= 0 {
			problems = append(problems, fmt.Errorf("%s must be greater than zero", name))
		}
	}

	requirePositive("max_connections", int64(config.MaxConnections))
	requirePositive("max_concurrent_downloads", int64(config.MaxConcurrentDownloads))
	requirePositive("limiter_burst", int64(config.LimiterBurst))
	requirePositive("torrent_limiter_burst", int64(config.TorrentLimiterBurst))
	requirePositive("min_chunk_size", config.MinChunkSize)
	requirePositive("monitor_interval", int64(config.MonitorInterval))
	requirePositive("metadata_max_attempts", int64(config.MetadataMaxAttempts))
	requirePositive("metadata_retry_base_delay", int64(config.MetadataRetryBaseDelay))
	requirePositive("chunk_max_attempts", int64(config.ChunkMaxAttempts))
	requirePositive("chunk_retry_base_delay", int64(config.ChunkRetryBaseDelay))
	requirePositive("progress_checkpoint_size", config.ProgressCheckpointSize)

	if config.MaxChunkSize < config.MinChunkSize {
		problems = append(problems, errors.New("max_chunk_size cannot be smaller than min_chunk_size"))
	}

	if config.MetadataRetryMaxDelay < config.MetadataRetryBaseDelay {
		problems = append(problems, errors.New("metadata_retry_max_delay cannot be smaller than metadata_retry_base_delay"))
	}

	if config.ChunkRetryMaxDelay < config.ChunkRetryBaseDelay {
		problems = append(problems, errors.New("chunk_retry_max_delay cannot be smaller than chunk_retry_base_delay"))
	}

	if config.SpeedSmoothingAlpha <= 0 || config.SpeedSmoothingAlpha > 1 {
		problems = append(problems, errors.New("speed_smoothing_alpha must be between 0 (exclusive) and 1"))
	}

	return errors.Join(problems...)
}
