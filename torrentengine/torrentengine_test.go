package torrentengine

import (
	"bytes"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/omarSemgey/The-Loader/database"
	"github.com/omarSemgey/The-Loader/monitor"
	"golang.org/x/time/rate"
)

func TestAddTorrentFile(t *testing.T) {
	engine := newTestEngine(t)
	fixture := newTorrentFixture(t)

	id, err := engine.AddTorrentFile(bytes.NewReader(fixture.encoded))
	if err != nil {
		t.Fatalf("AddTorrentFile failed: %v", err)
	}

	record, err := engine.db.GetTorrent(id)
	if err != nil {
		t.Fatalf("failed to retrieve torrent: %v", err)
	}

	if record.Name != fixture.name {
		t.Errorf("expected name %q, got %q", fixture.name, record.Name)
	}

	if record.InfoHash != fixture.meta.HashInfoBytes().HexString() {
		t.Errorf("unexpected info hash: %q", record.InfoHash)
	}

	if record.State != database.Queued {
		t.Errorf("expected queued state, got %q", record.State)
	}

	waitForTorrentInitialization(t, engine, id, fixture.totalSize)

	if _, err := engine.db.GetTorrentFiles(id); err != nil {
		t.Fatalf("could not retrieve saved torrent files: %v", err)
	}
}

func TestAddTorrentFileInvalid(t *testing.T) {
	engine := newTestEngine(t)

	_, err := engine.AddTorrentFile(strings.NewReader("invalid torrent"))
	if err == nil {
		t.Fatal("expected error for invalid torrent metadata")
	}

	torrents, err := engine.db.GetTorrents()
	if err != nil {
		t.Fatalf("failed to retrieve torrents: %v", err)
	}

	if len(torrents) != 0 {
		t.Errorf("expected no torrent records, got %d", len(torrents))
	}
}

func TestAddMagnet(t *testing.T) {
	engine := newTestEngine(t)

	hash := testInfoHash(1)
	uri := testMagnet(hash, "test-magnet")

	id, err := engine.AddMagnet(uri)
	if err != nil {
		t.Fatalf("AddMagnet failed: %v", err)
	}

	record, err := engine.db.GetTorrent(id)
	if err != nil {
		t.Fatalf("failed to retrieve torrent: %v", err)
	}

	if record.InfoHash != hash {
		t.Errorf("expected info hash %q, got %q", hash, record.InfoHash)
	}

	if record.Name != "test-magnet" {
		t.Errorf("expected name %q, got %q", "test-magnet", record.Name)
	}

	if record.MagnetURI != uri {
		t.Errorf("expected magnet URI %q, got %q", uri, record.MagnetURI)
	}

	if record.State != database.Queued {
		t.Errorf("expected queued state, got %q", record.State)
	}
}

func TestAddMagnetInvalid(t *testing.T) {
	engine := newTestEngine(t)

	_, err := engine.AddMagnet("not-a-magnet")
	if err == nil {
		t.Fatal("expected error for invalid magnet URI")
	}

	torrents, err := engine.db.GetTorrents()
	if err != nil {
		t.Fatalf("failed to retrieve torrents: %v", err)
	}

	if len(torrents) != 0 {
		t.Errorf("expected no torrent records, got %d", len(torrents))
	}
}

func TestFindTorrent(t *testing.T) {
	engine := newTestEngine(t)

	hash := testInfoHash(2)
	id, err := engine.AddMagnet(testMagnet(hash, "find-test"))
	if err != nil {
		t.Fatalf("AddMagnet failed: %v", err)
	}

	found, err := engine.FindTorrent(id)
	if err != nil {
		t.Fatalf("FindTorrent failed: %v", err)
	}

	if found == nil {
		t.Fatal("expected torrent, got nil")
	}

	if found.InfoHash().HexString() != hash {
		t.Errorf("expected hash %q, got %q", hash, found.InfoHash().HexString())
	}
}

func TestFindTorrentNotLoaded(t *testing.T) {
	engine := newTestEngine(t)

	id := createTorrentRecord(t, engine, database.Torrent{
		InfoHash: testInfoHash(3),
		Name:     "not-loaded",
		State:    database.Queued,
	})

	_, err := engine.FindTorrent(id)

	if !errors.Is(err, ErrTorrentNotFound) {
		t.Fatalf("expected ErrTorrentNotFound, got %v", err)
	}
}

func TestFindTorrentDatabaseRecordNotFound(t *testing.T) {
	engine := newTestEngine(t)

	_, err := engine.FindTorrent(999)

	if err == nil {
		t.Fatal("expected error for nonexistent database record")
	}
}

func TestGetInfoHashCaching(t *testing.T) {
	engine := newTestEngine(t)

	hash := testInfoHash(4)
	id := createTorrentRecord(t, engine, database.Torrent{
		InfoHash: hash,
		Name:     "cached-hash",
		State:    database.Queued,
	})

	first, err := engine.getInfoHash(id)
	if err != nil {
		t.Fatalf("first getInfoHash failed: %v", err)
	}

	second, err := engine.getInfoHash(id)
	if err != nil {
		t.Fatalf("second getInfoHash failed: %v", err)
	}

	if first != second {
		t.Error("expected cached info hash to remain unchanged")
	}

	if first.HexString() != hash {
		t.Errorf("expected hash %q, got %q", hash, first.HexString())
	}
}

func TestSetTorrentFinishedCallback(t *testing.T) {
	engine := &TorrentEngine{}

	called := false

	engine.SetTorrentFinishedCallback(func(id int64, completed bool) {
		called = true

		if id != 42 {
			t.Errorf("expected torrent ID 42, got %d", id)
		}

		if !completed {
			t.Error("expected completed to be true")
		}
	})

	if engine.onFinished == nil {
		t.Fatal("expected callback to be registered")
	}

	engine.onFinished(42, true)

	if !called {
		t.Fatal("callback was not executed")
	}
}

func TestSetMaxDownloadSpeed(t *testing.T) {
	engine := newTestEngine(t)

	tests := []struct {
		name  string
		speed int64
		want  rate.Limit
	}{
		{"positive limit", 1024 * 1024, rate.Limit(1024 * 1024)},
		{"zero means unlimited", 0, rate.Inf},
		{"negative means unlimited", -1, rate.Inf},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			engine.SetMaxDownloadSpeed(test.speed)

			if got := engine.downloadLimiter.Limit(); got != test.want {
				t.Errorf("expected limit %v, got %v", test.want, got)
			}
		})
	}
}

func TestAddSavedTorrent(t *testing.T) {
	engine := newTestEngine(t)
	fixture := newTorrentFixture(t)

	added, err := engine.addSavedTorrent(database.Torrent{
		InfoHash: fixture.meta.HashInfoBytes().HexString(),
		Name:     fixture.name,
		Metainfo: fixture.encoded,
	})
	if err != nil {
		t.Fatalf("addSavedTorrent failed: %v", err)
	}

	select {
	case <-added.GotInfo():
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for restored metadata")
	}

	if added.Info() == nil {
		t.Fatal("expected restored torrent metadata")
	}

	if added.Name() != fixture.name {
		t.Errorf("expected name %q, got %q", fixture.name, added.Name())
	}
}

func TestAddSavedTorrentFallsBackToMagnet(t *testing.T) {
	engine := newTestEngine(t)

	hash := testInfoHash(5)
	uri := testMagnet(hash, "fallback-test")

	added, err := engine.addSavedTorrent(database.Torrent{
		InfoHash:  hash,
		Metainfo:  []byte("invalid metainfo"),
		MagnetURI: uri,
	})
	if err != nil {
		t.Fatalf("expected magnet fallback to work, got %v", err)
	}

	if added == nil {
		t.Fatal("expected torrent, got nil")
	}

	if added.InfoHash().HexString() != hash {
		t.Errorf("expected hash %q, got %q", hash, added.InfoHash().HexString())
	}
}

func TestAddSavedTorrentNoSource(t *testing.T) {
	engine := newTestEngine(t)

	_, err := engine.addSavedTorrent(database.Torrent{
		InfoHash: testInfoHash(6),
		Name:     "missing-source",
	})

	if !errors.Is(err, ErrNoTorrentSource) {
		t.Fatalf("expected ErrNoTorrentSource, got %v", err)
	}
}

func TestAddSavedTorrentInvalidMetainfo(t *testing.T) {
	engine := newTestEngine(t)

	_, err := engine.addSavedTorrent(database.Torrent{
		InfoHash: testInfoHash(7),
		Metainfo: []byte("invalid"),
	})

	if !errors.Is(err, ErrNoTorrentSource) {
		t.Fatalf("expected ErrNoTorrentSource, got %v", err)
	}
}

func TestNewTorrentEngine(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	db := newTestDB(t)

	config := TorrentConfig{
		DownloadDirectory: t.TempDir(),
		LimiterBurst:      4096,
	}

	engine, err := NewTorrentEngine(config, db, &monitor.Monitor{})
	if err != nil {
		t.Fatalf("NewTorrentEngine failed: %v", err)
	}

	t.Cleanup(engine.CloseTorrentEngine)

	if engine.client != nil {
		t.Fatal("expected no torrent client until one is needed")
	}

	if engine.TorrentConfig != config {
		t.Errorf("expected config %+v, got %+v",
			config, engine.TorrentConfig)
	}

	if engine.downloadLimiter.Burst() != config.LimiterBurst {
		t.Errorf("expected limiter burst %d, got %d",
			config.LimiterBurst, engine.downloadLimiter.Burst())
	}

	if engine.downloadLimiter.Limit() != rate.Inf {
		t.Errorf("expected unlimited initial speed, got %v",
			engine.downloadLimiter.Limit())
	}
}
