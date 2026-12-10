package main

import (
	"errors"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
)

// - 未启动直接 Stop，状态变成 Stopped。
// - doneCh 已关闭。
// - 重复 Stop 不报错。
// - Stop 后 Start 返回 ErrInvalidStatus。
func TestTTLEvictionWorkerStopBeforeStart(t *testing.T) {
	worker, err := NewTTLEvictionWorker()
	assert.NoError(t, err)
	err1 := worker.Stop()
	assert.NoError(t, err1)
	assert.Equal(t, Stopped, worker.Status())
	err2 := worker.Stop()
	assert.NoError(t, err2)
	assert.Equal(t, Stopped, worker.Status())
	err3 := worker.Start()
	assert.ErrorIs(t, err3, ErrInvalidStatus)
	select {
	case <-worker.doneCh:
		t.Log("doneCh closed")
	default:
		t.Fatal("doneCh should be closed")
	}
}

// 重点验证 Worker 启动后状态转换为 Running，并且能够正常停止、等待退出。
func TestTTLEvictionWorkerStart(t *testing.T) {
	worker, err := NewTTLEvictionWorker()
	assert.NoError(t, err)
	err1 := worker.Start()
	assert.NoError(t, err1)
	assert.Equal(t, Running, worker.Status())
	err2 := worker.Stop()
	assert.NoError(t, err2)
	select {
	case <-worker.doneCh:
		t.Log("donech stopped")
	default:
		t.Fatal("doneCh should be closed")
	}
}

// 验证：
// 1. 第一次 Start() 成功。
// 2. 第二次 Start() 返回 ErrInvalidStatus。
// 3. Worker 状态仍然是 Running。
// 4. 最后调用 Stop()，确保 Goroutine 正常退出。
func TestTTLEvictionWorkerStartTwice(t *testing.T) {
	worker, err := NewTTLEvictionWorker()
	assert.NoError(t, err)
	err1 := worker.Start()
	assert.NoError(t, err1)

	err2 := worker.Start()
	assert.ErrorIs(t, err2, ErrInvalidStatus)

	assert.Equal(t, Running, worker.Status())

	err3 := worker.Stop()
	assert.NoError(t, err3)

	select {
	case <-worker.doneCh:
		t.Log("donech stopped")
	default:
		t.Fatal("doneCh should be closed")
	}
}

// 测试要求：
// 1. 创建并启动 Worker。
// 2. 启动 5 个 Goroutine，并发调用 Stop()。
// 3. 使用 sync.WaitGroup 等待所有调用结束。
// 4. 验证所有 Stop() 均返回 nil。
// 5. 验证最终状态为 Stopped。
// 6. 验证 doneCh 已关闭。
func TestTTLEvictionWorkerConcurrentStop(t *testing.T) {
	worker, err := NewTTLEvictionWorker()
	assert.NoError(t, err)
	err1 := worker.Start()
	assert.NoError(t, err1)
	startCh := make(chan struct{})
	errChans := make(chan error, 5)
	var wg sync.WaitGroup
	for range 5 {
		wg.Go(func() {
			<-startCh
			err := worker.Stop()
			errChans <- err
		})
	}
	close(startCh)
	wg.Wait()
	close(errChans)
	for err := range errChans {
		assert.NoError(t, err)
	}
	assert.Equal(t, Stopped, worker.Status())
	select {
	case <-worker.doneCh:
		t.Log("donech stopped")
	default:
		t.Fatal("doneCh should be closed")
	}
}

// 测试目标：
// 1. 创建 Worker。
// 2. 使用两个 Goroutine，分别并发调用 Start() 和 Stop()。
// 3. 使用 sync.WaitGroup 等待两个操作完成。
// 4. 验证最终状态为 Stopped。
// 5. 验证 doneCh 已关闭。
// 6. 使用 go test -race 检查数据竞争。
func TestTTLEvictionWorkerConcurrentStartStop(t *testing.T) {
	worker, err := NewTTLEvictionWorker()
	assert.NoError(t, err)
	var wg sync.WaitGroup

	startCh := make(chan struct{})
	startErrCh := make(chan error)
	stopErrCh := make(chan error)

	wg.Go(func() {
		<-startCh
		err := worker.Start()
		startErrCh <- err
	})

	wg.Go(func() {
		<-startCh
		err := worker.Stop()
		stopErrCh <- err
	})

	close(startCh)
	startErr := <-startErrCh
	assert.True(t, startErr == nil || errors.Is(startErr, ErrInvalidStatus))
	stopErr := <-stopErrCh
	assert.NoError(t, stopErr)
	wg.Wait()
	assert.Equal(t, Stopped, worker.Status())
	select {
	case <-worker.doneCh:
		t.Log("donech stopped")
	default:
		t.Fatal("doneCh should be closed")
	}
}
