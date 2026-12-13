package torrentengine

import (
	"fmt"

	"github.com/anacrolix/torrent"
)

func (e *TorrentEngine) startTorrent(id int64, addedTorrent *torrent.Torrent) error {
	if err := e.db.SetTorrentDownloading(id); err != nil {
		return fmt.Errorf("failed to set torrent %d state to downloading: %w", id, err)
	}

	addedTorrent.AllowDataDownload()
	return nil
}
