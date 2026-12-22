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
		foundTorrent.Drop()
		e.closeClientIfIdle()
	}

	return e.db.SetTorrentPaused(id)
}

func (e *TorrentEngine) Resume(id int64) error {
	foundTorrent, err := e.loadTorrent(id)

	if err != nil {
		return err
	}

	return e.startTorrent(id, foundTorrent)
}

func (e *TorrentEngine) Remove(id int64) error {
	foundTorrent, err := e.FindTorrent(id)
	if err != nil && !errors.Is(err, ErrTorrentNotFound) {
		return err
	}

	if err == nil {
		foundTorrent.Drop()
		e.closeClientIfIdle()
	}

	e.hashesMu.Lock()
	delete(e.hashes, id)
	e.hashesMu.Unlock()

	return nil
}

func (e *TorrentEngine) Retry(id int64) error {
    return e.Resume(id)
}