package database

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
)

type Download struct {
	ID                  int64
	URL                 string
	State               DownloadState
	FilePath            string
	FileSize            int64
	RangeSupported      bool
	ChunkSize           int64
	ETag                string
	LastModified        string
	Checksum            string
	RequiresCredentials bool
	Referrer            string
	UserAgent           string
	Headers             map[string]string
}

type DownloadPart struct {
	ID            int64
	DownloadID    int64
	StartOffset   int64
	EndOffset     int64
	CurrentOffset int64
}

type DownloadRequestInfo struct {
	URL           string
	Cookie        string
	Authorization string
	Referrer      string
	UserAgent     string
	Headers       map[string]string
}

type DownloadState string

const (
	Downloading DownloadState = "downloading"
	Paused      DownloadState = "paused"
	Completed   DownloadState = "completed"
	Failed      DownloadState = "failed"
	Queued      DownloadState = "queued"
)

const downloadColumns = "id, url, state, file_path, total_file_size, range_supported, chunk_size, etag, last_modified, checksum, requires_credentials, referrer, user_agent, headers"

type rowScanner interface {
	Scan(destinations ...any) error
}

func scanDownload(scanner rowScanner) (Download, error) {
	var download Download
	var headersJSON string

	err := scanner.Scan(
		&download.ID,
		&download.URL,
		&download.State,
		&download.FilePath,
		&download.FileSize,
		&download.RangeSupported,
		&download.ChunkSize,
		&download.ETag,
		&download.LastModified,
		&download.Checksum,
		&download.RequiresCredentials,
		&download.Referrer,
		&download.UserAgent,
		&headersJSON,
	)

	if err != nil {
		return Download{}, err
	}

	err = json.Unmarshal([]byte(headersJSON), &download.Headers); 
	
	if err != nil {
		return Download{}, fmt.Errorf("decode download headers: %w", err)
	}

	return download, nil
}

func (s *Store) CreateDownload(download Download) (int64, error) {
	headersJSON, err := json.Marshal(download.Headers)

	if err != nil {
		return 0, fmt.Errorf("encode headers to create download %q: %w", download.URL, err)
	}

	result, err := s.db.Exec(`
		INSERT INTO downloads (
			url, state, file_path, total_file_size, range_supported,
			chunk_size, etag, last_modified, checksum, requires_credentials,
			referrer, user_agent, headers
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		download.URL,
		Queued,
		download.FilePath,
		download.FileSize,
		download.RangeSupported,
		download.ChunkSize,
		download.ETag,
		download.LastModified,
		download.Checksum,
		download.RequiresCredentials,
		download.Referrer,
		download.UserAgent,
		string(headersJSON),
	)

	if isUniqueViolation(err) {
		return 0, fmt.Errorf("download for file %q: %w", download.FilePath, ErrAlreadyExists)
	}

	if err != nil {
		return 0, fmt.Errorf("create download for %q: %w", download.URL, err)
	}

	downloadID, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("get ID of created download: %w", err)
	}

	return downloadID, nil
}

func (s *Store) GetDownload(downloadID int64) (Download, error) {
	download, err := scanDownload(s.db.QueryRow(`
		SELECT `+downloadColumns+`
		FROM downloads
		WHERE id = ?
	`, downloadID))

	if errors.Is(err, sql.ErrNoRows) {
		return Download{}, fmt.Errorf("download %d: %w", downloadID, ErrNotFound)
	}

	if err != nil {
		return Download{}, fmt.Errorf("get download %d: %w", downloadID, err)
	}

	return download, nil
}

func (s *Store) GetDownloads() ([]Download, error) {
	rows, err := s.db.Query(`
		SELECT ` + downloadColumns + `
		FROM downloads
		ORDER BY id DESC
	`)
	if err != nil {
		return nil, fmt.Errorf("get downloads: %w", err)
	}
	defer rows.Close()

	var downloads []Download

	for rows.Next() {
		download, err := scanDownload(rows)
		if err != nil {
			return nil, fmt.Errorf("scan download: %w", err)
		}

		downloads = append(downloads, download)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate downloads: %w", err)
	}

	return downloads, nil
}

func (s *Store) GetRunningDownloads() ([]Download, error) {
	rows, err := s.db.Query(`
		SELECT `+downloadColumns+`
		FROM downloads
		WHERE state = ?
		ORDER BY id DESC
	`, Downloading)
	if err != nil {
		return nil, fmt.Errorf("get running downloads: %w", err)
	}
	defer rows.Close()

	var downloads []Download

	for rows.Next() {
		download, err := scanDownload(rows)
		if err != nil {
			return nil, fmt.Errorf("scan running download: %w", err)
		}

		downloads = append(downloads, download)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate running downloads: %w", err)
	}

	return downloads, nil
}

func (s *Store) CreateDownloadParts(downloadID int64, parts []DownloadPart) error {
	transaction, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin creating parts for download %d: %w", downloadID, err)
	}
	defer transaction.Rollback()

	statement, err := transaction.Prepare(`
		INSERT INTO download_parts (
			download_id, start_offset, end_offset, current_offset
		)
		VALUES (?, ?, ?, ?)
	`)
	if err != nil {
		return fmt.Errorf("prepare part insert: %w", err)
	}
	defer statement.Close()

	for _, part := range parts {
		_, err := statement.Exec(downloadID, part.StartOffset, part.EndOffset, part.CurrentOffset)
		if err != nil {
			return fmt.Errorf("create part at offset %d for download %d: %w", part.StartOffset, downloadID, err)
		}
	}

	err = transaction.Commit()
	if err != nil {
		return fmt.Errorf("commit parts for download %d: %w", downloadID, err)
	}

	return nil
}

func (s *Store) UpdateDownloadPart(partID, currentOffset int64) error {
	result, err := s.db.Exec(`
		UPDATE download_parts
		SET current_offset = ?
		WHERE id = ?
	`, currentOffset, partID)
	if err != nil {
		return fmt.Errorf("update download part %d: %w", partID, err)
	}

	return requireRowsAffected(result, fmt.Sprintf("download part %d", partID))
}

func (s *Store) GetDownloadParts(downloadID int64) ([]DownloadPart, error) {
	rows, err := s.db.Query(`
		SELECT id, download_id, start_offset, end_offset, current_offset
		FROM download_parts
		WHERE download_id = ?
	`, downloadID)
	if err != nil {
		return nil, fmt.Errorf("get parts of download %d: %w", downloadID, err)
	}
	defer rows.Close()

	var parts []DownloadPart

	for rows.Next() {
		var part DownloadPart

		if err := rows.Scan(
			&part.ID,
			&part.DownloadID,
			&part.StartOffset,
			&part.EndOffset,
			&part.CurrentOffset,
		); err != nil {
			return nil, fmt.Errorf("scan download part: %w", err)
		}

		parts = append(parts, part)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate parts of download %d: %w", downloadID, err)
	}

	return parts, nil
}

func (s *Store) SetDownloadDownloading(downloadID int64) error {
	return s.setDownloadState(downloadID, Downloading)
}

func (s *Store) SetDownloadPaused(downloadID int64) error {
	return s.setDownloadState(downloadID, Paused)
}

func (s *Store) SetDownloadCompleted(downloadID int64) error {
	return s.setDownloadState(downloadID, Completed)
}

func (s *Store) SetDownloadFailed(downloadID int64) error {
	return s.setDownloadState(downloadID, Failed)
}

func (s *Store) SetDownloadQueued(downloadID int64) error {
	return s.setDownloadState(downloadID, Queued)
}

func (s *Store) SetDownloadRangeUnsupported(downloadID int64) error {
	transaction, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin marking download %d as range unsupported: %w", downloadID, err)
	}
	defer transaction.Rollback()

	result, err := transaction.Exec(`UPDATE downloads SET range_supported = 0 WHERE id = ?`, downloadID)
	if err != nil {
		return fmt.Errorf("clear range support of download %d: %w", downloadID, err)
	}

	err = requireRowsAffected(result, fmt.Sprintf("download %d", downloadID))
	if err != nil {
		return err
	}

	_, err = transaction.Exec(`DELETE FROM download_parts WHERE download_id = ?`, downloadID)
	if err != nil {
		return fmt.Errorf("delete parts of download %d: %w", downloadID, err)
	}

	err = transaction.Commit()
	if err != nil {
		return fmt.Errorf("commit marking download %d as range unsupported: %w", downloadID, err)
	}

	return nil
}

func (s *Store) setDownloadState(downloadID int64, state DownloadState) error {
	result, err := s.db.Exec(`
		UPDATE downloads
		SET state = ?
		WHERE id = ?
	`, state, downloadID)
	if err != nil {
		return fmt.Errorf("set download %d to %s: %w", downloadID, state, err)
	}

	return requireRowsAffected(result, fmt.Sprintf("download %d", downloadID))
}

func (s *Store) UpdateDownloadURL(downloadID int64, url string) error {
    result, err := s.db.Exec(`
        UPDATE downloads
        SET url = ?
        WHERE id = ?
    `, url, downloadID)
	
    if err != nil {
        return fmt.Errorf("update URL of download %d: %w", downloadID, err)
    }

    return requireRowsAffected(result, fmt.Sprintf("download %d", downloadID))
}

func (s *Store) UpdateDownloadInfo(downloadID int64, info DownloadRequestInfo) error {
	headers, err := json.Marshal(info.Headers)
	if err != nil {
		return fmt.Errorf("encode download headers: %w", err)
	}

	result, err := s.db.Exec(`
		UPDATE downloads
		SET
			url = ?,
			referrer = ?,
			user_agent = ?,
			headers = ?,
			requires_credentials = ?
		WHERE id = ?
	`,
		info.URL,
		info.Referrer,
		info.UserAgent,
		string(headers),
		info.Cookie != "" || info.Authorization != "",
		downloadID,
	)
	if err != nil {
		return fmt.Errorf("update download info: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check updated download: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("download %d not found", downloadID)
	}

	return nil
}

func (s *Store) DeleteDownload(downloadID int64) error {
	transaction, err := s.db.Begin()
	if err != nil {
		return fmt.Errorf("begin deleting download %d: %w", downloadID, err)
	}
	defer transaction.Rollback()

	_, err = transaction.Exec(`
		DELETE FROM download_parts
		WHERE download_id = ?
	`, downloadID)
	if err != nil {
		return fmt.Errorf("delete parts of download %d: %w", downloadID, err)
	}

	result, err := transaction.Exec(`
		DELETE FROM downloads
		WHERE id = ?
	`, downloadID)

	if err != nil {
		return fmt.Errorf("delete download %d: %w", downloadID, err)
	}

	err = requireRowsAffected(result, fmt.Sprintf("download %d", downloadID)); 

	if err != nil {
		return err
	}

	err = transaction.Commit(); 
	if err != nil {
		return fmt.Errorf("commit deletion of download %d: %w", downloadID, err)
	}

	return nil
}