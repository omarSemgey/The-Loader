package torrentengine

import (
	"bytes"
	"log/slog"

	"github.com/anacrolix/torrent"
)

func (e *TorrentEngine) startTorrent(id int64, addedTorrent *torrent.Torrent) {
	select {
	case <-addedTorrent.GotInfo():
	case <-addedTorrent.Closed():
		return
	}

	var buffer bytes.Buffer
	savedMetainfo := addedTorrent.Metainfo()

	err := savedMetainfo.Write(&buffer)
	if err == nil {
		err := e.db.SetTorrentMetadata(id, addedTorrent.Name(), addedTorrent.Length(), buffer.Bytes())
		if err != nil {
			slog.Error("Could not set torrent metadata", "torrent_id", id, "error", err)
		}
	}

	err = e.saveFiles(id, addedTorrent)
	if err == nil {
		err = e.applySelection(id, addedTorrent)
	}

	if err != nil {
		slog.Error("Could not apply the file selection, downloading every file", "torrent_id", id, "error", err)
		selectAll(addedTorrent)

		completed, total := selectedProgress(addedTorrent)
		e.monitor.RegisterDownload(id, completed, total)
	}

	go e.monitorTorrent(id, addedTorrent)
}
