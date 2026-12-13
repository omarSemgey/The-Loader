package torrentengine

import (
	"bytes"
	"log/slog"

	"github.com/anacrolix/torrent"
	"github.com/anacrolix/torrent/metainfo"
	"github.com/omarSemgey/The-Loader/database"
)

func (e *TorrentEngine) LoadTorrents() {
	torrents, err := e.db.GetTorrents()
	if err != nil {
		slog.Error("Could not get torrents from database", "error", err)
		return
	}

	for _, savedTorrent := range torrents {
		go func() {
			addedTorrent, err := e.addSavedTorrent(savedTorrent)
			if err != nil {
				slog.Error("Could not add torrent to client", "torrent_id", savedTorrent.ID, "error", err)
			}

			addedTorrent.DisallowDataDownload()

			if savedTorrent.State == database.Downloading {
				e.initialiseTorrent(savedTorrent.ID, addedTorrent)
				err := e.startTorrent(savedTorrent.ID, addedTorrent)
				if err != nil {
					slog.Error("failed to start torrent %v", err)
				}
			}
		}()
	}
}

func (e *TorrentEngine) addSavedTorrent(savedTorrent database.Torrent) (*torrent.Torrent, error) {
	if len(savedTorrent.Metainfo) > 0 {
		loaded, err := metainfo.Load(bytes.NewReader(savedTorrent.Metainfo))
		if err == nil {
			return e.client.AddTorrent(loaded)
		}
	}

	if savedTorrent.MagnetURI != "" {
		return e.client.AddMagnet(savedTorrent.MagnetURI)
	}

	return nil, ErrNoTorrentSource
}
