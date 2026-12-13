package configmanager

import "time"

type Config struct {
	DownloadDirectory string

	MaxConnections         int
	MaxConcurrentDownloads int

	ResponseHeaderTimeout time.Duration
	LimiterBurst          int
	TorrentLimiterBurst   int

	InitialChunkSize int64
	MinChunkSize     int64
	MaxChunkSize     int64

	ProgressCheckpointSize int64

	HighLatencyThreshold time.Duration
	LowLatencyThreshold  time.Duration

	MetadataMaxAttempts    int
	MetadataRetryBaseDelay time.Duration
	MetadataRetryMaxDelay  time.Duration

	ChunkMaxAttempts    int
	ChunkRetryBaseDelay time.Duration
	ChunkRetryMaxDelay  time.Duration

	MonitorInterval     time.Duration
	SpeedSmoothingAlpha float64

	SpeedProfiles []SpeedProfile
}
