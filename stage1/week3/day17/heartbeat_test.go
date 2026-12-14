package main

import (
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestHeartbeatManagerInitialState(t *testing.T) {
	hm := NewHeartbeatManager(1 * time.Second)
	assert.Equal(t, false, hm.IsTimeout())
}

// 测试要求：
// 1. 创建 timeout 为 100 * time.Millisecond 的 Manager。
// 2. 等待 150 * time.Millisecond。
// 3. 断言 IsTimeout() 为 true。
// 4. 调用 RecordHeartbeat()。
// 5. 立即断言 IsTimeout() 为 false。
func TestHeartbeatManagerRecordHeartbeat(t *testing.T) {
	th := NewHeartbeatManager(100 * time.Millisecond)
	time.Sleep(150 * time.Millisecond)
	assert.Equal(t, true, th.IsTimeout())
	th.RecordHeartbeat()
	assert.Equal(t, false, th.IsTimeout())
}

// 要求：
// 1. 创建一个 HeartbeatManager，timeout 为 1 秒。
// 2. 启动 10 个 Goroutine，每个循环调用 RecordHeartbeat() 1000 次。
// 3. 同时启动 10 个 Goroutine，每个循环调用 IsTimeout() 1000 次。
// 4. 使用 sync.WaitGroup 等待所有 Goroutine 完成。
// 5. 执行：

func TestHeartbeatManagerConcurrent(t *testing.T) {
	th := NewHeartbeatManager(1 * time.Second)
	var wg sync.WaitGroup
	for range 10 {
		wg.Go(func() {
			for range 1000 {
				th.RecordHeartbeat()
			}
		})
	}
	for range 10 {
		wg.Go(func() {
			for range 100 {
				th.IsTimeout()
			}
		})
	}
	wg.Wait()
}
