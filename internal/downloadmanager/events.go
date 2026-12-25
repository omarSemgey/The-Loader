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
	Kind       DownloadKind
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

func (m *Manager) publishTorrentEvent(eventType DownloadEventType, torrentID int64) {
	if m.shuttingDown.Load() {
		return
	}

	event := DownloadEvent{Type: eventType, Kind: KindTorrent, DownloadID: torrentID}

	torrent, err := m.db.GetTorrent(torrentID)
	if err == nil {
		event.FileName = torrent.Name
	}

	m.events <- event
}

func (m *Manager) handleTorrentFinished(torrentID int64, completed bool) {
	eventType := DownloadEventFailed
	if completed {
		eventType = DownloadEventCompleted
	}

	m.publishTorrentEvent(eventType, torrentID)
}
