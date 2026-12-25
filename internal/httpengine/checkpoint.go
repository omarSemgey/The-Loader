package httpengine

import (
	"fmt"
	"io"
	"os"

	"github.com/omarSemgey/The-Loader/internal/database"
)

type checkpointWriter struct {
	destination    io.Writer
	file           *os.File
	db             *database.Store
	partID         int64
	offset         int64
	lastCheckpoint int64
	checkpointSize int64
}

func (w *checkpointWriter) Write(p []byte) (int, error) {
	n, err := w.destination.Write(p)
	w.offset += int64(n)

	if err != nil {
		return n, err
	}

	if w.offset-w.lastCheckpoint >= w.checkpointSize {
		_, err = w.checkpoint()
	}

	return n, err
}

func (w *checkpointWriter) checkpoint() (int64, error) {
	if w.offset == w.lastCheckpoint {
		return w.lastCheckpoint, nil
	}

	err := w.file.Sync()

	if err != nil {
		return w.lastCheckpoint, fmt.Errorf("sync download file: %w", err)
	}

	err = w.db.UpdateDownloadPart(w.partID, w.offset)

	if err != nil {
		return w.lastCheckpoint, fmt.Errorf("save download progress: %w", err)
	}

	w.lastCheckpoint = w.offset

	return w.lastCheckpoint, nil
}
