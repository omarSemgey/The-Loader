package database

import "fmt"

type TorrentFile struct {
	TorrentID int64
	Index     int
	Path      string
	Size      int64
	Selected  bool
}

func (s *Store) SaveTorrentFiles(torrentID int64, files []TorrentFile) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin save torrent files transaction: %w", err)
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT OR IGNORE INTO torrent_files (torrent_id, file_index, path, size, selected)
		VALUES (?, ?, ?, ?, ?)
	`)

	if err != nil {
		return fmt.Errorf("prepare save torrent files statement: %w", err)
	}

	defer stmt.Close()

	for _, file := range files {
		if _, err := stmt.Exec(torrentID, file.Index, file.Path, file.Size, file.Selected); err != nil {
			return fmt.Errorf("save torrent file %d: %w", file.Index, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit torrent files: %w", err)
	}

	return nil
}

func (s *Store) GetTorrentFiles(torrentID int64) ([]TorrentFile, error) {
	rows, err := s.db.Query(`
		SELECT torrent_id, file_index, path, size, selected
		FROM torrent_files
		WHERE torrent_id = ?
		ORDER BY file_index
	`, torrentID)

	if err != nil {
		return nil, fmt.Errorf("get torrent files: %w", err)
	}

	defer rows.Close()

	var files []TorrentFile

	for rows.Next() {
		var file TorrentFile

		if err := rows.Scan(&file.TorrentID, &file.Index, &file.Path, &file.Size, &file.Selected); err != nil {
			return nil, fmt.Errorf("scan torrent file: %w", err)
		}

		files = append(files, file)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate torrent files: %w", err)
	}

	return files, nil
}

func (s *Store) SetTorrentFilesSelected(torrentID int64, selectedIndexes []int) error {
	tx, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin select torrent files transaction: %w", err)
	}
	defer tx.Rollback()

	_, err = tx.Exec(`
		UPDATE torrent_files
		SET selected = FALSE
		WHERE torrent_id = ?
	`, torrentID)

	if err != nil {
		return fmt.Errorf("deselect torrent files: %w", err)
	}

	stmt, err := tx.Prepare(`
		UPDATE torrent_files
		SET selected = TRUE
		WHERE torrent_id = ? AND file_index = ?
	`)

	if err != nil {
		return fmt.Errorf("prepare select torrent files statement: %w", err)
	}

	defer stmt.Close()

	for _, index := range selectedIndexes {
		if _, err := stmt.Exec(torrentID, index); err != nil {
			return fmt.Errorf("select torrent file %d: %w", index, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit torrent file selection: %w", err)
	}

	return nil
}

func (s *Store) SetTorrentTotalSize(torrentID, totalSize int64) error {
	_, err := s.db.Exec(`
		UPDATE torrents
		SET total_size = ?
		WHERE id = ?
	`, totalSize, torrentID)

	if err != nil {
		return fmt.Errorf("set torrent total size: %w", err)
	}

	return nil
}

