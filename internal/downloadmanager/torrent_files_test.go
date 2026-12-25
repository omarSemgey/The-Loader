package downloadmanager

import (
	"testing"

	"github.com/omarSemgey/The-Loader/internal/database"
)

func createTestTorrentRecord(t *testing.T, db *database.Store, name string) int64 {
	t.Helper()

	id, err := db.CreateTorrent(database.Torrent{
		InfoHash: "0123456789abcdef0123456789abcdef01234567",
		Name:     name,
		State:    database.Queued,
	})
	if err != nil {
		t.Fatalf("failed to create test torrent: %v", err)
	}

	return id
}

func TestGetTorrentFiles(t *testing.T) {
	m := newEventTestManager(t)

	const folderName = "ubuntu-26.04"

	id := createTestTorrentRecord(t, m.db, folderName)

	want := []TorrentFile{
		{
			TorrentID: id,
			Index:     0,
			Path:      "ubuntu.iso",
			Size:      1024,
			Selected:  true,
		},
		{
			TorrentID: id,
			Index:     1,
			Path:      "extras/readme.txt",
			Size:      512,
			Selected:  false,
		},
	}

	if err := m.db.SaveTorrentFiles(id, want); err != nil {
		t.Fatalf("failed to save torrent files: %v", err)
	}

	name, files, err := m.GetTorrentFiles(id)
	if err != nil {
		t.Fatalf("GetTorrentFiles failed: %v", err)
	}

	if name != folderName {
		t.Errorf("expected folder name %q, got %q", folderName, name)
	}

	if len(files) != len(want) {
		t.Fatalf("expected %d files, got %d", len(want), len(files))
	}

	gotByIndex := make(map[int]TorrentFile, len(files))
	for _, file := range files {
		gotByIndex[file.Index] = file
	}

	for _, expected := range want {
		got, exists := gotByIndex[expected.Index]
		if !exists {
			t.Errorf("missing file index %d", expected.Index)
			continue
		}

		if got.Path != expected.Path {
			t.Errorf("file %d: expected path %q, got %q",
				expected.Index, expected.Path, got.Path)
		}

		if got.Size != expected.Size {
			t.Errorf("file %d: expected size %d, got %d",
				expected.Index, expected.Size, got.Size)
		}

		if got.Selected != expected.Selected {
			t.Errorf("file %d: expected selected %t, got %t",
				expected.Index, expected.Selected, got.Selected)
		}
	}
}

func TestGetTorrentFilesNotFound(t *testing.T) {
	m := newEventTestManager(t)

	_, _, err := m.GetTorrentFiles(999)

	if err == nil {
		t.Fatal("expected error for nonexistent torrent")
	}
}

func TestGetTorrentFilesAfterShutdown(t *testing.T) {
	m := &Manager{}
	m.shuttingDown.Store(true)

	name, files, err := m.GetTorrentFiles(1)

	if err != nil {
		t.Errorf("expected no error after shutdown, got %v", err)
	}

	if name != "" {
		t.Errorf("expected empty folder name, got %q", name)
	}

	if files != nil {
		t.Errorf("expected nil files, got %v", files)
	}
}

func TestSetTorrentFilesAfterShutdown(t *testing.T) {
	m := &Manager{}
	m.shuttingDown.Store(true)

	err := m.SetTorrentFiles(1, []int{0}, true)

	if err != nil {
		t.Errorf("expected no error after shutdown, got %v", err)
	}
}
