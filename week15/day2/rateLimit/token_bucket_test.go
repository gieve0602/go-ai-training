package main

import (
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

//要求：
//- 创建容量为 3、速率为 1 的 TokenBucket。
//- 连续调用 Allow() 三次，均应返回 true。
//- 第四次调用应返回 false

func TestInitTokenBucket(t *testing.T) {
	bucket, error := NewTokenBucket(3, 1)
	assert.NoError(t, error)
	assert.True(t, bucket.Allow())
	assert.True(t, bucket.Allow())
	assert.True(t, bucket.Allow())
	assert.False(t, bucket.Allow())
}

func TestTokenBucketRefill(t *testing.T) {
	// 容量 2，速率 10 tokens/s
	// 消耗完初始令牌
	// 等待约 200ms
	// 验证可以再次获取令牌
	bucket, error := NewTokenBucket(2, 10)
	assert.NoError(t, error)
	assert.True(t, bucket.Allow())
	assert.True(t, bucket.Allow())
	assert.False(t, bucket.Allow())
	time.Sleep(200 * time.Millisecond)
	assert.True(t, bucket.Allow())
}

// 要求：
// 1. 创建容量为 1、速率为 0.001 tokens/s 的桶。
// 2. 启动 100 个 Goroutine。
// 3. 每个 Goroutine 同时调用一次 Allow()。
// 4. 使用 sync.WaitGroup 等待所有 Goroutine 完成。
// 5. 使用 sync/atomic 统计成功获取令牌的次数。
// 6. 最终断言成功次数必须恰好为 1。
func TestTokenBucketConcurrent(t *testing.T) {
	var wg sync.WaitGroup
	bucket, error := NewTokenBucket(1, 0.001)
	require.NoError(t, error)
	startCh := make(chan struct{})
	var counter atomic.Int64
	for range 100 {
		wg.Go(func() {
			<-startCh
			if bucket.Allow() {
				counter.Add(1)
			}
		})
	}
	close(startCh)
	wg.Wait()
	assert.Equal(t, int64(1), counter.Load())
}
