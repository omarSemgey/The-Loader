package downloadmanager

import (
	"path/filepath"

	"github.com/omarSemgey/The-Loader/internal/httpengine"
)

type FileConflictRequest struct {
	FileName string
	Response chan httpengine.FileConflictResolution
}

func (m *Manager) FileConflicts() <-chan FileConflictRequest {
	return m.fileConflicts
}

func (m *Manager) handleFileConflict(filePath string) httpengine.FileConflictResolution {
	if m.shuttingDown.Load() {
		return httpengine.FileConflictCancel
	}

	response := make(chan httpengine.FileConflictResolution, 1)

	request := FileConflictRequest{
		FileName: filepath.Base(filePath),
		Response: response,
	}

	m.fileConflicts <- request

	return <-response
}
