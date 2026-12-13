package torrentengine

import (
	"sync"

	"github.com/anacrolix/torrent"
	"github.com/anacrolix/torrent/metainfo"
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
}

func NewTorrentEngine(torrentConfig TorrentConfig, db *database.Store, monitor *monitor.Monitor) (*TorrentEngine, error) {
	clientConfig := torrent.NewDefaultClientConfig()
	clientConfig.DataDir = torrentConfig.DownloadDirectory
	downloadLimiter := rate.NewLimiter(rate.Inf, torrentConfig.LimiterBurst)
	clientConfig.DownloadRateLimiter = downloadLimiter
	clientConfig.NoUpload = true
	torrentClient, err := torrent.NewClient(clientConfig)

	if err != nil {
		return nil, err
	}

	return &TorrentEngine{
		client:          torrentClient,
		db:              db,
		monitor:         monitor,
		downloadLimiter: downloadLimiter,
		hashes:          make(map[int64]metainfo.Hash),
		TorrentConfig:   torrentConfig,
	}, nil
}

func (e *TorrentEngine) CloseTorrentEngine() {
	e.client.Close()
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
