package main

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

//

func TestEvictByTimerNode(t *testing.T) {
	store := NewStore()
	ts, err := NewTimingWheel(60, 1*time.Second)
	assert.NoError(t, err)
	now := time.Now()
	entry1 := &Entry{
		Value:     struct{}{},
		ExpiresAt: now.Add(1 * time.Second),
		Version:   1,
	}
	entry2 := &Entry{
		Value:     struct{}{},
		ExpiresAt: now.Add(5 * time.Second),
		Version:   1,
	}
	entry3 := &Entry{
		Value:     struct{}{},
		ExpiresAt: now,
		Version:   1,
	}
	err1 := store.Set("test1", entry1)
	assert.NoError(t, err1)
	err2 := store.Set("test2", entry2)
	assert.NoError(t, err2)
	err3 := store.Set("test3", entry3)
	assert.NoError(t, err3)

	result1 := store.EvictByTimerNode(nil, now)
	assert.False(t, result1)
	tn := &TimerNode{
		key:     "test11",
		Version: 1,
	}
	result2 := store.EvictByTimerNode(tn, now)
	assert.False(t, result2)

	// 3. Version 不匹配
	terr1 := ts.Add("test1", 1*time.Second, 1)
	assert.NoError(t, terr1)
	tn.key = "test1"
	tn.Version = 2
	result3 := store.EvictByTimerNode(tn, now)
	assert.False(t, result3)
	assert.Equal(t, 3, store.metric.entriesCurrent)
	// 4. Entry 尚未过期：返回 false，Entry 必须保留。
	terr2 := ts.Add("test2", 5*time.Second, 1)
	assert.NoError(t, terr2)
	tn.key = "test2"
	tn.Version = 1
	result4 := store.EvictByTimerNode(tn, now)
	assert.False(t, result4)
	assert.Equal(t, 3, store.metric.entriesCurrent)
	// 5. Entry 恰好过期：返回 true，Entry 被删除，三个计数器正确更新。
	terr3 := ts.Add("test3", 9*time.Second, 1)
	assert.NoError(t, terr3)
	tn.key = "test3"
	tn.Version = 1
	result5 := store.EvictByTimerNode(tn, now)
	assert.True(t, result5)
	_, exists := store.items["test3"]
	assert.False(t, exists)
	assert.Equal(t, 2, store.metric.entriesCurrent)
	assert.Equal(t, 1, store.metric.entriesDeletedTotal)
	assert.Equal(t, 1, store.metric.ttlEntriesEvictedTotal)
}
