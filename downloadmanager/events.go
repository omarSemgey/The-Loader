package downloadmanager

import (
	"path/filepath"
)

type DownloadEventType int

const (
	DownloadEventAdded DownloadEventType = iota
	DownloadEventCompleted
	DownloadEventFailed
)

type DownloadEvent struct {
	Type       DownloadEventType
	DownloadID int64
	FileName   string
}

func (m *Manager) Events() <-chan DownloadEvent {
	return m.events
}

func (m *Manager) publishDownloadEvent(eventType DownloadEventType, downloadID int64) {
	if m.shuttingDown.Load() {
		return
	}
	event := DownloadEvent{
		Type:       eventType,
		DownloadID: downloadID,
	}

	download, err := m.db.GetDownload(downloadID)

	if err == nil {
		event.FileName = filepath.Base(download.FilePath)
	}

	m.events <- event
}

func (m *Manager) handleDownloadFinished(downloadID int64, completed bool) {
	if m.shuttingDown.Load() {
		return
	}
	eventType := DownloadEventFailed

	if completed {
		eventType = DownloadEventCompleted
	}

	m.publishDownloadEvent(eventType, downloadID)
}
