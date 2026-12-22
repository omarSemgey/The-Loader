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
		if savedTorrent.State != database.Downloading && savedTorrent.State != database.Queued {
			continue
		}
		
		addedTorrent, err := e.addSavedTorrent(savedTorrent)
		
		if err != nil {
			slog.Error("Could not add torrent to client", "torrent_id", savedTorrent.ID, "error", err)
			continue
		}

		addedTorrent.DisallowDataDownload()

		go func() {
			e.initialiseTorrent(savedTorrent.ID, addedTorrent)

			if savedTorrent.State != database.Downloading {
				return
			}

			err := e.startTorrent(savedTorrent.ID, addedTorrent)
			if err != nil {
				slog.Error("Could not start torrent", "torrent_id", savedTorrent.ID, "error", err)
			}
		}()
	}
}

func (e *TorrentEngine) addSavedTorrent(savedTorrent database.Torrent) (*torrent.Torrent, error) {
	if len(savedTorrent.Metainfo) > 0 {
		loaded, err := metainfo.Load(bytes.NewReader(savedTorrent.Metainfo))
		if err == nil {
			return e.addToClient(func(client *torrent.Client) (*torrent.Torrent, error) { return client.AddTorrent(loaded) })
		}
	}

	if savedTorrent.MagnetURI != "" {
		return e.addToClient(func(client *torrent.Client) (*torrent.Torrent, error) { return client.AddMagnet(savedTorrent.MagnetURI) })
	}

	return nil, ErrNoTorrentSource
}
