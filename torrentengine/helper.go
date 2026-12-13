package torrentengine

import (
	"github.com/anacrolix/torrent"
	"github.com/anacrolix/torrent/metainfo"
)

func (e *TorrentEngine) getInfoHash(id int64) (metainfo.Hash, error) {
	e.hashesMu.Lock()
	hash, exists := e.hashes[id]
	e.hashesMu.Unlock()

	if exists {
		return hash, nil
	}

	torrent, err := e.db.GetTorrent(id)

	if err != nil {
		return hash, err
	}

	hash = metainfo.NewHashFromHex(torrent.InfoHash)

	e.hashesMu.Lock()
	e.hashes[id] = hash
	e.hashesMu.Unlock()

	return hash, nil
}

func (e *TorrentEngine) FindTorrent(id int64) (*torrent.Torrent, error) {
	hash, err := e.getInfoHash(id)
	if err != nil {
		return nil, err
	}

	foundTorrent, exists := e.client.Torrent(hash)
	if !exists {
		return nil, ErrTorrentNotFound
	}

	return foundTorrent, nil
}
