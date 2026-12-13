package monitor

import (
	"io"
	"sync"
	"sync/atomic"
	"time"
)

type MonitorConfig struct {
	Interval       time.Duration
	SmoothingAlpha float64
}

type Monitor struct {
	totalBytes    atomic.Int64
	currentSpeed  atomic.Int64
	smoothedSpeed atomic.Int64

	downloadStats sync.Map
	config        MonitorConfig
}

type Reader struct {
	reader     io.Reader
	monitor    *Monitor
	downloadID int64
}

type DownloadStats struct {
	DownloadedBytes atomic.Int64
	TotalBytes      int64
	CurrentSpeed    atomic.Int64
	SmoothedSpeed   atomic.Int64

	previousBytes         int64
	previousTime          time.Time
	previousSmoothedSpeed float64
	initialized           bool
	mu                    sync.Mutex
}

func NewMonitor(config MonitorConfig) *Monitor {
	m := &Monitor{
		config: config,
	}

	go m.Run()

	return m
}

func NewReader(reader io.Reader, m *Monitor, downloadID int64) *Reader {
	return &Reader{
		reader:     reader,
		monitor:    m,
		downloadID: downloadID,
	}
}

func (m *Monitor) GetSpeed() int64 {
	return m.currentSpeed.Load()
}

func (m *Monitor) GetSmoothedSpeed() int64 {
	return m.smoothedSpeed.Load()
}

func (m *Monitor) GetTotalBytes() int64 {
	return m.totalBytes.Load()
}

func (m *Monitor) RegisterDownload(downloadID, downloadedBytes, totalBytes int64) {
	stats := &DownloadStats{
		TotalBytes:    totalBytes,
		previousBytes: downloadedBytes,
		previousTime:  time.Now(),
	}

	stats.DownloadedBytes.Store(downloadedBytes)
	m.downloadStats.Store(downloadID, stats)
}

func (m *Monitor) AddDownloadBytes(downloadID, bytes int64) {
	value, exists := m.downloadStats.Load(downloadID)
	if exists {
		value.(*DownloadStats).DownloadedBytes.Add(bytes)
	}
}

func (m *Monitor) GetDownloadProgress(downloadID int64) (float64, bool) {
	value, exists := m.downloadStats.Load(downloadID)
	if !exists {
		return 0, false
	}

	stats := value.(*DownloadStats)

	if stats.TotalBytes <= 0 {
		return 0, true
	}

	return float64(stats.DownloadedBytes.Load()) / float64(stats.TotalBytes) * 100, true
}

func (m *Monitor) GetDownloadSpeed(downloadID int64) (int64, bool) {
	value, exists := m.downloadStats.Load(downloadID)
	if !exists {
		return 0, false
	}

	return value.(*DownloadStats).SmoothedSpeed.Load(), true
}

func (m *Monitor) Run() {
	ticker := time.NewTicker(m.config.Interval)
	defer ticker.Stop()

	previousBytes := m.GetTotalBytes()
	previousTime := time.Now()

	var previousSmoothedSpeed float64
	var initialized bool

	for range ticker.C {
		currentBytes := m.GetTotalBytes()
		currentTime := time.Now()

		speed := CalculateSpeed(currentBytes-previousBytes, currentTime.Sub(previousTime))

		m.currentSpeed.Store(int64(speed))

		previousSmoothedSpeed, initialized = CalculateSmoothedSpeed(speed, previousSmoothedSpeed, m.config.SmoothingAlpha, initialized)

		m.smoothedSpeed.Store(int64(previousSmoothedSpeed))

		previousBytes = currentBytes
		previousTime = currentTime

		m.updateDownloadSpeeds()
	}
}

func CalculateSpeed(bytesReceived int64, elapsed time.Duration) float64 {
	return float64(bytesReceived) / elapsed.Seconds()
}

func CalculateSmoothedSpeed(speed, previousSpeed, alpha float64, initialized bool) (float64, bool) {
	if !initialized && speed > 0 {
		return speed, true
	}

	if initialized {
		return alpha*speed + (1-alpha)*previousSpeed, true
	}

	return 0, false
}

func (r *Reader) Read(p []byte) (int, error) {
	n, err := r.reader.Read(p)

	if n > 0 {
		r.monitor.totalBytes.Add(int64(n))
		r.monitor.AddDownloadBytes(r.downloadID, int64(n))
	}

	return n, err
}

func (m *Monitor) updateDownloadSpeeds() {
	currentTime := time.Now()

	m.downloadStats.Range(func(_, value any) bool {
		stats := value.(*DownloadStats)
		currentBytes := stats.DownloadedBytes.Load()

		if stats.previousTime.IsZero() {
			stats.previousBytes = currentBytes
			stats.previousTime = currentTime
			return true
		}

		bytesReceived := max(int64(0), currentBytes-stats.previousBytes)
		speed := CalculateSpeed(bytesReceived, currentTime.Sub(stats.previousTime))

		stats.CurrentSpeed.Store(int64(speed))

		stats.previousSmoothedSpeed, stats.initialized = CalculateSmoothedSpeed(
			speed,
			stats.previousSmoothedSpeed,
			m.config.SmoothingAlpha,
			stats.initialized,
		)

		stats.SmoothedSpeed.Store(int64(stats.previousSmoothedSpeed))

		stats.previousBytes = currentBytes
		stats.previousTime = currentTime

		return true
	})
}

func (m *Monitor) GetDownloadedBytes(downloadID int64) (int64, bool) {
	value, exists := m.downloadStats.Load(downloadID)
	if !exists {
		return 0, false
	}

	stats := value.(*DownloadStats)

	return stats.DownloadedBytes.Load(), true
}

func (m *Monitor) ResetDownload(downloadID int64) {
	value, exists := m.downloadStats.Load(downloadID)
	if !exists {
		return
	}

	stats := value.(*DownloadStats)
	stats.mu.Lock()
	defer stats.mu.Unlock()

	stats.DownloadedBytes.Store(0)
	stats.CurrentSpeed.Store(0)
	stats.SmoothedSpeed.Store(0)

	stats.previousBytes = 0
	stats.previousTime = time.Now()
	stats.previousSmoothedSpeed = 0
	stats.initialized = false
}

func (m *Monitor) SubtractDownloadBytes(downloadID int64, bytes int64) {
	if bytes <= 0 {
		return
	}

	value, exists := m.downloadStats.Load(downloadID)
	if !exists {
		return
	}

	stats := value.(*DownloadStats)

	stats.mu.Lock()
	defer stats.mu.Unlock()

	for {
		current := stats.DownloadedBytes.Load()
		updated := max(int64(0), current-bytes)

		if stats.DownloadedBytes.CompareAndSwap(current, updated) {
			return
		}
	}
}

func (m *Monitor) GetDownloadETA(downloadID int64) (time.Duration, bool) {
	value, exists := m.downloadStats.Load(downloadID)
	if !exists {
		return 0, false
	}

	stats := value.(*DownloadStats)

	if stats.TotalBytes <= 0 {
		return 0, false
	}

	remaining := max(int64(0), stats.TotalBytes-stats.DownloadedBytes.Load())

	if remaining == 0 {
		return 0, true
	}

	speed := stats.CurrentSpeed.Load()
	if speed <= 0 {
		return 0, false
	}

	seconds := float64(remaining) / float64(speed)

	return time.Duration(seconds * float64(time.Second)), true
}

func (m *Monitor) UpdateDownloadProgress(downloadID int64, downloadedBytes int64) {
	value, exists := m.downloadStats.Load(downloadID)
	if !exists {
		return
	}

	stats := value.(*DownloadStats)

	stats.DownloadedBytes.Store(downloadedBytes)
}
