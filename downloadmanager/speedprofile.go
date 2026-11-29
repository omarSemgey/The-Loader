package downloadmanager

import (
	"github.com/omarSemgey/The-Loader/configmanager"
)

func (m *Manager) CreateSpeedProfile(name string, maxDownloadSpeed int64) error {
	if m.shuttingDown.Load() {
		return nil
	}
	return m.configManager.CreateSpeedProfile(name, maxDownloadSpeed)
}

func (m *Manager) DeleteSpeedProfile(id int64) error {
	if m.shuttingDown.Load() {
		return nil
	}
	return m.configManager.DeleteSpeedProfile(id)
}

func (m *Manager) SelectSpeedProfile(id int64) error {
	if m.shuttingDown.Load() {
		return nil
	}
	err := m.configManager.SelectSpeedProfile(id)

	if err != nil {
		return err
	}

	m.initSpeedLimits()

	return m.db.SelectSpeedProfile(id)
}

func (m *Manager) GetSpeedProfiles() []configmanager.SpeedProfile {
	if m.shuttingDown.Load() {
		return nil
	}
	return m.configManager.GetSpeedProfiles()
}
