
package database

import (
	"database/sql"
	"fmt"
)

type SpeedProfile struct {
	ID               int64
	Name             string
	MaxDownloadSpeed int64
	Selected bool
}

func (s *Store) GetConfig() (map[string]string, error) {
	rows, err := s.db.Query(`
		SELECT key, value
		FROM config
	`)

	if err != nil {
		return nil, fmt.Errorf("get config: %w", err)
	}

	defer rows.Close()

	config := make(map[string]string)

	for rows.Next() {
		var key, value string

		if err := rows.Scan(&key, &value); err != nil {
			return nil, fmt.Errorf("scan config: %w", err)
		}

		config[key] = value
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate config: %w", err)
	}

	return config, nil
}

func (s *Store) GetConfigValue(key string) (string, error) {
	var value string

	err := s.db.QueryRow(`
		SELECT value
		FROM config
		WHERE key = ?
	`, key).Scan(&value)

	if err != nil {
		return "", fmt.Errorf("get config value %q: %w", key, err)
	}

	return value, nil
}

func (s *Store) SetConfigValue(key, value string) error {
	_, err := s.db.Exec(`
		INSERT INTO config (key, value)
		VALUES (?, ?)
		ON CONFLICT(key) DO UPDATE SET value = excluded.value
	`, key, value)

	if err != nil {
		return fmt.Errorf("set config value %q: %w", key, err)
	}

	return nil
}

func (s *Store) CreateSpeedProfile(profile SpeedProfile) (int64, error) {
	result, err := s.db.Exec(`
		INSERT INTO speed_profiles (name, max_download_speed)
		VALUES (?, ?)
	`, profile.Name, profile.MaxDownloadSpeed)
	
	if err != nil {
		return 0, fmt.Errorf("create speed profile: %w", err)
	}

	id, err := result.LastInsertId()
	if err != nil {
		return 0, fmt.Errorf("get speed profile ID: %w", err)
	}

	return id, nil
}

func (s *Store) GetSpeedProfiles() ([]SpeedProfile, error) {
	rows, err := s.db.Query(`
		SELECT id, name, max_download_speed, selected
		FROM speed_profiles
		ORDER BY id
	`)

	if err != nil {
		return nil, fmt.Errorf("get speed profiles: %w", err)
	}

	defer rows.Close()

	var profiles []SpeedProfile

	for rows.Next() {
		var profile SpeedProfile

		if err := rows.Scan(
			&profile.ID,
			&profile.Name,
			&profile.MaxDownloadSpeed,
			&profile.Selected,
		); err != nil {
			return nil, fmt.Errorf("scan speed profile: %w", err)
		}

		profiles = append(profiles, profile)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate speed profiles: %w", err)
	}

	return profiles, nil
}

func (s *Store) SelectSpeedProfile(id int64) error {
    tx, err := s.db.Begin()
    if err != nil {
        return fmt.Errorf("begin select speed profile transaction: %w", err)
    }
    defer tx.Rollback()

	_, err = tx.Exec(`
        UPDATE speed_profiles
        SET selected = FALSE
    `)

    if  err != nil {
        return fmt.Errorf("deselect speed profiles: %w", err)
    }

    result, err := tx.Exec(`
        UPDATE speed_profiles
        SET selected = TRUE
        WHERE id = ?
    `, id)

    if err != nil {
        return fmt.Errorf("select speed profile: %w", err)
    }

    affected, err := result.RowsAffected()

    if err != nil {
        return fmt.Errorf("check selected speed profile: %w", err)
    }
	
    if affected == 0 {
        return fmt.Errorf("speed profile %d not found", id)
    }

    if err := tx.Commit(); err != nil {
        return fmt.Errorf("commit speed profile selection: %w", err)
    }

    return nil
}

func (s *Store) DeleteSpeedProfile(id int64) error {
	result, err := s.db.Exec(`
		DELETE FROM speed_profiles
		WHERE id = ?
	`, id)
	if err != nil {
		return fmt.Errorf("delete speed profile: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check speed profile deletion: %w", err)
	}

	if rows == 0 {
		return sql.ErrNoRows
	}

	return nil
}

func (s *Store) SetConfigDefaults(values map[string]string) error {
	tx, err := s.db.Begin()

	if err != nil {
		return fmt.Errorf("begin config defaults transaction: %w", err)
	}

	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT OR IGNORE INTO config (key, value)
		VALUES (?, ?)
	`)

	if err != nil {
		return fmt.Errorf("prepare config defaults statement: %w", err)
	}
	
	defer stmt.Close()

	for key, value := range values {
		if _, err := stmt.Exec(key, value); err != nil {
			return fmt.Errorf("insert config default %q: %w", key, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit config defaults: %w", err)
	}

	return nil
}