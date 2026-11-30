package database

import (
	"path/filepath"
	"testing"
)

func newTestStore(t *testing.T) *Store {
    t.Helper()

    dbPath := filepath.Join(t.TempDir(), "test.db")

    db, err := InitDB(dbPath)
    if err != nil {
        t.Fatalf("failed to initialize test database: %v", err)
    }

    store := NewDB(db)

    t.Cleanup(func() {
        if err := store.Close(); err != nil {
            t.Errorf("failed to close test database: %v", err)
        }
    })

    return store
}

func createTestDownload(t *testing.T, s *Store) int64 {
	t.Helper()

	id, err := s.CreateDownload(Download{
		URL:       "https://example.com/file.zip",
		FilePath:  t.TempDir() + "/file.zip",
		FileSize:  1000,
		ChunkSize: 100,
		Headers:   map[string]string{"Accept": "*/*"},
	})

	if err != nil {
		t.Fatalf("CreateDownload failed: %v", err)
	}

	return id
}

