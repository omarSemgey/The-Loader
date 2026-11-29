
package configmanager

import "fmt"

func (c *ConfigManager) GetConfig() Config {
	c.mu.RLock()
	defer c.mu.RUnlock()

	config := *c.config
	config.SpeedProfiles = append([]SpeedProfile(nil), c.config.SpeedProfiles...)

	return config
}

func (c *ConfigManager) GetConfigValue(key string) (string, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	value, err := c.db.GetConfigValue(key)

	if err != nil {
		return "", fmt.Errorf("get config value %q: %w", key, err)
	}

	return value, nil
}

func (c *ConfigManager) SetConfigValue(key, value string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	values, err := c.db.GetConfig()

	if err != nil {
		return fmt.Errorf("load config values: %w", err)
	}

	values[key] = value

	config, err := c.parseConfig(values)

	if err != nil {
		return fmt.Errorf("validate config value %q: %w", key, err)
	}

	err = validateConfig(config)
	if err != nil {
		return err
	}

	err = c.db.SetConfigValue(key, value);

	if err != nil {
		return fmt.Errorf("save config value %q: %w", key, err)
	}

	config.SpeedProfiles = c.config.SpeedProfiles
	c.config = &config

	return nil
}

func (c *ConfigManager) GetSpeedProfiles() []SpeedProfile {
	c.mu.RLock()
	defer c.mu.RUnlock()

	return append([]SpeedProfile(nil), c.config.SpeedProfiles...)
}