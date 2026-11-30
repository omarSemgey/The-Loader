package configmanager

import (
	"fmt"
	"strings"

	"github.com/omarSemgey/The-Loader/database"
)

type SpeedProfile struct {
	ID               int64
	Name             string
	MaxDownloadSpeed int64
	Selected bool
}

func convertSpeedProfiles(profiles []database.SpeedProfile) []SpeedProfile {
	result := make([]SpeedProfile, 0, len(profiles))

	for _, profile := range profiles {
		result = append(result, SpeedProfile{
			ID:               profile.ID,
			Name:             profile.Name,
			MaxDownloadSpeed: profile.MaxDownloadSpeed,
			Selected: profile.Selected,
		})
	}

	return result
}

func (c *ConfigManager) CreateSpeedProfile(name string, maxDownloadSpeed int64) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	name = strings.TrimSpace(name)

	if name == "" {
		return fmt.Errorf("speed profile name cannot be empty")
	}

	if maxDownloadSpeed < 0 {
		return fmt.Errorf("speed profile download speed cannot be negative")
	}

	dbProfile := database.SpeedProfile{
		Name: name,
		MaxDownloadSpeed: maxDownloadSpeed,
	}

	id, err := c.db.CreateSpeedProfile(dbProfile)

	if err != nil {
		return fmt.Errorf("create speed profile: %w", err)
	}

	profile := SpeedProfile{
		Name: name,
		MaxDownloadSpeed: maxDownloadSpeed,
		ID: id,
	}

	c.config.SpeedProfiles = append(c.config.SpeedProfiles, profile)

	return nil
}

func (c *ConfigManager) SelectSpeedProfile(profileID int64) error {
	c.mu.Lock()
	defer c.mu.Unlock()
    c.mu.Lock()
    defer c.mu.Unlock()

    found := false

    for i := range c.config.SpeedProfiles {
        if c.config.SpeedProfiles[i].ID == profileID {
            found = true
        }
    }

    if !found {
        return fmt.Errorf("speed profile %d not found", profileID)
    }

	err := c.db.SelectSpeedProfile(profileID); 

    if err != nil {
        return fmt.Errorf("select speed profile: %w", err)
    }

    for i := range c.config.SpeedProfiles {
        c.config.SpeedProfiles[i].Selected = c.config.SpeedProfiles[i].ID == profileID
    }

    return nil
}

func (c *ConfigManager) DeleteSpeedProfile(id int64) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	err := c.db.DeleteSpeedProfile(id);
	
	if err != nil {
		return fmt.Errorf("delete speed profile: %w", err)
	}

	for i := range c.config.SpeedProfiles {
		if c.config.SpeedProfiles[i].ID == id {
			c.config.SpeedProfiles = append(
				c.config.SpeedProfiles[:i],
				c.config.SpeedProfiles[i+1:]...,
			)
			break
		}
	}

	return nil
}