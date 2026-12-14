package main

import (
	"errors"
	"sync"
)

var ErrReceiverNil = errors.New("method receiver cannot not be nil")

type Config struct {
	WorkerCount int
	MaxRetries  int
	AppName     string
}

type ConfigManager struct {
	once   sync.Once
	config *Config
}

func (cm *ConfigManager) loadConfig() {
	cm.config = &Config{
		AppName:     "TaskManager",
		WorkerCount: 3,
		MaxRetries:  3,
	}
}

func (cm *ConfigManager) GetConfig() (Config, error) {
	if cm == nil {
		return Config{}, ErrReceiverNil
	}
	cm.once.Do(func() {
		cm.loadConfig()
	})
	return *cm.config, nil
}

func NewConfigManager() *ConfigManager {
	return &ConfigManager{}
}
