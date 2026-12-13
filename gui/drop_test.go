package gui

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"testing"
)

func TestAddTorrentFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.torrent")
	want := []byte("test torrent contents")

	if err := os.WriteFile(path, want, 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	called := false

	w := &mainWindow{
		h: &handlers{
			addTorrentFile: func(reader io.Reader) (int64, error) {
				called = true

				got, err := io.ReadAll(reader)
				if err != nil {
					return 0, err
				}

				if string(got) != string(want) {
					t.Errorf("expected %q, got %q", want, got)
				}

				return 42, nil
			},
		},
	}

	if err := w.addTorrentFile(path); err != nil {
		t.Fatalf("addTorrentFile failed: %v", err)
	}

	if !called {
		t.Fatal("expected torrent handler to be called")
	}
}

func TestAddTorrentFileNotFound(t *testing.T) {
	called := false

	w := &mainWindow{
		h: &handlers{
			addTorrentFile: func(io.Reader) (int64, error) {
				called = true
				return 1, nil
			},
		},
	}

	err := w.addTorrentFile(filepath.Join(t.TempDir(), "missing.torrent"))

	if err == nil {
		t.Fatal("expected error for missing file")
	}

	if called {
		t.Error("handler should not be called when file cannot be opened")
	}
}

func TestAddTorrentFileHandlerError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.torrent")

	if err := os.WriteFile(path, []byte("test"), 0644); err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}

	wantErr := errors.New("torrent rejected")

	w := &mainWindow{
		h: &handlers{
			addTorrentFile: func(io.Reader) (int64, error) {
				return 0, wantErr
			},
		},
	}

	err := w.addTorrentFile(path)

	if !errors.Is(err, wantErr) {
		t.Errorf("expected error %v, got %v", wantErr, err)
	}
}
