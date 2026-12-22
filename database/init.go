package database

import (
	"database/sql"
	"fmt"
	"net/url"

	_ "modernc.org/sqlite"
)

type Store struct {
	db *sql.DB
}

func NewDB(db *sql.DB) *Store {
	return &Store{db: db}
}

func InitDB(databasePath string) (*sql.DB, error) {
	dsn := (&url.URL{
		Scheme:   "file",
		Path:     databasePath,
		RawQuery: "_pragma=journal_mode(WAL)&_pragma=busy_timeout(5000)&_pragma=foreign_keys(1)",
	}).String()

	db, err := sql.Open("sqlite", dsn)

	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	err = db.Ping()
	if err != nil {
		db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	err = InitSchema(db)

	if err != nil {
		return nil, err
	}

	return db, nil
}

func InitSchema(db *sql.DB) error {

	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS downloads (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			type TEXT NOT NULL DEFAULT 'http' CHECK (type = 'http'),
			url TEXT NOT NULL,
			state TEXT NOT NULL CHECK (state IN ('downloading', 'paused', 'completed', 'queued', 'failed')),
			file_path TEXT NOT NULL,
			total_file_size INTEGER NOT NULL,
			range_supported BOOL NOT NULL,
			chunk_size INTEGER NOT NULL,
			checksum TEXT NOT NULL DEFAULT '',
			etag TEXT NOT NULL DEFAULT '',
			last_modified TEXT NOT NULL DEFAULT '',
			requires_credentials BOOLEAN NOT NULL DEFAULT FALSE,
			referrer TEXT NOT NULL DEFAULT '',
			user_agent TEXT NOT NULL DEFAULT '',
			headers TEXT NOT NULL DEFAULT '{}'
		);

		CREATE TABLE IF NOT EXISTS torrents (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			type TEXT NOT NULL DEFAULT 'torrent' CHECK (type = 'torrent'),
			info_hash TEXT NOT NULL UNIQUE,
			name TEXT NOT NULL DEFAULT '',
			magnet_uri TEXT NOT NULL DEFAULT '',
			metainfo BLOB,
			state TEXT NOT NULL CHECK (state IN ('downloading', 'paused', 'completed', 'queued', 'failed')),
			total_size INTEGER NOT NULL DEFAULT 0,
			downloaded_bytes INTEGER NOT NULL DEFAULT 0
		);

		CREATE TABLE IF NOT EXISTS torrent_files (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			torrent_id INTEGER NOT NULL,
			file_index INTEGER NOT NULL,
			path TEXT NOT NULL,
			size INTEGER NOT NULL,
			selected BOOLEAN NOT NULL DEFAULT TRUE,
			FOREIGN KEY (torrent_id) REFERENCES torrents(id) ON DELETE CASCADE,
			UNIQUE(torrent_id, file_index)
		);

		CREATE TABLE IF NOT EXISTS download_parts (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			download_id INTEGER NOT NULL,
			start_offset INTEGER NOT NULL,
			end_offset INTEGER NOT NULL,
			current_offset INTEGER NOT NULL,
			FOREIGN KEY (download_id) REFERENCES downloads(id) ON DELETE CASCADE,
			UNIQUE(download_id, start_offset)
		);

		CREATE TABLE IF NOT EXISTS config (
			key TEXT PRIMARY KEY NOT NULL,
			value TEXT NOT NULL
		);

		CREATE TABLE IF NOT EXISTS speed_profiles (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL COLLATE NOCASE UNIQUE,
			max_download_speed INTEGER NOT NULL,
			selected BOOLEAN NOT NULL DEFAULT FALSE
		);
	`)

	if err != nil {
		db.Close()
		return fmt.Errorf("create tables: %w", err)
	}

	return nil
}
