package downloadmanager

import (
	"path/filepath"

	"github.com/omarSemgey/The-Loader/downloader"
)

type FileConflictRequest struct {
	FileName string
	Response chan downloader.FileConflictResolution
}

func (m *Manager) FileConflicts() <-chan FileConflictRequest {
	return m.fileConflicts
}

func (m *Manager) handleFileConflict(filePath string) downloader.FileConflictResolution {
	if m.shuttingDown.Load() {
		return downloader.FileConflictCancel
	}

	response := make(chan downloader.FileConflictResolution, 1)

	request := FileConflictRequest{
		FileName: filepath.Base(filePath),
		Response: response,
	}

	m.fileConflicts <- request

	return <-response
}
