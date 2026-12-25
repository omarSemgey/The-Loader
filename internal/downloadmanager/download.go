package downloadmanager

import (
	"io"
	"path/filepath"
	"strings"

	"github.com/omarSemgey/The-Loader/internal/httpengine"
)

func (m *Manager) AddDownload(url string) (int64, error) {
	if m.shuttingDown.Load() {
		return 0, nil
	}
	if strings.HasPrefix(strings.ToLower(strings.TrimSpace(url)), "magnet:") {
		return m.AddTorrentWithMagnet(url)
	}

	return m.AddDownloadWithInfo(httpengine.RequestInfo{URL: url})
}

func (m *Manager) AddDownloadWithInfo(info httpengine.RequestInfo) (int64, error) {
	if m.shuttingDown.Load() {
		return 0, nil
	}
	downloadID, err := m.httpengine.StartDownload(info)

	if err != nil {
		return 0, err
	}

	m.publishDownloadEvent(DownloadEventAdded, downloadID)

	return downloadID, nil
}

func (m *Manager) AddTorrentWithMagnet(magnetURI string) (int64, error) {
	if m.shuttingDown.Load() {
		return 0, nil
	}

	id, err := m.torrentEngine.AddMagnet(magnetURI)
	if err != nil {
		return 0, err
	}

	m.publishTorrentEvent(DownloadEventAdded, id)

	return id, nil
}

func (m *Manager) AddTorrentWithFile(file io.Reader) (int64, error) {
	if m.shuttingDown.Load() {
		return 0, nil
	}

	id, err := m.torrentEngine.AddTorrentFile(file)
	if err != nil {
		return 0, err
	}

	m.publishTorrentEvent(DownloadEventAdded, id)

	return id, nil
}

func (m *Manager) GetDownloads() ([]DownloadInfo, error) {
	if m.shuttingDown.Load() {
		return nil, nil
	}

	downloads, err := m.db.GetDownloads()
	if err != nil {
		return nil, err
	}

	torrents, err := m.db.GetTorrentSummaries()
	if err != nil {
		return nil, err
	}

	result := make([]DownloadInfo, 0, len(downloads)+len(torrents))

	for _, download := range downloads {
		progress, _ := m.monitor.GetDownloadProgress(download.ID)
		speed, _ := m.monitor.GetDownloadSpeed(download.ID)
		downloadedBytes, _ := m.monitor.GetDownloadedBytes(download.ID)
		eta, etaAvailable := m.monitor.GetDownloadETA(download.ID)

		result = append(result, DownloadInfo{
			Ref:             DownloadRef{Kind: KindHTTP, ID: download.ID},
			Name:            filepath.Base(download.FilePath),
			State:           download.State,
			FileSize:        download.FileSize,
			URL:             download.URL,
			Chunked:         download.RangeSupported,
			Progress:        progress,
			Speed:           speed,
			DownloadedBytes: downloadedBytes,
			ETA:             eta,
			ETAAvailable:    etaAvailable,
		})
	}

	for _, torrent := range torrents {
		progress, _ := m.torrentMonitor.GetDownloadProgress(torrent.ID)
		speed, _ := m.torrentMonitor.GetDownloadSpeed(torrent.ID)
		downloadedBytes, _ := m.torrentMonitor.GetDownloadedBytes(torrent.ID)
		eta, etaAvailable := m.torrentMonitor.GetDownloadETA(torrent.ID)
		peers, seeders := m.torrentEngine.PeerCounts(torrent.ID)

		name := torrent.Name
		if name == "" {
			name = "Fetching metadata..."
		}

		size := torrent.TotalSize
		if size == 0 {
			size = -1
		}

		result = append(result, DownloadInfo{
			Ref:             DownloadRef{Kind: KindTorrent, ID: torrent.ID},
			Name:            name,
			State:           torrent.State,
			FileSize:        size,
			Progress:        progress,
			Speed:           speed,
			DownloadedBytes: downloadedBytes,
			ETA:             eta,
			ETAAvailable:    etaAvailable,
			Peers:           peers,
			Seeders:         seeders,
		})
	}

	return result, nil
}
