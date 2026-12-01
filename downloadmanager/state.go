package downloadmanager

import (
	"errors"
	"fmt"
	"log/slog"
	"os"

	"github.com/omarSemgey/The-Loader/database"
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
	return m.downloader.ToggleDownload(downloadID)
}

func (m *Manager) RetryDownload(downloadID int64) error {
	if m.shuttingDown.Load() {
		return nil
	}

	err := m.downloader.PauseDownload(downloadID)

	if err != nil {
		return err
	}

	return m.downloader.ResumeDownload(downloadID, false)
}


func (m *Manager) UpdateDownloadURL(downloadID int64, url string) error {
	if m.shuttingDown.Load() {
		return nil
	}

	err := m.downloader.PauseDownload(downloadID)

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

	err := m.downloader.PauseDownload(downloadID)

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

	err = m.downloader.PauseDownload(downloadID)
	if err != nil {
		return err
	}

	if download.RequiresCredentials {
		err := m.downloader.Credentials.Delete(download.ID)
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
		return  err
	}

	err = m.downloader.PauseDownload(downloadID)

	if err != nil {
		return err
	}

	if download.RequiresCredentials {
		err := m.downloader.Credentials.Delete(download.ID)
		if err != nil {
			slog.Warn("Could not remove the saved cookies of a deleted download from the keyring.", "download", download.ID, "error", err)
		}
	}

	return m.db.DeleteDownload(downloadID)
}