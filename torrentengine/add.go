package torrentengine

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"log/slog"

	"github.com/anacrolix/torrent"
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

	addedTorrent, err := e.addToClient(func(client *torrent.Client) (*torrent.Torrent, error) { return client.AddTorrent(torrentMeta) })
	if err != nil {
		return 0, errors.Join(err, e.db.SetTorrentFailed(id))
	}

	addedTorrent.DisallowDataDownload()

	go e.initialiseTorrent(id, addedTorrent)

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

	addedTorrent, err := e.addToClient(func(client *torrent.Client) (*torrent.Torrent, error) { return client.AddMagnet(magnetURI) })

	if err != nil {
		return 0, errors.Join(err, e.db.SetTorrentFailed(id))
	}

	addedTorrent.DisallowDataDownload()
	go e.initialiseTorrent(id, addedTorrent)

	return id, nil
}

func (e *TorrentEngine) initialiseTorrent(id int64, addedTorrent *torrent.Torrent) {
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
