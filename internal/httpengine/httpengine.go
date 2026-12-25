package httpengine

import (
	"crypto/tls"
	"net/http"
	"sync"
	"time"

	"github.com/omarSemgey/The-Loader/internal/database"
	"github.com/omarSemgey/The-Loader/internal/limiter"
	"github.com/omarSemgey/The-Loader/internal/monitor"
)

type Config struct {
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

type Engine struct {
	db                 *database.Store
	client             *http.Client
	activeDownloads    map[int64]activeDownload
	activeDownloadsMu  sync.Mutex
	monitor            *monitor.Monitor
	scheduler          *scheduler
	speedLimiter       *limiter.Limiter
	config             Config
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

func New(db *database.Store, downloadMonitor *monitor.Monitor, Config Config, speedLimiter *limiter.Limiter) *Engine {
	return &Engine{
		db:              db,
		client:          newHTTPClient(Config.ResponseHeaderTimeout, Config.MaxConcurrentDownloads, Config.MaxConnections),
		activeDownloads: make(map[int64]activeDownload),
		monitor:         downloadMonitor,
		scheduler:       newScheduler(Config.MaxConcurrentDownloads),
		config:          Config,
		speedLimiter:    speedLimiter,
		Credentials:     &CredentialStore{},
	}
}
