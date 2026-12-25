package torrentengine

import (
	"errors"
	"testing"

	"github.com/anacrolix/torrent/types"
)

func TestSaveFiles(t *testing.T) {
	engine := newTestEngine(t)
	fixture := newTorrentFixture(t)

	id, added := addFixtureTorrent(t, engine, fixture)

	if err := engine.saveFiles(id, added); err != nil {
		t.Fatalf("saveFiles failed: %v", err)
	}

	files, err := engine.db.GetTorrentFiles(id)
	if err != nil {
		t.Fatalf("failed to retrieve torrent files: %v", err)
	}

	if len(files) != len(fixture.fileSizes) {
		t.Fatalf("expected %d files, got %d",
			len(fixture.fileSizes), len(files))
	}

	found := make(map[string]bool)

	for _, file := range files {
		expectedSize, exists := fixture.fileSizes[file.Path]
		if !exists {
			t.Errorf("unexpected file path %q", file.Path)
			continue
		}

		if file.Size != expectedSize {
			t.Errorf("file %q: expected size %d, got %d",
				file.Path, expectedSize, file.Size)
		}

		if !file.Selected {
			t.Errorf("file %q should initially be selected", file.Path)
		}

		found[file.Path] = true
	}

	for path := range fixture.fileSizes {
		if !found[path] {
			t.Errorf("missing file %q", path)
		}
	}
}

func TestApplySelection(t *testing.T) {
	engine := newTestEngine(t)
	fixture := newTorrentFixture(t)

	id, added := addFixtureTorrent(t, engine, fixture)

	if err := engine.saveFiles(id, added); err != nil {
		t.Fatalf("saveFiles failed: %v", err)
	}

	if err := engine.db.SetTorrentFilesSelected(id, []int{1}); err != nil {
		t.Fatalf("failed to save selection: %v", err)
	}

	if err := engine.applySelection(id, added); err != nil {
		t.Fatalf("applySelection failed: %v", err)
	}

	files := added.Files()

	var selectedSize int64

	for index, file := range files {
		want := types.PiecePriorityNone

		if index == 1 {
			want = types.PiecePriorityNormal
			selectedSize = file.Length()
		}

		if got := file.Priority(); got != want {
			t.Errorf("file %d: expected priority %v, got %v",
				index, want, got)
		}
	}

	_, total := selectedProgress(added)

	if total != selectedSize {
		t.Errorf("expected selected size %d, got %d", selectedSize, total)
	}
}

func TestSetSelectedFiles(t *testing.T) {
	engine := newTestEngine(t)
	fixture := newTorrentFixture(t)

	id, added := addFixtureTorrent(t, engine, fixture)

	if err := engine.saveFiles(id, added); err != nil {
		t.Fatalf("saveFiles failed: %v", err)
	}

	if err := engine.SetSelectedFiles(id, []int{0, 2}); err != nil {
		t.Fatalf("SetSelectedFiles failed: %v", err)
	}

	selected := added.Files()

	for index, file := range selected {
		want := types.PiecePriorityNone

		if index == 0 || index == 2 {
			want = types.PiecePriorityNormal
		}

		if got := file.Priority(); got != want {
			t.Errorf("file %d: expected priority %v, got %v",
				index, want, got)
		}
	}

	rows, err := engine.db.GetTorrentFiles(id)
	if err != nil {
		t.Fatalf("failed to retrieve selected files: %v", err)
	}

	for _, row := range rows {
		want := row.Index == 0 || row.Index == 2

		if row.Selected != want {
			t.Errorf("file %d: expected selected %t, got %t",
				row.Index, want, row.Selected)
		}
	}
}

func TestSetSelectedFilesEmpty(t *testing.T) {
	engine := newTestEngine(t)

	err := engine.SetSelectedFiles(999, nil)

	if !errors.Is(err, ErrNoFilesSelected) {
		t.Fatalf("expected ErrNoFilesSelected, got %v", err)
	}
}

func TestSetSelectedFilesInvalidIndex(t *testing.T) {
	engine := newTestEngine(t)
	fixture := newTorrentFixture(t)

	id, added := addFixtureTorrent(t, engine, fixture)

	err := engine.SetSelectedFiles(id, []int{len(added.Files())})

	if err == nil {
		t.Fatal("expected error for invalid file index")
	}
}

func TestSetSelectedFilesNegativeIndex(t *testing.T) {
	engine := newTestEngine(t)
	fixture := newTorrentFixture(t)

	id, _ := addFixtureTorrent(t, engine, fixture)

	err := engine.SetSelectedFiles(id, []int{-1})

	if err == nil {
		t.Fatal("expected error for negative file index")
	}
}

func TestSetSelectedFilesTorrentNotFound(t *testing.T) {
	engine := newTestEngine(t)

	err := engine.SetSelectedFiles(999, []int{0})

	if err == nil {
		t.Fatal("expected error for nonexistent torrent")
	}
}

func TestSetSelectedFilesMetadataNotReady(t *testing.T) {
	engine := newTestEngine(t)

	hash := testInfoHash(10)
	id, err := engine.AddMagnet(testMagnet(hash, "metadata-pending"))
	if err != nil {
		t.Fatalf("AddMagnet failed: %v", err)
	}

	err = engine.SetSelectedFiles(id, []int{0})

	if !errors.Is(err, ErrMetadataNotReady) {
		t.Fatalf("expected ErrMetadataNotReady, got %v", err)
	}
}

func TestSelectAll(t *testing.T) {
	engine := newTestEngine(t)
	fixture := newTorrentFixture(t)

	_, added := addFixtureTorrent(t, engine, fixture)

	for _, file := range added.Files() {
		file.SetPriority(types.PiecePriorityNone)
	}

	selectAll(added)

	for index, file := range added.Files() {
		if got := file.Priority(); got != types.PiecePriorityNormal {
			t.Errorf("file %d: expected normal priority, got %v",
				index, got)
		}
	}
}

func TestSelectedProgress(t *testing.T) {
	engine := newTestEngine(t)
	fixture := newTorrentFixture(t)

	_, added := addFixtureTorrent(t, engine, fixture)

	files := added.Files()

	files[0].SetPriority(types.PiecePriorityNone)
	files[1].SetPriority(types.PiecePriorityNormal)
	files[2].SetPriority(types.PiecePriorityNone)

	completed, total := selectedProgress(added)

	if completed != 0 {
		t.Errorf("expected 0 completed bytes, got %d", completed)
	}

	if total != files[1].Length() {
		t.Errorf("expected total %d, got %d", files[1].Length(), total)
	}
}
