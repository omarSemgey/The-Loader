package database

import (
	"database/sql"
	"errors"
	"fmt"
)

var (
	ErrNotFound      = errors.New("not found")
	ErrAlreadyExists = errors.New("already exists")
)

func requireRowsAffected(result sql.Result, description string) error {
	affected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("check %s: %w", description, err)
	}

	if affected == 0 {
		return fmt.Errorf("%s: %w", description, ErrNotFound)
	}

	return nil
}
