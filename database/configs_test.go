package database

import (
	"database/sql"
	"errors"
	"reflect"
	"testing"
)

func TestSetConfigValue(t *testing.T) {
	s := newTestStore(t)

	if err := s.SetConfigValue("max_speed", "1000"); err != nil {
		t.Fatal(err)
	}

	value, err := s.GetConfigValue("max_speed")
	if err != nil {
		t.Fatal(err)
	}

	if value != "1000" {
		t.Errorf("expected 1000, got %s", value)
	}
}

func TestSetConfigValueOverwrite(t *testing.T) {
	s := newTestStore(t)

	s.SetConfigValue("max_speed", "1000")
	s.SetConfigValue("max_speed", "2000")

	value, err := s.GetConfigValue("max_speed")
	if err != nil {
		t.Fatal(err)
	}

	if value != "2000" {
		t.Errorf("expected 2000, got %s", value)
	}
}

func TestGetConfig(t *testing.T) {
	s := newTestStore(t)

	expected := map[string]string{
		"max_speed": "1000",
		"theme":     "dark",
	}

	for key, value := range expected {
		if err := s.SetConfigValue(key, value); err != nil {
			t.Fatal(err)
		}
	}

	got, err := s.GetConfig()
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(got, expected) {
		t.Errorf("expected %+v, got %+v", expected, got)
	}
}

func TestGetConfigValueNotFound(t *testing.T) {
	s := newTestStore(t)

	_, err := s.GetConfigValue("missing")

	if err == nil {
		t.Fatal("expected error for missing config key")
	}
}

func TestSetConfigDefaults(t *testing.T) {
	s := newTestStore(t)

	defaults := map[string]string{
		"max_speed": "1000",
		"theme":     "dark",
	}

	if err := s.SetConfigDefaults(defaults); err != nil {
		t.Fatal(err)
	}

	got, err := s.GetConfig()
	if err != nil {
		t.Fatal(err)
	}

	if !reflect.DeepEqual(got, defaults) {
		t.Errorf("expected %+v, got %+v", defaults, got)
	}
}

func TestSetConfigDefaultsDoesNotOverwrite(t *testing.T) {
	s := newTestStore(t)

	if err := s.SetConfigValue("theme", "light"); err != nil {
		t.Fatal(err)
	}

	if err := s.SetConfigDefaults(map[string]string{
		"theme": "dark",
	}); err != nil {
		t.Fatal(err)
	}

	value, err := s.GetConfigValue("theme")
	if err != nil {
		t.Fatal(err)
	}

	if value != "light" {
		t.Errorf("expected light, got %s", value)
	}
}

func TestCreateSpeedProfile(t *testing.T) {
	s := newTestStore(t)

	id, err := s.CreateSpeedProfile(SpeedProfile{
		Name:             "Unlimited",
		MaxDownloadSpeed: 0,
	})
	if err != nil {
		t.Fatal(err)
	}

	if id <= 0 {
		t.Errorf("expected positive ID, got %d", id)
	}

	profiles, err := s.GetSpeedProfiles()
	if err != nil {
		t.Fatal(err)
	}

	if len(profiles) != 1 {
		t.Fatalf("expected 1 profile, got %d", len(profiles))
	}

	if profiles[0].ID != id ||
		profiles[0].Name != "Unlimited" ||
		profiles[0].MaxDownloadSpeed != 0 {
		t.Errorf("unexpected profile: %+v", profiles[0])
	}
}

func TestGetSpeedProfiles(t *testing.T) {
	s := newTestStore(t)

	s.CreateSpeedProfile(SpeedProfile{Name: "Slow", MaxDownloadSpeed: 100})
	s.CreateSpeedProfile(SpeedProfile{Name: "Fast", MaxDownloadSpeed: 1000})

	profiles, err := s.GetSpeedProfiles()
	if err != nil {
		t.Fatal(err)
	}

	if len(profiles) != 2 {
		t.Fatalf("expected 2 profiles, got %d", len(profiles))
	}

	if profiles[0].Name != "Slow" || profiles[1].Name != "Fast" {
		t.Errorf("unexpected profile order: %+v", profiles)
	}
}

func TestSelectSpeedProfile(t *testing.T) {
	s := newTestStore(t)

	firstID, err := s.CreateSpeedProfile(SpeedProfile{Name: "Slow", MaxDownloadSpeed: 100})
	if err != nil {
		t.Fatal(err)
	}

	secondID, err := s.CreateSpeedProfile(SpeedProfile{Name: "Fast", MaxDownloadSpeed: 1000})
	if err != nil {
		t.Fatal(err)
	}

	if err := s.SelectSpeedProfile(firstID); err != nil {
		t.Fatal(err)
	}

	if err := s.SelectSpeedProfile(secondID); err != nil {
		t.Fatal(err)
	}

	profiles, err := s.GetSpeedProfiles()
	if err != nil {
		t.Fatal(err)
	}

	for _, profile := range profiles {
		expected := profile.ID == secondID

		if profile.Selected != expected {
			t.Errorf("profile %d: expected Selected=%v, got %v",
				profile.ID, expected, profile.Selected)
		}
	}
}

func TestSelectSpeedProfileNotFound(t *testing.T) {
	s := newTestStore(t)

	err := s.SelectSpeedProfile(999)

	if err == nil {
		t.Fatal("expected error for nonexistent profile")
	}
}

func TestDeleteSpeedProfile(t *testing.T) {
	s := newTestStore(t)

	id, err := s.CreateSpeedProfile(SpeedProfile{Name: "Slow", MaxDownloadSpeed: 100})
	if err != nil {
		t.Fatal(err)
	}

	if err := s.DeleteSpeedProfile(id); err != nil {
		t.Fatal(err)
	}

	profiles, err := s.GetSpeedProfiles()
	if err != nil {
		t.Fatal(err)
	}

	if len(profiles) != 0 {
		t.Errorf("expected no profiles, got %d", len(profiles))
	}
}

func TestDeleteSpeedProfileNotFound(t *testing.T) {
	s := newTestStore(t)

	err := s.DeleteSpeedProfile(999)

	if !errors.Is(err, sql.ErrNoRows) {
		t.Errorf("expected sql.ErrNoRows, got %v", err)
	}
}
