package torrentengine

import (
	"bytes"
	"testing"

	"github.com/anacrolix/torrent/metainfo"
	"github.com/omarSemgey/The-Loader/internal/database"
)

func TestMagnetURIKeepsOriginalMagnet(t *testing.T) {
	engine := newTestEngine(t)

	hash := testInfoHash(40)
	uri := testMagnet(hash, "original") + "&tr=udp%3A%2F%2Ftracker.example.com%3A80"

	id := createTorrentRecord(t, engine, database.Torrent{InfoHash: hash, Name: "original", MagnetURI: uri, State: database.Paused})

	got, err := engine.MagnetURI(id)
	if err != nil {
		t.Fatalf("MagnetURI failed: %v", err)
	}

	if got != uri {
		t.Errorf("expected the original magnet %q, got %q", uri, got)
	}
}

func TestMagnetURIFromTorrentFile(t *testing.T) {
	engine := newTestEngine(t)
	fixture := newTorrentFixture(t)

	fixture.meta.Announce = "udp://tracker.example.com:80/announce"

	var buffer bytes.Buffer
	if err := fixture.meta.Write(&buffer); err != nil {
		t.Fatalf("failed to encode torrent metadata: %v", err)
	}

	hash := fixture.meta.HashInfoBytes().HexString()

	id := createTorrentRecord(t, engine, database.Torrent{InfoHash: hash, Name: fixture.name, Metainfo: buffer.Bytes(), State: database.Paused})

	got, err := engine.MagnetURI(id)
	if err != nil {
		t.Fatalf("MagnetURI failed: %v", err)
	}

	parsed, err := metainfo.ParseMagnetUri(got)
	if err != nil {
		t.Fatalf("generated magnet is not valid: %v", err)
	}

	if parsed.InfoHash.HexString() != hash {
		t.Errorf("expected hash %q, got %q", hash, parsed.InfoHash.HexString())
	}

	if parsed.DisplayName != fixture.name {
		t.Errorf("expected name %q, got %q", fixture.name, parsed.DisplayName)
	}

	if len(parsed.Trackers) != 1 || parsed.Trackers[0] != fixture.meta.Announce {
		t.Errorf("expected tracker %q, got %v", fixture.meta.Announce, parsed.Trackers)
	}
}

func TestMagnetURINotFound(t *testing.T) {
	engine := newTestEngine(t)

	if _, err := engine.MagnetURI(999); err == nil {
		t.Fatal("expected error for nonexistent torrent")
	}
}