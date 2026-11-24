package main

import (
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConfigManagerConcurrent(t *testing.T) {
	cm := &ConfigManager{}
	var wg sync.WaitGroup

	wg.Add(100)
	for range 100 {
		go func() {
			defer wg.Done()
			config, err := cm.GetConfig()
			assert.NoError(t, err)
			assert.Equal(t, "TaskManager", config.AppName)
		}()
	}
	wg.Wait()
}
