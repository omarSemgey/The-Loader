package downloadmanager

import (
	"path/filepath"
	"testing"

	"github.com/omarSemgey/The-Loader/internal/httpengine"
)

func TestFileConflicts(t *testing.T) {
	m := &Manager{
		fileConflicts: make(chan FileConflictRequest),
	}

	if m.FileConflicts() != m.fileConflicts {
		t.Fatal("FileConflicts returned the wrong channel")
	}
}

func TestHandleFileConflict(t *testing.T) {
	m := &Manager{
		fileConflicts: make(chan FileConflictRequest),
	}

	wantResolution := httpengine.FileConflictKeepBoth
	result := make(chan httpengine.FileConflictResolution, 1)

	go func() {
		result <- m.handleFileConflict("/downloads/example.zip")
	}()

	request := <-m.FileConflicts()

	if request.FileName != filepath.Base("/downloads/example.zip") {
		t.Errorf("expected filename %q, got %q",
			"example.zip", request.FileName)
	}

	request.Response <- wantResolution

	if got := <-result; got != wantResolution {
		t.Errorf("expected resolution %d, got %d",
			wantResolution, got)
	}
}

func TestHandleFileConflictAfterShutdown(t *testing.T) {
	m := &Manager{
		fileConflicts: make(chan FileConflictRequest),
	}

	m.shuttingDown.Store(true)

	got := m.handleFileConflict("/downloads/example.zip")

	if got != httpengine.FileConflictCancel {
		t.Errorf("expected FileConflictCancel, got %d", got)
	}
}
