package torrentengine

import (
	"log/slog"
	"sync"

	"github.com/anacrolix/torrent"
	"github.com/anacrolix/torrent/metainfo"
	"github.com/anacrolix/torrent/storage"
	"github.com/omarSemgey/The-Loader/internal/database"
	"github.com/omarSemgey/The-Loader/internal/limiter"
	"github.com/omarSemgey/The-Loader/internal/monitor"
)

type Config struct {
	DownloadDirectory string
}

type Engine struct {
	client       *torrent.Client
	db           *database.Store
	monitor      *monitor.Monitor
	hashesMu     sync.Mutex
	hashes       map[int64]metainfo.Hash
	Config       Config
	onFinished   func(id int64, completed bool)
	fileStorage  storage.ClientImplCloser
	clientMu     sync.Mutex
	clientConfig *torrent.ClientConfig
}

func New(Config Config, db *database.Store, monitor *monitor.Monitor, speedLimiter *limiter.Limiter) (*Engine, error) {
	clientConfig := torrent.NewDefaultClientConfig()

	fileStorage := storage.NewFileOpts(storage.NewFileClientOpts{
		ClientBaseDir: Config.DownloadDirectory,
		KeepFileModes: true,
	})

	clientConfig.DefaultStorage = fileStorage
	clientConfig.DownloadRateLimiter = speedLimiter.Rate()
	clientConfig.NoUpload = true

	return &Engine{
		clientConfig: clientConfig,
		fileStorage:  fileStorage,
		db:           db,
		monitor:      monitor,
		hashes:       make(map[int64]metainfo.Hash),
		Config:       Config,
	}, nil
}

func (e *Engine) CloseEngine() {
	e.clientMu.Lock()
	defer e.clientMu.Unlock()

	if e.client != nil {
		e.client.Close()
		e.client = nil
	}

	if e.fileStorage != nil {
		if err := e.fileStorage.Close(); err != nil {
			slog.Error("Could not close torrent storage", "error", err)
		}
	}
}

func (e *Engine) SetTorrentFinishedCallback(callback func(int64, bool)) {
	e.onFinished = callback
}

func (e *Engine) addToClient(add func(*torrent.Client) (*torrent.Torrent, error)) (*torrent.Torrent, error) {
	e.clientMu.Lock()
	defer e.clientMu.Unlock()
	if e.client == nil {
		client, err := torrent.NewClient(e.clientConfig)
		if err != nil {
			return nil, err
		}
		e.client = client
	}
	return add(e.client)
}

func (e *Engine) closeClientIfIdle() {
	e.clientMu.Lock()
	defer e.clientMu.Unlock()
	if e.client == nil || len(e.client.Torrents()) > 0 {
		return
	}
	e.client.Close()
	e.client = nil
}
