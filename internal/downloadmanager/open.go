package downloadmanager

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/omarSemgey/The-Loader/internal/database"
)

func (m *Manager) OpenFile(downloadID int64) error {
	if m.shuttingDown.Load() {
		return nil
	}
	download, err := m.db.GetDownload(downloadID)
	if err != nil {
		return err
	}

	if string(download.State) != "completed" {
		return fmt.Errorf("download is not completed")
	}

	_, err = os.Stat(download.FilePath)

	if err != nil {
		return fmt.Errorf("could not access downloaded file: %w", err)
	}

	return openWithXDG(download.FilePath)
}

func (m *Manager) OpenDownloadDirectory(downloadID int64) error {
	if m.shuttingDown.Load() {
		return nil
	}

	download, err := m.db.GetDownload(downloadID)
	if err != nil {
		return err
	}

	directory := filepath.Dir(download.FilePath)

	if info, err := os.Stat(directory); err != nil {
		return fmt.Errorf("could not access download directory: %w", err)
	} else if !info.IsDir() {
		return fmt.Errorf("download path is not a directory")
	}

	return openWithXDG(directory)
}

func (m *Manager) openTorrent(torrentID int64) error {
	if m.shuttingDown.Load() {
		return nil
	}

	torrent, err := m.db.GetTorrent(torrentID)
	if err != nil {
		return err
	}

	if torrent.State != database.Completed {
		return fmt.Errorf("torrent is not completed")
	}

	dataPath, err := m.torrentDataPath(torrent)
	if err != nil {
		return err
	}

	if dataPath == "" {
		return fmt.Errorf("torrent has no data on disk")
	}

	if _, err := os.Stat(dataPath); err != nil {
		return fmt.Errorf("could not access downloaded data: %w", err)
	}

	return openWithXDG(dataPath)
}

func (m *Manager) openTorrentDirectory() error {
	if m.shuttingDown.Load() {
		return nil
	}

	directory := m.torrentEngine.Config.DownloadDirectory

	info, err := os.Stat(directory)
	if err != nil {
		return fmt.Errorf("could not access download directory: %w", err)
	}

	if !info.IsDir() {
		return fmt.Errorf("download path is not a directory")
	}

	return openWithXDG(directory)
}

func openWithXDG(path string) error {
	opener := "xdg-open"
	if runtime.GOOS == "darwin" {
		opener = "open"
	}

	cmd := exec.Command(opener, path)
	if runtime.GOOS == "windows" {
		cmd = exec.Command("rundll32", "url.dll,FileProtocolHandler", path)
	}

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("could not open %q: %w", path, err)
	}

	go func() {
		_ = cmd.Wait()
	}()

	return nil
}
