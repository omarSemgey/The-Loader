package torrentengine

import (
    "log/slog"
    "sync"

    "github.com/anacrolix/torrent"
    "github.com/anacrolix/torrent/metainfo"
    "github.com/anacrolix/torrent/storage"
    "github.com/omarSemgey/The-Loader/database"
    "github.com/omarSemgey/The-Loader/monitor"
    "golang.org/x/time/rate"
)

type TorrentConfig struct {
	DownloadDirectory string
	LimiterBurst      int
}

type TorrentEngine struct {
	client          *torrent.Client
	db              *database.Store
	monitor         *monitor.Monitor
	hashesMu        sync.Mutex
	hashes          map[int64]metainfo.Hash
	downloadLimiter *rate.Limiter
	TorrentConfig   TorrentConfig
	onFinished      func(id int64, completed bool)
	fileStorage storage.ClientImplCloser
	clientMu     sync.Mutex
    clientConfig *torrent.ClientConfig
}

func NewTorrentEngine(torrentConfig TorrentConfig, db *database.Store, monitor *monitor.Monitor) (*TorrentEngine, error) {
    clientConfig := torrent.NewDefaultClientConfig()
    downloadLimiter := rate.NewLimiter(rate.Inf, torrentConfig.LimiterBurst)

    fileStorage := storage.NewFileOpts(storage.NewFileClientOpts{
        ClientBaseDir: torrentConfig.DownloadDirectory,
        KeepFileModes: true,
    })

    clientConfig.DefaultStorage = fileStorage
    clientConfig.DownloadRateLimiter = downloadLimiter
    clientConfig.NoUpload = true

    return &TorrentEngine{
        clientConfig: clientConfig,
        fileStorage:     fileStorage,
        db:              db,
        monitor:         monitor,
        downloadLimiter: downloadLimiter,
        hashes:          make(map[int64]metainfo.Hash),
        TorrentConfig:   torrentConfig,
    }, nil
}

func (e *TorrentEngine) CloseTorrentEngine() {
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

func (e *TorrentEngine) SetTorrentFinishedCallback(callback func(int64, bool)) {
	e.onFinished = callback
}

func (e *TorrentEngine) SetMaxDownloadSpeed(bytesPerSecond int64) {
	if bytesPerSecond <= 0 {
		e.downloadLimiter.SetLimit(rate.Inf)
		return
	}

	e.downloadLimiter.SetLimit(rate.Limit(bytesPerSecond))
}

func (e *TorrentEngine) addToClient(add func(*torrent.Client) (*torrent.Torrent, error)) (*torrent.Torrent, error) {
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

func (e *TorrentEngine) closeClientIfIdle() {
    e.clientMu.Lock()
    defer e.clientMu.Unlock()
    if e.client == nil || len(e.client.Torrents()) > 0 {
        return
    }
    e.client.Close()
    e.client = nil
}