package downloader

import (
	"crypto/tls"
	"net/http"
	"sync"
	"time"

	"github.com/omarSemgey/The-Loader/database"
	"github.com/omarSemgey/The-Loader/limiter"
	"github.com/omarSemgey/The-Loader/monitor"
)

type DownloaderConfig struct {
	DownloadDirectory string

	MaxConnections         int
	MaxConcurrentDownloads int
	ResponseHeaderTimeout  time.Duration
	LimiterBurst           int

	InitialChunkSize int64
	MinChunkSize     int64
	MaxChunkSize     int64

	ProgressCheckpointSize int64

	HighLatencyThreshold time.Duration
	LowLatencyThreshold  time.Duration

	MetadataRetry RetryPolicy
	ChunkRetry    RetryPolicy
}

type Downloader struct {
	db                 *database.Store
	client             *http.Client
	activeDownloads    map[int64]activeDownload
	activeDownloadsMu  sync.Mutex
	monitor            *monitor.Monitor
	scheduler          *scheduler
	speedLimiter       *limiter.Limiter
	config             DownloaderConfig
	Credentials        *CredentialStore
	onDownloadFinished DownloadFinishedCallback
	workers            sync.WaitGroup
	onFileConflict     FileConflictHandler
	ShuttingDown       bool
}

func newHTTPClient(timeout time.Duration, maxConcurrentDownloads int, maxConnections int) *http.Client {
	transport := http.DefaultTransport.(*http.Transport).Clone()
	transport.ResponseHeaderTimeout = timeout
	transport.ForceAttemptHTTP2 = false
	transport.TLSNextProto = map[string]func(string, *tls.Conn) http.RoundTripper{}
	transport.TLSClientConfig = &tls.Config{NextProtos: []string{"http/1.1"}}
	idleConnections := max(2, maxConnections*maxConcurrentDownloads)
	transport.MaxIdleConnsPerHost = idleConnections
	transport.MaxIdleConns = max(transport.MaxIdleConns, idleConnections)
	return &http.Client{Transport: transport}
}

func NewDownloader(db *database.Store, downloadMonitor *monitor.Monitor, downloaderConfig DownloaderConfig, speedLimiter *limiter.Limiter) *Downloader {
	return &Downloader{
		db:              db,
		client:          newHTTPClient(downloaderConfig.ResponseHeaderTimeout, downloaderConfig.MaxConcurrentDownloads, downloaderConfig.MaxConnections),
		activeDownloads: make(map[int64]activeDownload),
		monitor:         downloadMonitor,
		scheduler:       newScheduler(downloaderConfig.MaxConcurrentDownloads),
		config:          downloaderConfig,
		speedLimiter:    speedLimiter,
		Credentials:     &CredentialStore{},
	}
}
