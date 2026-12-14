package main

import (
	"errors"
	"log"
	"net"
	"sync"
	"time"
)

type CheckStatus int

const (
	CheckInit CheckStatus = iota
	CheckRunning
	CheckStopped
)

var (
	ErrInvalidStatus      = errors.New("invalid checker status")
	ErrCheckerStopped     = errors.New("heartbeat checker stopped")
	ErrConnectionNotFound = errors.New("connection not found")
)

type HeartbeatEntry struct {
	conn          net.Conn
	lastHeartbeat time.Time
}

type HeartbeatEntrySnapShot struct {
	id            string
	lastHeartbeat time.Time
	entry         *HeartbeatEntry
}

type HeartbeatChecker struct {
	interval time.Duration
	entries  map[string]*HeartbeatEntry
	status   CheckStatus

	mu sync.Mutex

	stopCh chan struct{}
	doneCh chan struct{}

	stopOnce sync.Once
}

func NewHeartbeatChecker(interval time.Duration) *HeartbeatChecker {
	if interval <= 0 {
		interval = 1 * time.Second
	}
	return &HeartbeatChecker{
		interval: interval,
		entries:  make(map[string]*HeartbeatEntry),
		stopCh:   make(chan struct{}),
		doneCh:   make(chan struct{}),
	}
}

func (c *HeartbeatChecker) Register(id string, conn net.Conn) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.status == CheckStopped {
		return ErrCheckerStopped
	}
	c.entries[id] = &HeartbeatEntry{
		conn:          conn,
		lastHeartbeat: time.Now(),
	}
	return nil
}

func (c *HeartbeatChecker) RecordHeartbeat(id string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.status == CheckStopped {
		return ErrCheckerStopped
	}
	entry, ok := c.entries[id]
	if !ok {
		return ErrConnectionNotFound
	}
	entry.lastHeartbeat = time.Now()
	return nil
}

func (c *HeartbeatChecker) cleanupEntries(entries []HeartbeatEntrySnapShot) {
	for _, snapShot := range entries {
		remove := false
		c.mu.Lock()
		current, ok := c.entries[snapShot.id]
		if ok && current == snapShot.entry &&
			time.Since(current.lastHeartbeat) > 3*c.interval {
			delete(c.entries, snapShot.id)
			remove = true
		}
		c.mu.Unlock()

		if remove {
			log.Printf("connection-[%s]: timeout \n", snapShot.id)
			if err := snapShot.entry.conn.Close(); err != nil {
				log.Printf("connection-[%s]: close failed, %v\n", snapShot.id, err)
			}
		}
	}
}

func (c *HeartbeatChecker) checkTimeout() {
	c.mu.Lock()
	entries := make([]HeartbeatEntrySnapShot, 0, len(c.entries))
	for id, entry := range c.entries {
		entries = append(entries, HeartbeatEntrySnapShot{
			id:            id,
			lastHeartbeat: entry.lastHeartbeat,
			entry:         entry,
		})
	}
	c.mu.Unlock()
	c.cleanupEntries(entries)
}

func (c *HeartbeatChecker) Start() error {
	c.mu.Lock()
	if c.status != CheckInit {
		c.mu.Unlock()
		return ErrInvalidStatus
	}
	c.status = CheckRunning
	c.mu.Unlock()
	ticker := time.NewTicker(c.interval)

	go func() {
		defer close(c.doneCh)
		defer ticker.Stop()
		for {
			select {
			case <-ticker.C:
				c.checkTimeout()
			case <-c.stopCh:
				return
			}
		}
	}()

	return nil
}

func (c *HeartbeatChecker) Stop() {
	c.mu.Lock()
	switch c.status {
	case CheckInit:
		c.status = CheckStopped
		close(c.stopCh)
		close(c.doneCh)
	case CheckRunning:
		c.status = CheckStopped
		close(c.stopCh)
	case CheckStopped:
	}
	c.mu.Unlock()
	<-c.doneCh
}
