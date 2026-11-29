package configmanager

import (
    "sync"

    "github.com/omarSemgey/The-Loader/database"
)

type ConfigManager struct {
    db     *database.Store
    config *Config
    mu     sync.RWMutex
}

func NewConfigManager(db *database.Store) (*ConfigManager, error) {
    manager := &ConfigManager{
        db:     db,
        config: &Config{},
    }

    return manager, nil
}