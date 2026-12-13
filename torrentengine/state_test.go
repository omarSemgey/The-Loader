package torrentengine

import (
	"errors"
	"testing"
	"time"

	"github.com/anacrolix/torrent/metainfo"
	"github.com/omarSemgey/The-Loader/database"
)

func TestPauseTorrentNotLoaded(t *testing.T) {
	engine := newTestEngine(t)

	id := createTorrentRecord(t, engine, database.Torrent{
		InfoHash: testInfoHash(20),
		Name:     "paused-test",
		State:    database.Queued,
	})

	if err := engine.Pause(id); err != nil {
		t.Fatalf("Pause failed: %v", err)
	}

	record, err := engine.db.GetTorrent(id)
	if err != nil {
		t.Fatalf("failed to retrieve torrent: %v", err)
	}

	if record.State != database.Paused {
		t.Errorf("expected paused state, got %q", record.State)
	}
}

func TestPauseTorrentLoaded(t *testing.T) {
	engine := newTestEngine(t)

	id, err := engine.AddMagnet(testMagnet(testInfoHash(21), "pause-test"))
	if err != nil {
		t.Fatalf("AddMagnet failed: %v", err)
	}

	if err := engine.Pause(id); err != nil {
		t.Fatalf("Pause failed: %v", err)
	}

	record, err := engine.db.GetTorrent(id)
	if err != nil {
		t.Fatalf("failed to retrieve torrent: %v", err)
	}

	if record.State != database.Paused {
		t.Errorf("expected paused state, got %q", record.State)
	}
}

func TestResumeTorrent(t *testing.T) {
	engine := newTestEngine(t)

	id, err := engine.AddMagnet(testMagnet(testInfoHash(22), "resume-test"))
	if err != nil {
		t.Fatalf("AddMagnet failed: %v", err)
	}

	if err := engine.Pause(id); err != nil {
		t.Fatalf("Pause failed: %v", err)
	}

	if err := engine.Resume(id); err != nil {
		t.Fatalf("Resume failed: %v", err)
	}

	record, err := engine.db.GetTorrent(id)
	if err != nil {
		t.Fatalf("failed to retrieve torrent: %v", err)
	}

	if record.State != database.Downloading {
		t.Errorf("expected downloading state, got %q", record.State)
	}
}

func TestResumeTorrentNotLoaded(t *testing.T) {
	engine := newTestEngine(t)

	id := createTorrentRecord(t, engine, database.Torrent{
		InfoHash: testInfoHash(23),
		Name:     "resume-missing",
		State:    database.Paused,
	})

	err := engine.Resume(id)

	if !errors.Is(err, ErrTorrentNotFound) {
		t.Fatalf("expected ErrTorrentNotFound, got %v", err)
	}

	record, err := engine.db.GetTorrent(id)
	if err != nil {
		t.Fatalf("failed to retrieve torrent: %v", err)
	}

	if record.State != database.Paused {
		t.Errorf("expected paused state, got %q", record.State)
	}
}

func TestRemoveLoadedTorrent(t *testing.T) {
	engine := newTestEngine(t)

	hash := testInfoHash(24)

	id, err := engine.AddMagnet(testMagnet(hash, "remove-test"))
	if err != nil {
		t.Fatalf("AddMagnet failed: %v", err)
	}

	added, err := engine.FindTorrent(id)
	if err != nil {
		t.Fatalf("FindTorrent failed: %v", err)
	}

	if err := engine.Remove(id); err != nil {
		t.Fatalf("Remove failed: %v", err)
	}

	select {
	case <-added.Closed():
	case <-time.After(2 * time.Second):
		t.Fatal("torrent was not closed")
	}

	_, exists := engine.client.Torrent(metainfo.NewHashFromHex(hash))
	if exists {
		t.Fatal("torrent still exists in client after removal")
	}

	engine.hashesMu.Lock()
	_, cached := engine.hashes[id]
	engine.hashesMu.Unlock()

	if cached {
		t.Error("torrent hash was not removed from cache")
	}

	// Remove only unloads the torrent from the client.
	// The database record is intentionally preserved.
	if _, err := engine.db.GetTorrent(id); err != nil {
		t.Errorf("database record should still exist: %v", err)
	}
}

func TestRemoveTorrentNotLoaded(t *testing.T) {
	engine := newTestEngine(t)

	id := createTorrentRecord(t, engine, database.Torrent{
		InfoHash: testInfoHash(25),
		Name:     "remove-unloaded",
		State:    database.Queued,
	})

	// Populate the hash cache first.
	if _, err := engine.getInfoHash(id); err != nil {
		t.Fatalf("getInfoHash failed: %v", err)
	}

	if err := engine.Remove(id); err != nil {
		t.Fatalf("Remove failed: %v", err)
	}

	engine.hashesMu.Lock()
	_, cached := engine.hashes[id]
	engine.hashesMu.Unlock()

	if cached {
		t.Error("expected cached hash to be removed")
	}
}

func TestLoadTorrents(t *testing.T) {
	engine := newTestEngine(t)

	queuedHash := testInfoHash(26)
	pausedHash := testInfoHash(27)
	completedHash := testInfoHash(28)
	failedHash := testInfoHash(29)

	queuedID := createTorrentRecord(t, engine, database.Torrent{
		InfoHash:  queuedHash,
		Name:      "queued",
		MagnetURI: testMagnet(queuedHash, "queued"),
		State:     database.Queued,
	})

	pausedID := createTorrentRecord(t, engine, database.Torrent{
		InfoHash:  pausedHash,
		Name:      "paused",
		MagnetURI: testMagnet(pausedHash, "paused"),
		State:     database.Paused,
	})

	createTorrentRecord(t, engine, database.Torrent{
		InfoHash:  completedHash,
		Name:      "completed",
		MagnetURI: testMagnet(completedHash, "completed"),
		State:     database.Completed,
	})

	createTorrentRecord(t, engine, database.Torrent{
		InfoHash:  failedHash,
		Name:      "failed",
		MagnetURI: testMagnet(failedHash, "failed"),
		State:     database.Failed,
	})

	engine.LoadTorrents()

	if _, err := engine.FindTorrent(queuedID); err != nil {
		t.Errorf("queued torrent was not restored: %v", err)
	}

	if _, err := engine.FindTorrent(pausedID); err != nil {
		t.Errorf("paused torrent was not restored: %v", err)
	}

	if _, exists := engine.client.Torrent(metainfo.NewHashFromHex(completedHash)); exists {
		t.Error("completed torrent should not be restored")
	}

	if _, exists := engine.client.Torrent(metainfo.NewHashFromHex(failedHash)); exists {
		t.Error("failed torrent should not be restored")
	}

	if got := len(engine.client.Torrents()); got != 2 {
		t.Errorf("expected 2 restored torrents, got %d", got)
	}
}

func TestLoadTorrentsWithoutSource(t *testing.T) {
	engine := newTestEngine(t)

	id := createTorrentRecord(t, engine, database.Torrent{
		InfoHash: testInfoHash(30),
		Name:     "missing-source",
		State:    database.Queued,
	})

	engine.LoadTorrents()

	_, err := engine.FindTorrent(id)

	if !errors.Is(err, ErrTorrentNotFound) {
		t.Errorf("expected torrent not to be loaded, got %v", err)
	}
}
