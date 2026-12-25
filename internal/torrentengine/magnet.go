package torrentengine

import (
	"bytes"
	"log/slog"

	"github.com/anacrolix/torrent/metainfo"
	"github.com/omarSemgey/The-Loader/internal/database"
)

func (e *Engine) MagnetURI(id int64) (string, error) {
	savedTorrent, err := e.db.GetTorrent(id)
	if err != nil {
		return "", err
	}

	return magnetURIFor(savedTorrent), nil
}

func magnetURIFor(savedTorrent database.Torrent) string {
	if savedTorrent.MagnetURI != "" {
		return savedTorrent.MagnetURI
	}

	magnet := metainfo.Magnet{
		InfoHash:    metainfo.NewHashFromHex(savedTorrent.InfoHash),
		DisplayName: savedTorrent.Name,
	}

	if len(savedTorrent.Metainfo) > 0 {
		loaded, err := metainfo.Load(bytes.NewReader(savedTorrent.Metainfo))
		if err != nil {
			slog.Warn("Could not read the saved torrent file, so the magnet link has no trackers", "torrent_id", savedTorrent.ID, "error", err)
		} else {
			magnet.Trackers = trackersOf(loaded)
		}
	}

	return magnet.String()
}

func trackersOf(torrentMetainfo *metainfo.MetaInfo) []string {
	seen := make(map[string]bool)
	var trackers []string

	addTracker := func(trackerURL string) {
		if trackerURL == "" || seen[trackerURL] {
			return
		}

		seen[trackerURL] = true
		trackers = append(trackers, trackerURL)
	}

	addTracker(torrentMetainfo.Announce)

	for _, tier := range torrentMetainfo.AnnounceList {
		for _, trackerURL := range tier {
			addTracker(trackerURL)
		}
	}

	return trackers
}