package downloadmanager

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"

	"github.com/omarSemgey/The-Loader/internal/database"
)

func (m *Manager) GetProgress(downloadID int64) (float64, error) {
	if m.shuttingDown.Load() {
		return 0, nil
	}

	progress, exists := m.monitor.GetDownloadProgress(downloadID)

	if !exists {
		return 0, fmt.Errorf("progress not initialized for download %d", downloadID)
	}

	return progress, nil
}

func (m *Manager) GetDownloadSpeed(downloadID int64) (int64, error) {
	if m.shuttingDown.Load() {
		return 0, nil
	}

	speed, exists := m.monitor.GetDownloadSpeed(downloadID)

	if !exists {
		return 0, fmt.Errorf("speed not initialized for download %d", downloadID)
	}

	return speed, nil
}

func (m *Manager) ToggleDownload(downloadID int64) error {
	if m.shuttingDown.Load() {
		return nil
	}
	return m.httpengine.ToggleDownload(downloadID)
}

func (m *Manager) toggleTorrent(torrentID int64) error {
	torrent, err := m.db.GetTorrent(torrentID)
	if err != nil {
		return err
	}

	if torrent.State == database.Downloading {
		return m.torrentEngine.Pause(torrentID)
	}

	return m.torrentEngine.Resume(torrentID)
}

func (m *Manager) RetryDownload(downloadID int64) error {
	if m.shuttingDown.Load() {
		return nil
	}

	err := m.httpengine.PauseDownload(downloadID)

	if err != nil {
		return err
	}

	return m.httpengine.ResumeDownload(downloadID, false)
}

func (m *Manager) RetryTorrent(id int64) error {
	if m.shuttingDown.Load() {
		return nil
	}

	err := m.torrentEngine.Retry(id)
	if err != nil {
		return err
	}

	return nil
}

func (m *Manager) UpdateDownloadURL(downloadID int64, url string) error {
	if m.shuttingDown.Load() {
		return nil
	}

	err := m.httpengine.PauseDownload(downloadID)

	if err != nil {
		return err
	}

	err = m.db.UpdateDownloadURL(downloadID, url)

	if err != nil {
		return err
	}

	return m.RetryDownload(downloadID)
}

func (m *Manager) UpdateDownloadInfo(downloadID int64, info database.DownloadRequestInfo) error {
	if m.shuttingDown.Load() {
		return nil
	}

	err := m.httpengine.PauseDownload(downloadID)

	if err != nil {
		return err
	}

	err = m.db.UpdateDownloadInfo(downloadID, info)

	if err != nil {
		return err
	}

	return m.RetryDownload(downloadID)
}

func (m *Manager) DeleteFile(downloadID int64) error {
	if m.shuttingDown.Load() {
		return nil
	}

	download, err := m.db.GetDownload(downloadID)
	if err != nil {
		return err
	}

	err = m.httpengine.PauseDownload(downloadID)
	if err != nil {
		return err
	}

	if download.RequiresCredentials {
		err := m.httpengine.Credentials.Delete(download.ID)
		if err != nil {
			slog.Warn("Could not remove the saved cookies of a deleted download from the keyring.", "download", download.ID, "error", err)
		}
	}

	err = os.Remove(download.FilePath)

	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return err
	}

	return m.db.DeleteDownload(downloadID)
}

func (m *Manager) DeleteDownload(downloadID int64) error {
	if m.shuttingDown.Load() {
		return nil
	}

	download, err := m.db.GetDownload(downloadID)

	if err != nil {
		return err
	}

	err = m.httpengine.PauseDownload(downloadID)

	if err != nil {
		return err
	}

	if download.RequiresCredentials {
		err := m.httpengine.Credentials.Delete(download.ID)
		if err != nil {
			slog.Warn("Could not remove the saved cookies of a deleted download from the keyring.", "download", download.ID, "error", err)
		}
	}

	return m.db.DeleteDownload(downloadID)
}

func (m *Manager) DeleteTorrentFile(torrentID int64) error {
	if m.shuttingDown.Load() {
		return nil
	}

	torrent, err := m.db.GetTorrent(torrentID)
	if err != nil {
		return err
	}

	dataPath, err := m.torrentDataPath(torrent)
	if err != nil {
		return err
	}

	err = m.torrentEngine.Remove(torrentID)
	if err != nil {
		return err
	}

	if dataPath != "" {
		err = os.RemoveAll(dataPath)
		if err != nil {
			return err
		}
	}

	return m.db.DeleteTorrent(torrentID)
}

func (m *Manager) DeleteTorrent(torrentID int64) error {
	if m.shuttingDown.Load() {
		return nil
	}

	err := m.torrentEngine.Remove(torrentID)
	if err != nil {
		return err
	}

	return m.db.DeleteTorrent(torrentID)
}

func (m *Manager) torrentDataPath(torrent database.Torrent) (string, error) {
	if torrent.TotalSize == 0 {
		return "", nil
	}

	name := torrent.Name

	if name == "" || name == "." || name == ".." || filepath.Base(name) != name {
		return "", fmt.Errorf("torrent %d has an unsafe name %q, refusing to delete its data", torrent.ID, name)
	}

	return filepath.Join(m.torrentEngine.Config.DownloadDirectory, name), nil
}
