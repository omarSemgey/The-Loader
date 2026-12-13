package database

import (
	"database/sql"
	"errors"
	"fmt"
)

var ErrTorrentExists = errors.New("torrent already exists")

type Torrent struct {
	ID        int64
	InfoHash  string
	Name      string
	MagnetURI string
	Metainfo  []byte
	State     DownloadState
	TotalSize int64
}

const torrentColumns = `id, info_hash, name, magnet_uri, metainfo, state, total_size`

func scanTorrent(scanner rowScanner) (Torrent, error) {
	var torrent Torrent

	err := scanner.Scan(&torrent.ID, &torrent.InfoHash, &torrent.Name, &torrent.MagnetURI, &torrent.Metainfo, &torrent.State, &torrent.TotalSize)

	return torrent, err
}

func (s *Store) CreateTorrent(torrent Torrent) (int64, error) {
	var metainfo any

	if len(torrent.Metainfo) > 0 {
		metainfo = torrent.Metainfo
	}

	result, err := s.db.Exec(`
		INSERT INTO torrents (info_hash, name, magnet_uri, metainfo, state, total_size)
		VALUES (?, ?, ?, ?, ?, ?)
		ON CONFLICT(info_hash) DO NOTHING
	`, torrent.InfoHash, torrent.Name, torrent.MagnetURI, metainfo, torrent.State, torrent.TotalSize)

	if err != nil {
		return 0, fmt.Errorf("create torrent: %w", err)
	}

	affected, err := result.RowsAffected()

	if err != nil {
		return 0, fmt.Errorf("check created torrent: %w", err)
	}

	if affected == 0 {
		return 0, ErrTorrentExists
	}

	id, err := result.LastInsertId()

	if err != nil {
		return 0, fmt.Errorf("get torrent ID: %w", err)
	}

	return id, nil
}

func (s *Store) GetTorrent(id int64) (Torrent, error) {
	torrent, err := scanTorrent(s.db.QueryRow(`
        SELECT `+torrentColumns+`
        FROM torrents
        WHERE id = ?
    `, id))
	if err != nil {
		return Torrent{}, fmt.Errorf("get torrent %d: %w", id, err)
	}

	return torrent, nil
}

func (s *Store) GetRunningTorrents() ([]Torrent, error) {
	rows, err := s.db.Query(`
        SELECT `+torrentColumns+`
        FROM torrents
        WHERE state = ?
        ORDER BY id DESC
    `, Downloading)
	if err != nil {
		return nil, fmt.Errorf("get running torrents: %w", err)
	}
	defer rows.Close()

	var torrents []Torrent

	for rows.Next() {
		torrent, err := scanTorrent(rows)
		if err != nil {
			return nil, fmt.Errorf("scan running torrent: %w", err)
		}

		torrents = append(torrents, torrent)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate running torrents: %w", err)
	}

	return torrents, nil
}

func (s *Store) GetTorrents() ([]Torrent, error) {
	rows, err := s.db.Query(`
		SELECT id, info_hash, name, magnet_uri, metainfo, state, total_size
		FROM torrents
		ORDER BY id
	`)

	if err != nil {
		return nil, fmt.Errorf("get torrents: %w", err)
	}

	defer rows.Close()

	var torrents []Torrent

	for rows.Next() {
		torrent, err := scanTorrent(rows)

		if err != nil {
			return nil, fmt.Errorf("scan torrent: %w", err)
		}

		torrents = append(torrents, torrent)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate torrents: %w", err)
	}

	return torrents, nil
}

func (s *Store) GetTorrentSummaries() ([]Torrent, error) {
	rows, err := s.db.Query(`
		SELECT id, info_hash, name, magnet_uri, NULL, state, total_size
		FROM torrents
		ORDER BY id
	`)

	if err != nil {
		return nil, fmt.Errorf("get torrents: %w", err)
	}

	defer rows.Close()

	var torrents []Torrent

	for rows.Next() {
		torrent, err := scanTorrent(rows)

		if err != nil {
			return nil, fmt.Errorf("scan torrent: %w", err)
		}

		torrents = append(torrents, torrent)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate torrents: %w", err)
	}

	return torrents, nil
}

func (s *Store) UpdateTorrentState(id, state DownloadState) error {
	result, err := s.db.Exec(`
		UPDATE torrents
		SET state = ?
		WHERE id = ?
	`, state, id)

	if err != nil {
		return fmt.Errorf("update torrent state: %w", err)
	}

	affected, err := result.RowsAffected()

	if err != nil {
		return fmt.Errorf("check torrent state update: %w", err)
	}

	if affected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (s *Store) SetTorrentMetadata(id int64, name string, totalSize int64, metainfo []byte) error {
	result, err := s.db.Exec(`
		UPDATE torrents
		SET name = ?, total_size = ?, metainfo = ?
		WHERE id = ?
	`, name, totalSize, metainfo, id)

	if err != nil {
		return fmt.Errorf("set torrent metadata: %w", err)
	}

	affected, err := result.RowsAffected()

	if err != nil {
		return fmt.Errorf("check torrent metadata update: %w", err)
	}

	if affected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (s *Store) DeleteTorrent(id int64) error {
	result, err := s.db.Exec(`
		DELETE FROM torrents
		WHERE id = ?
	`, id)

	if err != nil {
		return fmt.Errorf("delete torrent: %w", err)
	}

	affected, err := result.RowsAffected()

	if err != nil {
		return fmt.Errorf("check torrent deletion: %w", err)
	}

	if affected == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (s *Store) SetTorrentDownloading(id int64) error {
	return s.setTorrentState(id, Downloading)
}

func (s *Store) SetTorrentPaused(id int64) error {
	return s.setTorrentState(id, Paused)
}

func (s *Store) SetTorrentCompleted(id int64) error {
	return s.setTorrentState(id, Completed)
}

func (s *Store) SetTorrentFailed(id int64) error {
	return s.setTorrentState(id, Failed)
}

func (s *Store) setTorrentState(id int64, state DownloadState) error {
	result, err := s.db.Exec(`
		UPDATE torrents
		SET state = ?
		WHERE id = ?
	`, state, id)
	if err != nil {
		return fmt.Errorf("set torrent %d to %s: %w", id, state, err)
	}

	return requireRowsAffected(result, fmt.Sprintf("torrent %d", id))
}
