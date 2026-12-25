package downloadmanager

import (
	"log/slog"

	"github.com/omarSemgey/The-Loader/internal/configmanager"
)

func (m *Manager) GetConfig() configmanager.Config {
	if m.shuttingDown.Load() {
		return configmanager.Config{}
	}
	return m.configManager.GetConfig()
}

func (m *Manager) UpdateConfigValue(key, value string) error {
	if m.shuttingDown.Load() {
		return nil
	}
	err := m.configManager.SetConfigValue(key, value)

	if err != nil {
		return logFailure("change a setting", err, "setting", key, "new value", value)
	}

	slog.Info("A setting was changed.", "setting", key, "new value", value)

	return nil
}
