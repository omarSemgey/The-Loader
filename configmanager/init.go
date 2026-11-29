package configmanager

import "fmt"

func (c *ConfigManager) InitConfigs() (*Config, error) {
	 err := c.db.SetConfigDefaults(defaultValues);
	 
	if err != nil {
		return nil, fmt.Errorf("initialize config defaults: %w", err)
	}

	values, err := c.db.GetConfig()

	if err != nil {
		return nil, fmt.Errorf("load config values: %w", err)
	}

	configs, err := c.parseConfig(values)

	if err != nil {
        return nil, fmt.Errorf("parse config: %w", err)
    }

	profiles, err := c.db.GetSpeedProfiles()

	if err != nil {
		return nil, fmt.Errorf("load speed profiles: %w", err)
	}

	configs.SpeedProfiles = convertSpeedProfiles(profiles)

	c.config = &configs

	err = validateConfig(configs)
	
	if err != nil {
		return nil, err
	}

	return &configs, nil
}