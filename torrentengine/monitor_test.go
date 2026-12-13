package torrentengine

import (
	"testing"
	"time"
)

func TestMonitorTorrentStopsWhenClosed(t *testing.T) {
	engine := newTestEngine(t)
	fixture := newTorrentFixture(t)

	id, added := addFixtureTorrent(t, engine, fixture)

	done := make(chan struct{})

	go func() {
		engine.monitorTorrent(id, added)
		close(done)
	}()

	added.Drop()

	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("monitor did not stop after torrent was closed")
	}
}
