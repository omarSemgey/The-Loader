package torrentengine

import (
	"errors"
)

func (e *TorrentEngine) Pause(id int64) error {
	foundTorrent, err := e.FindTorrent(id)
	if err != nil && !errors.Is(err, ErrTorrentNotFound) {
		return err
	}

	if err == nil {
		foundTorrent.DisallowDataDownload()
	}

	return e.db.SetTorrentPaused(id)
}

func (e *TorrentEngine) Resume(id int64) error {
	foundTorrent, err := e.FindTorrent(id)

	if err != nil {
		return err
	}

	foundTorrent.AllowDataDownload()

	return e.db.SetTorrentDownloading(id)
}

func (e *TorrentEngine) Remove(id int64) error {
	foundTorrent, err := e.FindTorrent(id)
	if err != nil && !errors.Is(err, ErrTorrentNotFound) {
		return err
	}

	if err == nil {
		foundTorrent.Drop()
	}

	e.hashesMu.Lock()
	delete(e.hashes, id)
	e.hashesMu.Unlock()

	return nil
}
