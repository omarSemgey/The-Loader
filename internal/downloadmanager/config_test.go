package downloadmanager

import (
	"testing"

	"github.com/omarSemgey/The-Loader/internal/configmanager"
	"github.com/omarSemgey/The-Loader/internal/database"
)

func newTestConfigManager(t *testing.T) *configmanager.ConfigManager {
	cm, _ := newTestConfigManagerWithDB(t)
	return cm
}

func TestGetConfigAfterShutdown(t *testing.T) {
	m := &Manager{}
	m.shuttingDown.Store(true)

	config := m.GetConfig()

	if config.DownloadDirectory != "" {
		t.Errorf("expected empty download directory, got %q", config.DownloadDirectory)
	}

	if config.MaxConnections != 0 {
		t.Errorf("expected 0 max connections, got %d", config.MaxConnections)
	}

	if len(config.SpeedProfiles) != 0 {
		t.Errorf("expected no speed profiles, got %d", len(config.SpeedProfiles))
	}
}

func TestUpdateConfigValueAfterShutdown(t *testing.T) {
	m := &Manager{}
	m.shuttingDown.Store(true)

	err := m.UpdateConfigValue("invalid-key", "value")
	if err != nil {
		t.Fatalf("expected no error after shutdown, got %v", err)
	}
}

func newTestConfigManagerWithDB(t *testing.T) (*configmanager.ConfigManager, *database.Store) {
	t.Helper()

	sqlDB, err := database.InitDB(t.TempDir() + "/test.db")
	if err != nil {
		t.Fatalf("failed to initialize database: %v", err)
	}

	db := database.NewDB(sqlDB)

	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("failed to close database: %v", err)
		}
	})

	cm, err := configmanager.NewConfigManager(db)
	if err != nil {
		t.Fatalf("failed to create config manager: %v", err)
	}

	if _, err := cm.InitConfigs(); err != nil {
		t.Fatalf("failed to initialize configs: %v", err)
	}

	return cm, db
}
