package downloadmanager

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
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

func openWithXDG(path string) error {
	cmd := exec.Command("xdg-open", path)

	if err := cmd.Start(); err != nil {
		return fmt.Errorf("could not open %q: %w", path, err)
	}

	go func() {
		_ = cmd.Wait()
	}()

	return nil
}
