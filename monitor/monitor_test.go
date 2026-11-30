
package monitor

import (
	"bytes"
	"testing"
	"time"
)

func TestRegisterDownload(t *testing.T) {
	monitor := &Monitor{}

	monitor.RegisterDownload(1, 500, 1000)

	progress, exists := monitor.GetDownloadProgress(1)

	if !exists {
		t.Fatal("expected download to exist")
	}

	if progress != 50 {
		t.Errorf("expected 50%% progress, got %f", progress)
	}
}

func TestGetDownloadProgressNotFound(t *testing.T) {
	monitor := &Monitor{}

	_, exists := monitor.GetDownloadProgress(999)

	if exists {
		t.Fatal("expected download not to exist")
	}
}

func TestGetDownloadProgressZeroTotal(t *testing.T) {
	monitor := &Monitor{}

	monitor.RegisterDownload(1, 100, 0)

	progress, exists := monitor.GetDownloadProgress(1)

	if !exists || progress != 0 {
		t.Errorf("expected 0 progress and existing download, got %f, %v", progress, exists)
	}
}

func TestAddDownloadBytes(t *testing.T) {
	monitor := &Monitor{}

	monitor.RegisterDownload(1, 0, 1000)
	monitor.AddDownloadBytes(1, 250)

	progress, _ := monitor.GetDownloadProgress(1)

	if progress != 25 {
		t.Errorf("expected 25%% progress, got %f", progress)
	}
}

func TestReader(t *testing.T) {
	monitor := &Monitor{}
	monitor.RegisterDownload(1, 0, 100)

	reader := NewReader(bytes.NewReader([]byte("hello")), monitor, 1)

	buffer := make([]byte, 5)
	n, err := reader.Read(buffer)

	if err != nil {
		t.Fatalf("read failed: %v", err)
	}

	if n != 5 {
		t.Fatalf("expected 5 bytes, got %d", n)
	}

	if monitor.GetTotalBytes() != 5 {
		t.Errorf("expected 5 total bytes, got %d", monitor.GetTotalBytes())
	}

	progress, _ := monitor.GetDownloadProgress(1)

	if progress != 5 {
		t.Errorf("expected 5%% progress, got %f", progress)
	}
}

func TestGetDownloadSpeedNotFound(t *testing.T) {
	monitor := &Monitor{}

	_, exists := monitor.GetDownloadSpeed(999)

	if exists {
		t.Fatal("expected download not to exist")
	}
}

func TestGetDownloadSpeed(t *testing.T) {
	monitor := &Monitor{}
	monitor.RegisterDownload(1, 0, 1000)

	value, _ := monitor.downloadStats.Load(int64(1))
	stats := value.(*DownloadStats)
	stats.SmoothedSpeed.Store(500)

	speed, exists := monitor.GetDownloadSpeed(1)

	if !exists || speed != 500 {
		t.Errorf("expected 500 bytes/sec, got %d, %v", speed, exists)
	}
}

func TestUpdateDownloadSpeeds(t *testing.T) {
	monitor := &Monitor{
		config: MonitorConfig{SmoothingAlpha: 0.3},
	}

	monitor.RegisterDownload(1, 0, 1000)
	monitor.AddDownloadBytes(1, 500)

	value, _ := monitor.downloadStats.Load(int64(1))
	stats := value.(*DownloadStats)

	// Make the previous measurement old enough to produce a measurable speed.
	stats.previousTime = time.Now().Add(-time.Second)

	monitor.updateDownloadSpeeds()

	if stats.CurrentSpeed.Load() <= 0 {
		t.Error("expected positive current speed")
	}

	if stats.SmoothedSpeed.Load() <= 0 {
		t.Error("expected positive smoothed speed")
	}
}

func TestResetDownload(t *testing.T) {
    monitor := &Monitor{}

    monitor.RegisterDownload(1, 500, 1000)
    monitor.AddDownloadBytes(1, 250)

    monitor.ResetDownload(1)

    downloaded, exists := monitor.GetDownloadedBytes(1)
    if !exists {
        t.Fatal("expected download to remain registered")
    }

    if downloaded != 0 {
        t.Errorf("expected 0 downloaded bytes, got %d", downloaded)
    }

    progress, _ := monitor.GetDownloadProgress(1)
    if progress != 0 {
        t.Errorf("expected 0%% progress, got %f", progress)
    }

    speed, _ := monitor.GetDownloadSpeed(1)
    if speed != 0 {
        t.Errorf("expected 0 speed, got %d", speed)
    }
}