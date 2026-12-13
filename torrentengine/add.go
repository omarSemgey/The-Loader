package torrentengine

import (
	"errors"
	"fmt"
	"io"

	"github.com/anacrolix/torrent/metainfo"
	"github.com/omarSemgey/The-Loader/database"
)

func (e *TorrentEngine) AddTorrentFile(file io.Reader) (int64, error) {
	torrentMeta, err := metainfo.Load(file)
	if err != nil {
		return 0, fmt.Errorf("load torrent file: %w", err)
	}

	info, err := torrentMeta.UnmarshalInfo()
	if err != nil {
		return 0, fmt.Errorf("parse torrent info: %w", err)
	}

	id, err := e.db.CreateTorrent(database.Torrent{
		InfoHash: torrentMeta.HashInfoBytes().HexString(),
		Name:     info.BestName(),
		State:    database.Queued,
	})
	if err != nil {
		return 0, err
	}

	addedTorrent, err := e.client.AddTorrent(torrentMeta)
	if err != nil {
		return 0, errors.Join(err, e.db.SetTorrentFailed(id))
	}

	addedTorrent.DisallowDataDownload()

	go e.startTorrent(id, addedTorrent)

	return id, nil
}

func (e *TorrentEngine) AddMagnet(magnetURI string) (int64, error) {
	magnet, err := metainfo.ParseMagnetUri(magnetURI)
	if err != nil {
		return 0, err
	}

	id, err := e.db.CreateTorrent(database.Torrent{
		InfoHash:  magnet.InfoHash.HexString(),
		Name:      magnet.DisplayName,
		MagnetURI: magnetURI,
		State:     database.Queued,
	})

	if err != nil {
		return 0, err
	}

	addedTorrent, err := e.client.AddMagnet(magnetURI)

	if err != nil {
		return 0, errors.Join(err, e.db.SetTorrentFailed(id))
	}

	addedTorrent.DisallowDataDownload()
	go e.startTorrent(id, addedTorrent)

	return id, nil
}
