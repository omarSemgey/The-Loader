package configmanager

import (
	"testing"

	"github.com/omarSemgey/The-Loader/internal/database"
)

func newTestConfigManager(t *testing.T) (*ConfigManager, *database.Store) {
	t.Helper()

	dbPath := t.TempDir() + "/test.db"
	sqlDB, err := database.InitDB(dbPath)
	if err != nil {
		t.Fatalf("initialize database: %v", err)
	}

	db := database.NewDB(sqlDB)
	manager, err := NewConfigManager(db)
	if err != nil {
		t.Fatalf("create config manager: %v", err)
	}

	if _, err := manager.InitConfigs(); err != nil {
		t.Fatalf("initialize configs: %v", err)
	}

	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Errorf("close database: %v", err)
		}
	})

	return manager, db
}

func TestConvertSpeedProfiles(t *testing.T) {
	profiles := []database.SpeedProfile{
		{ID: 1, Name: "Slow", MaxDownloadSpeed: 1000, Selected: true},
		{ID: 2, Name: "Fast", MaxDownloadSpeed: 5000},
	}

	result := convertSpeedProfiles(profiles)

	if len(result) != 2 {
		t.Fatalf("expected 2 profiles, got %d", len(result))
	}

	if result[0].Name != "Slow" || !result[0].Selected {
		t.Errorf("unexpected first profile: %+v", result[0])
	}
}

func TestCreateSpeedProfile(t *testing.T) {
	manager, _ := newTestConfigManager(t)

	if err := manager.CreateSpeedProfile("  Fast  ", 5000); err != nil {
		t.Fatalf("create speed profile: %v", err)
	}

	profiles := manager.GetSpeedProfiles()

	if len(profiles) != 1 {
		t.Fatalf("expected 1 profile, got %d", len(profiles))
	}

	if profiles[0].Name != "Fast" {
		t.Errorf("expected trimmed name 'Fast', got %q", profiles[0].Name)
	}

	if profiles[0].MaxDownloadSpeed != 5000 {
		t.Errorf("expected speed 5000, got %d", profiles[0].MaxDownloadSpeed)
	}
}

func TestCreateSpeedProfileInvalid(t *testing.T) {
	manager, _ := newTestConfigManager(t)

	tests := []struct {
		name        string
		profileName string
		speed       int64
	}{
		{"empty name", "   ", 1000},
		{"negative speed", "Fast", -1},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if err := manager.CreateSpeedProfile(test.profileName, test.speed); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}

func TestSelectSpeedProfile(t *testing.T) {
	manager, db := newTestConfigManager(t)

	if err := manager.CreateSpeedProfile("Slow", 1000); err != nil {
		t.Fatal(err)
	}

	if err := manager.CreateSpeedProfile("Fast", 5000); err != nil {
		t.Fatal(err)
	}

	profiles := manager.GetSpeedProfiles()
	selectedID := profiles[1].ID

	if err := manager.SelectSpeedProfile(selectedID); err != nil {
		t.Fatalf("select speed profile: %v", err)
	}

	profiles = manager.GetSpeedProfiles()

	if profiles[0].Selected || !profiles[1].Selected {
		t.Fatal("incorrect selected profile in config manager")
	}

	dbProfiles, err := db.GetSpeedProfiles()
	if err != nil {
		t.Fatal(err)
	}

	if !dbProfiles[1].Selected {
		t.Fatal("selected profile was not persisted to database")
	}
}

func TestSelectSpeedProfileNotFound(t *testing.T) {
	manager, _ := newTestConfigManager(t)

	if err := manager.SelectSpeedProfile(999); err == nil {
		t.Fatal("expected error for nonexistent profile")
	}
}

func TestDeleteSpeedProfile(t *testing.T) {
	manager, _ := newTestConfigManager(t)

	if err := manager.CreateSpeedProfile("Fast", 5000); err != nil {
		t.Fatal(err)
	}

	id := manager.GetSpeedProfiles()[0].ID

	if err := manager.DeleteSpeedProfile(id); err != nil {
		t.Fatalf("delete speed profile: %v", err)
	}

	if len(manager.GetSpeedProfiles()) != 0 {
		t.Fatal("expected profile to be removed")
	}
}

func TestDeleteSpeedProfileNotFound(t *testing.T) {
	manager, _ := newTestConfigManager(t)

	if err := manager.DeleteSpeedProfile(999); err == nil {
		t.Fatal("expected error for nonexistent profile")
	}
}
