package configmanager

import (
	"os"
	"path/filepath"
)

var homeDirectory, _ = os.UserHomeDir()

var defaultValues = map[string]string{
	"download_directory": filepath.Join(homeDirectory, "Downloads"),

	"max_connections":          "8",
	"max_concurrent_downloads": "3",

	"response_header_timeout": "20",
	"limiter_burst":           "512000",
	"torrent_limiter_burst":   "262144",

	"initial_chunk_size": "4194304",
	"min_chunk_size":     "1048576",
	"max_chunk_size":     "16777216",

	"progress_checkpoint_size": "1048576",

	"high_latency_threshold": "300",
	"low_latency_threshold":  "150",

	"metadata_max_attempts":     "3",
	"metadata_retry_base_delay": "500",
	"metadata_retry_max_delay":  "5000",

	"chunk_max_attempts":     "5",
	"chunk_retry_base_delay": "1000",
	"chunk_retry_max_delay":  "30000",

	"monitor_interval":      "1000",
	"speed_smoothing_alpha": "0.3",
}
