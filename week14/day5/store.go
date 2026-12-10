package main

import (
	"errors"
	"sync"
	"time"
)

// 指标名称	类型	含义
// cache_entries_current	Gauge	当前缓存 Entry 数量
// cache_entries_created_total	Counter	累计创建 Entry 数量
// cache_entries_deleted_total	Counter	累计删除 Entry 数量
// cache_ttl_entries_evicted_total	Counter	TTL 累计淘汰数量
// cache_ttl_cleanup_running	Gauge	TTL 清理任务运行状态
// cache_ttl_cleanup_last_success_timestamp	Gauge	最近一次成功清理时间
//

type CacheMetric struct {
	entriesCurrent          int
	entriesCreatedTotal     int
	entriesDeletedTotal     int
	ttlEntriesEvictedTotal  int
	ttlCleanupRunning       bool
	ttlCleanupLastTimestamp time.Time
}

type Store struct {
	mu     sync.RWMutex
	items  map[string]*Entry
	metric CacheMetric
}

func NewStore() *Store {
	return &Store{
		items: make(map[string]*Entry),
	}
}

var ErrInvalidEntry = errors.New("invalid entry")

func (s *Store) Set(key string, entry *Entry) error {
	if entry == nil {
		return ErrInvalidEntry
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	_, exists := s.items[key]
	s.items[key] = entry
	if !exists {
		s.metric.entriesCurrent++
		s.metric.entriesCreatedTotal++
	}
	return nil
}

func (s *Store) Delete(key string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, exists := s.items[key]
	if !exists {
		return
	}
	delete(s.items, key)
	s.metric.entriesCurrent--
	s.metric.entriesDeletedTotal++
}

func (s *Store) EvictExpired(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, exists := s.items[key]
	if !exists {
		return false
	}

	now := time.Now()
	if entry.ExpiresAt.IsZero() || now.Before(entry.ExpiresAt) {
		return false
	}
	delete(s.items, key)
	s.metric.entriesCurrent--
	s.metric.entriesDeletedTotal++
	s.metric.ttlEntriesEvictedTotal++
	return true
}

func (s *Store) EvictExpiredEntries() int {
	s.mu.RLock()
	expiredEntryKeys := make([]string, 0, len(s.items))
	now := time.Now()
	for key, entry := range s.items {
		if !entry.ExpiresAt.IsZero() && !now.Before(entry.ExpiresAt) {
			expiredEntryKeys = append(expiredEntryKeys, key)
		}
	}
	s.mu.RUnlock()

	if len(expiredEntryKeys) == 0 {
		return 0
	}

	s.mu.Lock()
	defer s.mu.Unlock()
	now = time.Now()
	counter := 0
	for _, key := range expiredEntryKeys {
		entry, ok := s.items[key]
		if !ok {
			continue
		}
		if !entry.ExpiresAt.IsZero() && !now.Before(entry.ExpiresAt) {
			counter++
			delete(s.items, key)
			s.metric.entriesCurrent--
			s.metric.entriesDeletedTotal++
			s.metric.ttlEntriesEvictedTotal++
		}
	}
	if counter == 0 {
		return 0
	}
	s.metric.ttlCleanupLastTimestamp = now
	return counter
}

func (s *Store) EvictByTimerNode(node *TimerNode, now time.Time) bool {
	if node == nil {
		return false
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	entry, exists := s.items[node.key]
	if !exists || entry == nil || entry.Version != node.Version {
		return false
	}

	if now.Before(entry.ExpiresAt) {
		return false
	}
	delete(s.items, node.key)
	s.metric.entriesCurrent--
	s.metric.entriesDeletedTotal++
	s.metric.ttlEntriesEvictedTotal++
	s.metric.ttlCleanupLastTimestamp = now
	return true
}
