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
			completed, total := selectedProgress(monitoredTorrent)
			e.monitor.UpdateDownloadProgress(id, completed)

			if total > 0 && completed >= total {
				err := e.db.SetTorrentCompleted(id)
				if err != nil {
					slog.Error("Could not mark torrent as completed", "torrent_id", id, "error", err)
				} else if e.onFinished != nil {
					e.onFinished(id, true)
				}

				monitoredTorrent.Drop()
				return
			}

		case <-monitoredTorrent.Closed():
			return
		}
	}
}
