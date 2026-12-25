package downloadmanager

import (
	"log/slog"
	"sync"
	"sync/atomic"

	"github.com/omarSemgey/The-Loader/internal/configmanager"
	"github.com/omarSemgey/The-Loader/internal/database"
	"github.com/omarSemgey/The-Loader/internal/httpengine"
	"github.com/omarSemgey/The-Loader/internal/limiter"
	"github.com/omarSemgey/The-Loader/internal/monitor"
	"github.com/omarSemgey/The-Loader/internal/torrentengine"
)

type Manager struct {
	db             *database.Store
	configManager  *configmanager.ConfigManager
	httpengine     *httpengine.Engine
	torrentEngine  *torrentengine.Engine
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

	downloadConfig, Config, torrentConfig, err := initConfigs(configManager)

	if err != nil {
		return nil, err
	}

	downloadMonitor := monitor.New(Config)

	speedLimiter := limiter.New(downloadConfig.LimiterBurst)

	httpengine := httpengine.New(db, downloadMonitor, downloadConfig, speedLimiter)

	torrentMonitor := monitor.New(Config)
	torrentEngine, err := torrentengine.New(torrentConfig, db, torrentMonitor, speedLimiter)

	if err != nil {
		return nil, err
	}

	manager := &Manager{
		db:             db,
		configManager:  configManager,
		httpengine:     httpengine,
		monitor:        downloadMonitor,
		events:         make(chan DownloadEvent, 128),
		fileConflicts:  make(chan FileConflictRequest),
		torrentEngine:  torrentEngine,
		torrentMonitor: torrentMonitor,
		speedLimiter:   speedLimiter,
	}

	httpengine.SetDownloadFinishedCallback(manager.handleDownloadFinished)
	httpengine.SetFileConflictHandler(manager.handleFileConflict)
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
	httpengine *httpengine.Engine,
	monitor *monitor.Monitor,
) *Manager {
	m := &Manager{
		db:            db,
		configManager: configManager,
		httpengine:    httpengine,
		monitor:       monitor,
		events:        make(chan DownloadEvent, 128),
		fileConflicts: make(chan FileConflictRequest),
	}

	httpengine.SetDownloadFinishedCallback(m.handleDownloadFinished)
	httpengine.SetFileConflictHandler(m.handleFileConflict)

	return m
}
