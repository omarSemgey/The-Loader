package downloadmanager

import "github.com/omarSemgey/The-Loader/downloader"

func (m *Manager) AddDownload(url string) (int64, error) {
	return m.AddDownloadWithInfo(downloader.RequestInfo{URL: url})
}

func (m *Manager) AddDownloadWithInfo(info downloader.RequestInfo) (int64, error) {
	if m.shuttingDown.Load() {
		return 0, nil
	}
	downloadID, err := m.downloader.StartDownload(info)

	if err != nil {
		return 0, err
	}

	m.publishDownloadEvent(DownloadEventAdded, downloadID)

	return downloadID, nil
}

func (m *Manager) GetDownloads() ([]DownloadInfo, error) {
    if m.shuttingDown.Load() {
        return nil, nil
    }

    downloads, err := m.db.GetDownloads()
    if err != nil {
        return nil, err
    }

    result := make([]DownloadInfo, 0, len(downloads))

    for _, download := range downloads {
        progress, _ := m.monitor.GetDownloadProgress(download.ID)
        speed, _ := m.monitor.GetDownloadSpeed(download.ID)
        downloadedBytes, _ := m.monitor.GetDownloadedBytes(download.ID)
        eta, etaAvailable := m.monitor.GetDownloadETA(download.ID)

        result = append(result, DownloadInfo{
            Info:            download,
            Progress:        progress,
            Speed:           speed,
            DownloadedBytes: downloadedBytes,
            ETA:             eta,
            ETAAvailable:    etaAvailable,
        })
    }

    return result, nil
}