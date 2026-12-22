package downloadmanager

import (
	"log/slog"
	"sync"
	"sync/atomic"

	"github.com/omarSemgey/The-Loader/configmanager"
	"github.com/omarSemgey/The-Loader/database"
	"github.com/omarSemgey/The-Loader/downloader"
	"github.com/omarSemgey/The-Loader/limiter"
	"github.com/omarSemgey/The-Loader/monitor"
	"github.com/omarSemgey/The-Loader/torrentengine"
)

type Manager struct {
	db             *database.Store
	configManager  *configmanager.ConfigManager
	downloader     *downloader.Downloader
	torrentEngine  *torrentengine.TorrentEngine
	monitor        *monitor.Monitor
	torrentMonitor *monitor.Monitor
	events         chan DownloadEvent
	shuttingDown   atomic.Bool
	fileConflicts  chan FileConflictRequest
	shutdownOnce   sync.Once
	speedLimiter   *limiter.Limiter
}

func NewManager() (*Manager, error) {

	db, err := initDB()

	if err != nil {
		return nil, err
	}

	configManager, err := configmanager.NewConfigManager(db)

	if err != nil {
		return nil, err
	}

	downloadConfig, monitorConfig, torrentConfig, err := initConfigs(configManager)

	if err != nil {
		return nil, err
	}

	downloadMonitor := monitor.NewMonitor(monitorConfig)

	speedLimiter := limiter.New(downloadConfig.LimiterBurst)

	downloader := downloader.NewDownloader(db, downloadMonitor, downloadConfig, speedLimiter)

	torrentMonitor := monitor.NewMonitor(monitorConfig)
	torrentEngine, err := torrentengine.NewTorrentEngine(torrentConfig, db, torrentMonitor, speedLimiter)

	if err != nil {
		return nil, err
	}

	manager := &Manager{
		db:             db,
		configManager:  configManager,
		downloader:     downloader,
		monitor:        downloadMonitor,
		events:         make(chan DownloadEvent, 128),
		fileConflicts:  make(chan FileConflictRequest),
		torrentEngine:  torrentEngine,
		torrentMonitor: torrentMonitor,
		speedLimiter: speedLimiter,
	}

	downloader.SetDownloadFinishedCallback(manager.handleDownloadFinished)
	downloader.SetFileConflictHandler(manager.handleFileConflict)
	manager.initSpeedLimits()
	torrentEngine.SetTorrentFinishedCallback(manager.handleTorrentFinished)
	manager.torrentEngine.LoadTorrents()
	err = manager.InitProgress()

	if err != nil {
		return nil, err
	}

	err = manager.ResumeInterruptedDownloads()

	if err != nil {
		slog.Error("Could not retrieve interrupted downloads", "error", err)
	}

	return manager, nil
}

func logFailure(action string, err error, details ...any) error {
	if err != nil {
		arguments := append([]any{"action", action, "error", err}, details...)
		slog.Error("An action from the window failed.", arguments...)
	}

	return err
}

func newTestManager(
	db *database.Store,
	configManager *configmanager.ConfigManager,
	downloader *downloader.Downloader,
	monitor *monitor.Monitor,
) *Manager {
	m := &Manager{
		db:            db,
		configManager: configManager,
		downloader:    downloader,
		monitor:       monitor,
		events:        make(chan DownloadEvent, 128),
		fileConflicts: make(chan FileConflictRequest),
	}

	downloader.SetDownloadFinishedCallback(m.handleDownloadFinished)
	downloader.SetFileConflictHandler(m.handleFileConflict)

	return m
}
