package torrentengine

import (
	"log/slog"
	"time"

	"github.com/anacrolix/torrent"
)

func (e *TorrentEngine) monitorTorrent(id int64, monitoredTorrent *torrent.Torrent) {
	ticker := time.NewTicker(time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			completed, _ := e.progress(id, monitoredTorrent)
			e.monitor.UpdateDownloadProgress(id, completed)
			err := e.db.SetTorrentDownloadedBytes(id, completed)
			if err != nil {
				slog.Warn("Could not save torrent progress", "torrent_id", id, "error", err)
			}

			verified, wanted := selectedProgress(monitoredTorrent)
			if wanted > 0 && verified >= wanted {
				if err := e.db.SetTorrentCompleted(id); err != nil {
					slog.Error("Could not mark torrent as completed", "torrent_id", id, "error", err)
				} else if e.onFinished != nil {
					e.onFinished(id, true)
				}
				monitoredTorrent.Drop()
				e.closeClientIfIdle()
				return
			}

		case <-monitoredTorrent.Closed():
			return
		}
	}
}
