package database

import (
	"database/sql"
	"errors"
	"fmt"

	"modernc.org/sqlite"
	sqlitelib "modernc.org/sqlite/lib"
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

func isUniqueViolation(err error) bool {
	var sqliteError *sqlite.Error

	return errors.As(err, &sqliteError) && sqliteError.Code() == sqlitelib.SQLITE_CONSTRAINT_UNIQUE
}
