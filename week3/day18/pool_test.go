package main

import (
	"context"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func startTestTCPServer(t *testing.T) (string, func()) {
	var wg sync.WaitGroup
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	require.NoError(t, err)
	wg.Go(func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				break
			}
			wg.Go(func() {
				defer conn.Close()
				buf := make([]byte, 1024)
				for {
					_, err := conn.Read(buf)
					if err != nil {
						break
					}
				}
			})
		}
	})
	return listener.Addr().String(), func() {
		err := listener.Close()
		t.Logf("listener close error: %v\n", err)
		wg.Wait()
	}
}

func TestConnPoolAcquireReleaseReuse(t *testing.T) {
	addr, clean := startTestTCPServer(t)
	t.Cleanup(clean)
	pool := NewConnPool(1, addr)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	conn1, err := pool.Acquire(ctx)
	require.NoError(t, err)
	err1 := pool.Release(conn1, true)
	require.NoError(t, err1)
	conn2, err2 := pool.Acquire(ctx)
	require.NoError(t, err2)
	same := conn1 == conn2
	assert.True(t, same)
	pool.mu.Lock()
	assert.Equal(t, 1, pool.total)
	pool.mu.Unlock()
	err3 := pool.Release(conn2, true)
	assert.NoError(t, err3)
	t.Cleanup(func() {
		assert.NoError(t, pool.Close())
	})
}

// 第一次 Acquire 成功。
// 第二次 Acquire 使用一个短超时 Context。
// 不归还 conn1 时，第二次 Acquire 应返回 context.DeadlineExceeded。
// 再次启动 Acquire，确认它处于等待状态。
// Release(conn1, true)，等待中的 Acquire 应成功获取连接。
// 验证获取的是同一条连接。
func TestConnPoolMaxConnsWait(t *testing.T) {
	var wg sync.WaitGroup
	addr, clean := startTestTCPServer(t)
	t.Cleanup(clean)
	pool := NewConnPool(1, addr)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	conn1, err1 := pool.Acquire(ctx)
	require.NoError(t, err1)
	ctx2, cancel := context.WithTimeout(t.Context(), 1*time.Millisecond)
	defer cancel()
	_, err2 := pool.Acquire(ctx2)
	require.ErrorIs(t, err2, context.DeadlineExceeded)
	errCh := make(chan error)
	resultCh := make(chan net.Conn)
	wg.Go(func() {
		conn3, err := pool.Acquire(ctx)
		if err != nil {
			errCh <- err
			return
		}
		resultCh <- conn3
	})
	select {
	case err := <-errCh:
		assert.NoError(t, err)
	case result := <-resultCh:
		assert.Nil(t, result)
	case <-time.After(20 * time.Millisecond):
	}
	require.NoError(t, pool.Release(conn1, true))
	select {
	case conn3 := <-resultCh:
		require.Equal(t, conn1, conn3)
		require.NoError(t, pool.Release(conn3, true))
	case err := <-errCh:
		assert.NoError(t, err)
	}
	t.Cleanup(func() {
		assert.NoError(t, pool.Close())
	})
}

// 创建 maxConns=1 的连接池。
// Acquire 得到 conn1。
// 验证 total == 1。
// 调用 Release(conn1, false)。
// 验证 total == 0。
// 再次 Acquire 得到 conn2。
// 验证 conn1 != conn2。
// 验证 total == 1。
// 最后 Release 健康连接并关闭 Pool。
func TestConnPoolUnhealthyRelease(t *testing.T) {
	addr, clean := startTestTCPServer(t)
	t.Cleanup(clean)
	pool := NewConnPool(1, addr)
	defer t.Cleanup(func() {
		require.NoError(t, pool.Close())
	})
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	conn1, err1 := pool.Acquire(ctx)
	require.NoError(t, err1)
	pool.mu.Lock()
	require.Equal(t, 1, pool.total)
	pool.mu.Unlock()
	require.NoError(t, pool.Release(conn1, false))

	pool.mu.Lock()
	require.Equal(t, 0, pool.total)
	pool.mu.Unlock()

	conn2, err2 := pool.Acquire(ctx)
	require.NoError(t, err2)
	require.False(t, conn1 == conn2)

	pool.mu.Lock()
	require.Equal(t, 1, pool.total)
	pool.mu.Unlock()
	require.NoError(t, pool.Release(conn2, false))
}

// 测试要求：
// - maxConns = 3
// - 启动 20 个 Goroutine。
// - 每个 Goroutine 执行 50 次 Acquire / Release。
// - 每次获取后模拟短暂业务处理，例如 time.Sleep(time.Millisecond)。
// - 每次正常归还时使用 Release(conn, true)。
// - 所有 Goroutine 完成后验证：
//   - total <= 3
//   - len(active) == 0
//   - len(idle) == total
type Result struct {
	acqureErr  error
	releaseErr error
}

func TestConnPoolConcurrentAcquire(t *testing.T) {
	var wg sync.WaitGroup
	addr, clean := startTestTCPServer(t)
	t.Cleanup(clean)
	pool := NewConnPool(3, addr)
	defer t.Cleanup(func() {
		require.NoError(t, pool.Close())
	})
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	var mu sync.Mutex
	result := make(map[int]Result, 1000)

	for i := 1; i <= 20; i++ {
		wg.Go(func() {
			for j := 1; j <= 50; j++ {
				index := (i-1)*50 + (j - 1)
				var err1, err2 error
				conn, err1 := pool.Acquire(ctx)
				if err1 != nil {
					mu.Lock()
					result[index] = Result{
						acqureErr:  err1,
						releaseErr: err2,
					}
					mu.Unlock()
					continue
				}
				time.Sleep(10 * time.Millisecond)
				err2 = pool.Release(conn, true)
				mu.Lock()
				result[index] = Result{
					acqureErr:  err1,
					releaseErr: err2,
				}
				mu.Unlock()
			}
		})
	}
	wg.Wait()

	for i := 1; i <= 1000; i++ {
		assert.NoError(t, result[i].acqureErr)
		assert.NoError(t, result[i].releaseErr)
	}
	pool.mu.Lock()
	assert.True(t, pool.total <= 3)

	assert.True(t, len(pool.active) == 0)
	assert.True(t, len(pool.idle) == pool.total)
	pool.mu.Unlock()
}

// 请先提交一个文件：pool_test.go 中的 TestConnPoolClose。

// 要求覆盖三个场景：
// 1. Close 关闭 Idle 和 Active 连接。
// 2. Close 后 Acquire 返回 ErrConnPoolClosed。
// 3. Close 唤醒正在等待连接的 Acquire，等待者返回 ErrConnPoolClosed。
//

func TestConnPoolClose(t *testing.T) {
	addr, clean := startTestTCPServer(t)
	t.Cleanup(clean)
	pool := NewConnPool(3, addr)
	t.Cleanup(func() {
		require.NoError(t, pool.Close())
	})
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	_, err1 := pool.Acquire(ctx)
	require.NoError(t, err1)
	_, err2 := pool.Acquire(ctx)
	require.NoError(t, err2)
	_, err3 := pool.Acquire(ctx)
	require.NoError(t, err3)

	errCh := make(chan error, 1)
	notify := make(chan struct{})
	go func() {
		close(notify)
		_, err := pool.Acquire(ctx)
		errCh <- err
	}()

	err4Ch := make(chan error, 1)
	go func() {
		<-notify
		err4 := pool.Close()
		err4Ch <- err4
	}()

	err := <-errCh
	assert.ErrorIs(t, err, ErrConnPoolClosed)
	err4 := <-err4Ch
	assert.NoError(t, err4)
	_, err5 := pool.Acquire(ctx)
	assert.ErrorIs(t, err5, ErrConnPoolClosed)
	pool.mu.Lock()
	assert.True(t, pool.closed)
	assert.Empty(t, pool.idle)
	assert.Empty(t, pool.active)
	assert.Zero(t, pool.total)
	pool.mu.Unlock()
}
