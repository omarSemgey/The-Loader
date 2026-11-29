package database

import "fmt"

func (s *Store) Close() error {
	err := s.db.Close();
	
	if err != nil {
		return fmt.Errorf("close database: %w", err)
	}

	return nil
}