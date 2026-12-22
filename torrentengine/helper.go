package torrentengine

import (
	"errors"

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

	e.clientMu.Lock()
	defer e.clientMu.Unlock()
	if e.client == nil {
		return nil, ErrTorrentNotFound
	}

	foundTorrent, exists := e.client.Torrent(hash)

	if !exists {
		return nil, ErrTorrentNotFound
	}

	return foundTorrent, nil
}

func (e *TorrentEngine) loadTorrent(id int64) (*torrent.Torrent, error) {
    foundTorrent, err := e.FindTorrent(id)

    if !errors.Is(err, ErrTorrentNotFound) {
        return foundTorrent, err
    }
	
    savedTorrent, err := e.db.GetTorrent(id)
    if err != nil {
        return nil, err
    }

    addedTorrent, err := e.addSavedTorrent(savedTorrent)
	
    if err != nil {
        return nil, err
    }

    addedTorrent.DisallowDataDownload()
	if addedTorrent.Info() != nil {
		e.initialiseTorrent(id, addedTorrent)
	} else {
		go e.initialiseTorrent(id, addedTorrent)
	}
    return addedTorrent, nil
}

func (e *TorrentEngine) PeerCounts(id int64) (peers, seeders int) {
    foundTorrent, err := e.FindTorrent(id)
    if err != nil {
        return 0, 0
    }
    stats := foundTorrent.Stats()
    return stats.ActivePeers, stats.ConnectedSeeders
}