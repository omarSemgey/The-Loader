package downloadmanager

import (
	"errors"
	"fmt"
	"os"

	"github.com/omarSemgey/The-Loader/database"
	"github.com/omarSemgey/The-Loader/downloader"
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

	return m.downloader.ResumeDownload(downloadID)
}

func (m *Manager) RestartDownload(downloadID int64) (int64, error) {
	if m.shuttingDown.Load() {
		return 0, nil
	}

	err := m.downloader.PauseDownload(downloadID)

	if err != nil {
		return 0, err
	}

	download, err := m.db.GetDownload(downloadID)

	if err != nil {
		return 0, err
	}

	info := downloader.RequestInfo{
		URL:       download.URL,
		Referrer:  download.Referrer,
		UserAgent: download.UserAgent,
		Headers:   download.Headers,
	}

	credentials, err := m.downloader.Credentials.Get(downloadID)

	if err != nil {
		return 0, err
	}

	info.Cookie = credentials.Cookie
	info.Authorization = credentials.Authorization

	newDownloadID, err := m.AddDownloadWithInfo(info)

	if err != nil {
		return 0, err
	}

	err = m.db.SetDownloadFailed(downloadID)

	if err != nil {
		return 0, err
	}
	
	err = os.Remove(download.FilePath)

	if err != nil {
		return 0, err
	}

	err = m.db.DeleteDownload(downloadID)

	if err != nil {
		return 0, err
	}

	return newDownloadID, nil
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

	err = m.downloader.Credentials.Delete(downloadID)
	
	if err != nil {
		return err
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

	err := m.downloader.PauseDownload(downloadID)

	if err != nil {
		return err
	}
	
	err = m.downloader.Credentials.Delete(downloadID)

	if err != nil {
		return err
	}

	return m.db.DeleteDownload(downloadID)
}