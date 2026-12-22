package torrentengine

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/anacrolix/torrent"
	"github.com/anacrolix/torrent/bencode"
	"github.com/anacrolix/torrent/metainfo"
	"github.com/omarSemgey/The-Loader/database"
	"github.com/omarSemgey/The-Loader/monitor"
	"golang.org/x/time/rate"
)

type torrentFixture struct {
	meta      metainfo.MetaInfo
	encoded   []byte
	name      string
	totalSize int64
	fileSizes map[string]int64
}

func newTestDB(t *testing.T) *database.Store {
	t.Helper()

	sqlDB, err := database.InitDB(filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatalf("failed to initialize database: %v", err)
	}

	db := database.NewDB(sqlDB)

	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("failed to close database: %v", err)
		}
	})

	return db
}

func newTestEngine(t *testing.T) *TorrentEngine {
	t.Helper()

	db := newTestDB(t)

	config := torrent.TestingConfig(t)
	config.DataDir = t.TempDir()

	client, err := torrent.NewClient(config)
	if err != nil {
		t.Fatalf("failed to create torrent client: %v", err)
	}

	engine := &TorrentEngine{
		client:          client,
		db:              db,
		monitor:         &monitor.Monitor{},
		hashes:          make(map[int64]metainfo.Hash),
		downloadLimiter: rate.NewLimiter(rate.Inf, 1024*1024),
		TorrentConfig: TorrentConfig{
			DownloadDirectory: config.DataDir,
			LimiterBurst:      1024 * 1024,
		},
		clientConfig: config,
	}

	t.Cleanup(engine.CloseTorrentEngine)

	return engine
}

func newTorrentFixture(t *testing.T) torrentFixture {
	t.Helper()

	root := filepath.Join(t.TempDir(), "test-bundle")

	files := map[string][]byte{
		"README.txt":   []byte("test readme"),
		"bin/app.bin":  []byte{1, 2, 3, 4, 5},
		"docs/help.md": []byte("help documentation"),
	}

	var totalSize int64
	fileSizes := make(map[string]int64, len(files))

	for name, contents := range files {
		path := filepath.Join(root, filepath.FromSlash(name))

		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatalf("failed to create fixture directory: %v", err)
		}

		if err := os.WriteFile(path, contents, 0644); err != nil {
			t.Fatalf("failed to create fixture file: %v", err)
		}

		size := int64(len(contents))
		fileSizes[name] = size
		totalSize += size
	}

	info := metainfo.Info{
		PieceLength: 16 * 1024,
	}

	if err := info.BuildFromFilePath(root); err != nil {
		t.Fatalf("failed to build torrent info: %v", err)
	}

	infoBytes, err := bencode.Marshal(info)
	if err != nil {
		t.Fatalf("failed to encode torrent info: %v", err)
	}

	meta := metainfo.MetaInfo{
		InfoBytes: bencode.Bytes(infoBytes),
	}

	var buffer bytes.Buffer

	if err := meta.Write(&buffer); err != nil {
		t.Fatalf("failed to encode torrent metadata: %v", err)
	}

	return torrentFixture{
		meta:      meta,
		encoded:   buffer.Bytes(),
		name:      info.BestName(),
		totalSize: totalSize,
		fileSizes: fileSizes,
	}
}

func addFixtureTorrent(t *testing.T, engine *TorrentEngine, fixture torrentFixture) (int64, *torrent.Torrent) {
	t.Helper()

	id, err := engine.db.CreateTorrent(database.Torrent{
		InfoHash: fixture.meta.HashInfoBytes().HexString(),
		Name:     fixture.name,
		State:    database.Queued,
	})
	if err != nil {
		t.Fatalf("failed to create torrent record: %v", err)
	}

	addedTorrent, err := engine.client.AddTorrent(&fixture.meta)
	if err != nil {
		t.Fatalf("failed to add fixture torrent to client: %v", err)
	}

	select {
	case <-addedTorrent.GotInfo():
	case <-time.After(5 * time.Second):
		t.Fatal("timed out waiting for torrent metadata")
	}

	return id, addedTorrent
}

func createTorrentRecord(t *testing.T, engine *TorrentEngine, record database.Torrent) int64 {
	t.Helper()

	id, err := engine.db.CreateTorrent(record)
	if err != nil {
		t.Fatalf("failed to create torrent record: %v", err)
	}

	return id
}

func testInfoHash(seed int) string {
	return fmt.Sprintf("%040x", seed)
}

func testMagnet(infoHash, name string) string {
	return "magnet:?xt=urn:btih:" + infoHash + "&dn=" + name
}

func waitForTorrentInitialization(t *testing.T, engine *TorrentEngine, id int64, expectedSize int64) {
	t.Helper()

	deadline := time.Now().Add(5 * time.Second)

	for time.Now().Before(deadline) {
		files, filesErr := engine.db.GetTorrentFiles(id)
		record, recordErr := engine.db.GetTorrent(id)

		if filesErr == nil &&
			recordErr == nil &&
			len(files) > 0 &&
			record.TotalSize == expectedSize &&
			len(record.Metainfo) > 0 {
			return
		}

		time.Sleep(10 * time.Millisecond)
	}

	t.Fatal("timed out waiting for torrent initialization")
}
