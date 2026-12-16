package main

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

//要求：
//- 创建容量为 3、速率为 1 的 TokenBucket。
//- 连续调用 Allow() 三次，均应返回 true。
//- 第四次调用应返回 false

//func TestInitTokenBucket(t *testing.T) {
//	bucket, error := NewTokenBucket(3, 1)
//	assert.NoError(t, error)
//	assert.True(t, bucket.Allow())
//	assert.True(t, bucket.Allow())
//	assert.True(t, bucket.Allow())
//	assert.False(t, bucket.Allow())
//}
//
//func TestTokenBucketRefill(t *testing.T) {
//	// 容量 2，速率 10 tokens/s
//	// 消耗完初始令牌
//	// 等待约 200ms
//	// 验证可以再次获取令牌
//	bucket, error := NewTokenBucket(2, 10)
//	assert.NoError(t, error)
//	assert.True(t, bucket.Allow())
//	assert.True(t, bucket.Allow())
//	assert.False(t, bucket.Allow())
//	time.Sleep(200 * time.Millisecond)
//	assert.True(t, bucket.Allow())
//}
//
//// 要求：
//// 1. 创建容量为 1、速率为 0.001 tokens/s 的桶。
//// 2. 启动 100 个 Goroutine。
//// 3. 每个 Goroutine 同时调用一次 Allow()。
//// 4. 使用 sync.WaitGroup 等待所有 Goroutine 完成。
//// 5. 使用 sync/atomic 统计成功获取令牌的次数。
//// 6. 最终断言成功次数必须恰好为 1。
//func TestTokenBucketConcurrent(t *testing.T) {
//	var wg sync.WaitGroup
//	bucket, error := NewTokenBucket(1, 0.001)
//	require.NoError(t, error)
//	startCh := make(chan struct{})
//	var counter atomic.Int64
//	for range 100 {
//		wg.Go(func() {
//			<-startCh
//			if bucket.Allow() {
//				counter.Add(1)
//			}
//		})
//	}
//	close(startCh)
//	wg.Wait()
//	assert.Equal(t, int64(1), counter.Load())
//}
//
//// 测试要求：
//// 1. 创建一个容量为 1、速率为 10 tokens/s 的 TokenBucket。
//// 2. 先通过 Allow() 消耗初始令牌，使桶变空。
//// 3. 启动两个 goroutine，同时调用 Wait(ctx)。
//// 4. 两个 goroutine 都使用同一个 context.Background()。
//// 5. 收集两个 goroutine 的返回结果。
//// 6. 验证两个 goroutine 最终都成功返回 nil。
//// 7. 使用 go test -race 验证没有数据竞争。
//func TestTokenBucketWaitConcurrent(t *testing.T) {
//	tb, err := NewTokenBucket(1, 10)
//	require.NoError(t, err)
//	res := tb.Allow()
//	assert.Equal(t, true, res)
//	tb.mu.Lock()
//	require.Equal(t, float64(0), tb.tokens)
//	tb.mu.Unlock()
//	var wg sync.WaitGroup
//	startCh := make(chan struct{})
//	resultCh := make(chan error, 2)
//	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
//	defer cancel()
//	wg.Go(func() {
//		<-startCh
//		resultCh <- tb.Wait(ctx)
//	})
//	wg.Go(func() {
//		<-startCh
//		resultCh <- tb.Wait(ctx)
//	})
//	close(startCh)
//	wg.Wait()
//	close(resultCh)
//	for err := range resultCh {
//		assert.Nil(t, err)
//	}
//}
//
//// 测试要求：
//// 1. 创建容量为 1、速率为 0.1 的 TokenBucket。
//// 2. 消耗初始令牌。
//// 3. 创建可取消的 Context。
//// 4. 启动 goroutine 调用 Wait(ctx)。
//// 5. 确保 Wait 已经进入等待阶段后，调用 cancel()。
//// 6. 验证返回值是 context.Canceled。
//
//func TestTokenBucketWaitCancel(t *testing.T) {
//	tb, err := NewTokenBucket(1, 0.1)
//	require.NoError(t, err)
//	res := tb.Allow()
//	assert.Equal(t, true, res)
//	ctx, cancel := context.WithCancel(context.Background())
//	defer cancel()
//	var wg sync.WaitGroup
//	startCh := make(chan struct{})
//	resultCh := make(chan error, 1)
//	wg.Go(func() {
//		<-startCh
//		err := tb.Wait(ctx)
//		resultCh <- err
//	})
//	close(startCh)
//	time.Sleep(200 * time.Millisecond)
//	cancel()
//	wg.Wait()
//	require.ErrorIs(t, <-resultCh, context.Canceled)
//}
//
//// 要求：
//// 1. 创建 TokenBucket，容量 1，速率 0.1。
//// 2. 消耗初始令牌。
//// 3. 创建 Context。
//// 4. 先调用 cancel()。
//// 5. 再调用 tb.Wait(ctx)。
//// 6. 验证返回 context.Canceled。
//
//func TestTokenBucketWaitAlreadyCanceled(t *testing.T) {
//	tb, err := NewTokenBucket(1, 0.1)
//	require.NoError(t, err)
//	res := tb.Allow()
//	assert.Equal(t, true, res)
//	ctx, cancel := context.WithCancel(context.Background())
//	cancel()
//	err1 := tb.Wait(ctx)
//	require.ErrorIs(t, err1, context.Canceled)
//}

// 正常关闭	状态变成 Closed，两个 channel 关闭
func TestTokenBucketClosed(t *testing.T) {
	tb, err := NewTokenBucket(1, 10)
	require.NoError(t, err)
	err1 := tb.Start()
	require.NoError(t, err1)
	err2 := tb.Close()
	require.NoError(t, err2)
	tb.mu.Lock()
	require.Equal(t, Closed, tb.status)
	tb.mu.Unlock()
	select {
	case <-tb.closeCh:
	default:
		t.Fatal("closeCh should be closed")
	}

	select {
	case <-tb.doneCh:
	default:
		t.Fatal("doneCh should be closed")
	}
	require.Equal(t, int32(1), tb.cleanupCount.Load())
}

// 重复关闭	连续调用 10 次，不 panic
func TestTokenBucketClosedTenTimes(t *testing.T) {
	tb, err := NewTokenBucket(1, 10)
	require.NoError(t, err)
	err1 := tb.Start()
	require.NoError(t, err1)
	for range 10 {
		err2 := tb.Close()
		require.NoError(t, err2)
		tb.mu.Lock()
		require.Equal(t, Closed, tb.status)
		tb.mu.Unlock()
	}
	select {
	case <-tb.closeCh:
	default:
		t.Fatal("closeCh should be closed")
	}

	select {
	case <-tb.doneCh:
	default:
		t.Fatal("doneCh should be closed")
	}
	require.Equal(t, int32(1), tb.cleanupCount.Load())
}

// 并发关闭	100 个 Goroutine 同时 Close
func TestTokenBucketClosedByParallel(t *testing.T) {
	tb, err := NewTokenBucket(1, 10)
	require.NoError(t, err)
	err1 := tb.Start()
	require.NoError(t, err1)
	startCh := make(chan struct{})
	errCh := make(chan error, 100)
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			<-startCh
			errCh <- tb.Close()
		})
	}
	close(startCh)
	wg.Wait()
	close(errCh)
	for err := range errCh {
		require.Nil(t, err)
	}
	require.Equal(t, int32(1), tb.cleanupCount.Load())
}

// cleanup 普通 error	所有调用者得到相同错误
func TestTokenBucketClosedBySameCleanupError(t *testing.T) {
	cleanupError := errors.New("cleanup ererr")
	tb, err := NewTokenBucket(1, 10)
	require.NoError(t, err)
	tb.cleanupFunc = func() error {
		return cleanupError
	}
	err1 := tb.Start()
	require.NoError(t, err1)
	startCh := make(chan struct{})
	errCh := make(chan error, 100)
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			<-startCh
			errCh <- tb.Close()
		})
	}
	close(startCh)
	wg.Wait()
	close(errCh)
	for err := range errCh {
		require.ErrorIs(t, err, cleanupError)
	}
	require.Equal(t, int32(1), tb.cleanupCount.Load())
}

// cleanup panic	panic 被恢复，等待者正常返回
func TestTokenBucketClosedByCleanupPanic(t *testing.T) {
	tb, err := NewTokenBucket(1, 10)
	require.NoError(t, err)
	tb.cleanupFunc = func() error {
		panic("panic error")
	}
	err1 := tb.Start()
	require.NoError(t, err1)
	startCh := make(chan struct{})
	errCh := make(chan error, 100)
	var wg sync.WaitGroup
	for range 100 {
		wg.Go(func() {
			<-startCh
			errCh <- tb.Close()
		})
	}
	close(startCh)
	wg.Wait()
	close(errCh)
	for err := range errCh {
		require.NotNil(t, err)
		require.Contains(t, err.Error(), "panic error")
	}
	require.Equal(t, int32(1), tb.cleanupCount.Load())
}

// Init 直接关闭	不启动也能正常完成关闭
func TestTokenBucketCloseWithInit(t *testing.T) {
	tb, err := NewTokenBucket(1, 10)
	require.NoError(t, err)
	err1 := tb.Close()
	require.NoError(t, err1)
	tb.mu.Lock()
	require.Equal(t, Closed, tb.status)
	tb.mu.Unlock()
	require.Equal(t, int32(1), tb.cleanupCount.Load())
}

// 测试 A：Close 能唤醒 Wait
// 1. 创建容量为 1 的 TokenBucket。
// 2. 启动 Bucket。
// 3. 先调用 Allow() 消耗唯一令牌。
// 4. 启动一个 Goroutine 调用 Wait(context.Background())。
// 5. 等待一小段时间，确认 Wait 正在等待。
// 6. 调用 Close()。
// 7. 验证 Wait 返回 ErrTokenBucketClosed。
func TestTokenBucketCallWaitByClose(t *testing.T) {
	tb, err := NewTokenBucket(1, 0.1)
	require.NoError(t, err)
	err1 := tb.Start()
	require.NoError(t, err1)
	ok, err2 := tb.Allow()
	require.True(t, ok)
	require.NoError(t, err2)
	startCh := make(chan struct{})
	errCh := make(chan error)
	go func() {
		<-startCh
		errCh <- tb.Wait(context.Background())
	}()
	close(startCh)
	time.Sleep(1000 * time.Millisecond)
	err3 := tb.Close()
	require.NoError(t, err3)
	require.ErrorIs(t, ErrTokenBucketClosed, <-errCh)
}

// 测试 B：Context 取消能唤醒 Wait
// 1. 创建并启动 Bucket。
// 2. 消耗唯一令牌。
// 3. 使用 context.WithCancel()。
// 4. 启动 Wait。
// 5. 调用 cancel。
// 6. 验证 Wait 返回 context.Canceled。
func TestTokenBucketCallWaitByContext(t *testing.T) {
	tb, err := NewTokenBucket(1, 0.1)
	require.NoError(t, err)
	err1 := tb.Start()
	require.NoError(t, err1)
	ok, err2 := tb.Allow()
	require.True(t, ok)
	require.NoError(t, err2)
	startCh := make(chan struct{})
	errCh := make(chan error)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	go func() {
		<-startCh
		errCh <- tb.Wait(ctx)
	}()
	close(startCh)
	cancel()
	require.ErrorIs(t, context.Canceled, <-errCh)
}
