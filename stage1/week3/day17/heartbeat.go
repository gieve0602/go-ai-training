package main

import (
	"sync"
	"time"
)

const DefaultTimeout = 3 * time.Second

type HeartbeatManager struct {
	timeout       time.Duration
	lastHeartbeat time.Time
	mu            sync.Mutex
}

func NewHeartbeatManager(timeout time.Duration) *HeartbeatManager {
	if timeout <= 0 {
		timeout = DefaultTimeout
	}
	return &HeartbeatManager{
		timeout:       timeout,
		lastHeartbeat: time.Now(),
	}
}

func (h *HeartbeatManager) RecordHeartbeat() {
	h.mu.Lock()
	defer h.mu.Unlock()
	h.lastHeartbeat = time.Now()
}

func (h *HeartbeatManager) IsTimeout() bool {
	h.mu.Lock()
	defer h.mu.Unlock()
	return time.Since(h.lastHeartbeat) > h.timeout
}
