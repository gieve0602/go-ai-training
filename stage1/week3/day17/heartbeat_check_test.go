package main

import (
	"fmt"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 测试要求：
// 1. 创建 Checker。
// 2. 在 CheckInit 状态注册连接，应该成功。
// 3. 将状态设置为 CheckRunning，注册应该成功。
// 4. 将状态设置为 CheckStopped，注册应该返回 ErrCheckerStopped。
func TestHeartbeatCheckerRegister(t *testing.T) {
	checker := NewHeartbeatChecker(3 * time.Second)
	err := checker.Register("001", &net.TCPConn{})
	assert.NoError(t, err)
	checker.status = CheckRunning
	err1 := checker.Register("002", &net.TCPConn{})
	assert.NoError(t, err1)
	checker.status = CheckStopped
	err2 := checker.Register("003", &net.TCPConn{})
	assert.ErrorIs(t, ErrCheckerStopped, err2)
}

// 测试要求：
// 1. 创建 HeartbeatChecker。
// 2. 调用 Start()。
// 3. 启动 10 个 Goroutine。
// 4. 使用一个 start Channel 同步释放这 10 个 Goroutine。
// 5. 每个 Goroutine 调用 Stop()。
// 6. 使用 WaitGroup 等待全部结束。
// 7. 检查最终状态是 CheckStopped。

func TestHeartbeatCheckerConcurrentStop(t *testing.T) {
	var wg sync.WaitGroup
	checker := NewHeartbeatChecker(3 * time.Second)
	err := checker.Start()
	assert.NoError(t, err)
	start := make(chan struct{})
	for range 10 {
		wg.Go(func() {
			<-start
			checker.Stop()
		})
	}
	close(start)
	wg.Wait()
	assert.Equal(t, CheckStopped, checker.status)
}

// 测试要求：
// 1. 使用 net.Pipe() 创建一对连接。
// 2. 创建 HeartbeatChecker，设置检测间隔为 50*time.Millisecond。
// 3. 注册连接，使用一个足够短的超时策略触发清理。
// 4. 等待检测器扫描并清理超时连接。
// 5. 验证 entries 中已经没有该连接。
// 6. 验证对应连接已经关闭。
// 7. 使用 defer checker.Stop() 确保检测器退出。

func TestHeartbeatCheckerTimeoutCleanup(t *testing.T) {
	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()
	checker := NewHeartbeatChecker(50 * time.Millisecond)
	defer checker.Stop()
	err := checker.Start()
	require.NoError(t, err)
	err1 := checker.Register("server", server)
	require.NoError(t, err1)
	err2 := checker.Register("client", client)
	require.NoError(t, err2)
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()
	timer := time.NewTimer(2 * time.Second)
	defer timer.Stop()
	cleaned := false
outer:
	for {
		select {
		case <-ticker.C:
			checker.mu.Lock()
			if len(checker.entries) == 0 {
				checker.mu.Unlock()
				cleaned = true
				break outer
			}
			checker.mu.Unlock()
		case <-timer.C:
			break outer
		}
	}

	require.True(t, cleaned, "clean connection not success with timeout")
	_, err3 := server.Read(make([]byte, 10))
	assert.Error(t, err3)
	_, err4 := client.Read(make([]byte, 10))
	assert.Error(t, err4)
}

//测试场景：
//- 创建一个 HeartbeatChecker，检测间隔为 50ms。
//- 使用 net.Pipe() 创建连接。
//- 注册一个连接，ID 为 "client-001"。
//- 启动检测器。
//- 持续调用 RecordHeartbeat("client-001")。
//- 运行一段时间，例如 500ms。
//- 验证连接仍然存在。
//- 验证连接没有被关闭。

func TestHeartbeatCheckerHealthyConnection(t *testing.T) {
	c := NewHeartbeatChecker(50 * time.Millisecond)
	defer c.Stop()
	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()
	require.NoError(t, c.Start())
	require.NoError(t, c.Register("client-001", client))
	timer := time.NewTimer(500 * time.Millisecond)
	defer timer.Stop()
	ticker := time.NewTicker(30 * time.Millisecond)
	defer ticker.Stop()
outer:
	for {
		select {
		case <-timer.C:
			break outer
		case <-ticker.C:
			err := c.RecordHeartbeat("client-001")
			require.NoError(t, err)
		}
	}
	c.mu.Lock()
	entry, ok := c.entries["client-001"]
	var actualConn net.Conn
	if ok {
		actualConn = entry.conn
	}
	c.mu.Unlock()
	require.Equal(t, true, ok)
	require.Equal(t, client, actualConn)
	var wg sync.WaitGroup
	wg.Go(func() {
		_, err := client.Write([]byte("123"))
		require.NoError(t, err)
	})
	_, err := server.Read(make([]byte, 10))
	require.NoError(t, err)
	wg.Wait()
}

// 测试需要做到：
// 1. 创建连接 A、连接 B。
// 2. 注册 A，记录 A 对应的 Entry 指针。
// 3. 让 A 达到超时条件。
// 4. 构造 A 的旧快照。
// 5. 注册 B，替换 A。
// 6. 执行超时清理逻辑。
// 7. 验证 B 仍然存在，且 Entry 指针与 B 对应。

func TestHeartbeatCheckerReplaceConnection(t *testing.T) {
	connA, peerA := net.Pipe()
	connB, peerB := net.Pipe()
	defer connA.Close()
	defer connB.Close()
	defer peerA.Close()
	defer peerB.Close()
	c := NewHeartbeatChecker(50 * time.Millisecond)
	defer c.Stop()
	require.NoError(t, c.Register("connA", connA))
	c.mu.Lock()
	entryA, ok := c.entries["connA"]
	entryA.lastHeartbeat = time.Now().Add(-10 * time.Second)
	entryASnapshot := HeartbeatEntrySnapShot{
		id:            "connA",
		entry:         entryA,
		lastHeartbeat: entryA.lastHeartbeat,
	}
	c.mu.Unlock()
	require.True(t, ok, "connection connA not exists")

	require.NoError(t, c.Register("connA", connB))

	c.cleanupEntries([]HeartbeatEntrySnapShot{entryASnapshot})

	c.mu.Lock()
	entryB, ok := c.entries["connA"]
	var actualConn net.Conn
	if ok {
		actualConn = entryB.conn
	}
	c.mu.Unlock()
	require.True(t, ok, "connection not exists")
	require.Equal(t, connB, actualConn)
	var wg sync.WaitGroup
	wg.Go(func() {
		_, err := peerB.Write([]byte("123"))
		require.NoError(t, err)
	})
	_, err := connB.Read(make([]byte, 10))
	require.NoError(t, err)
	wg.Wait()
}

// 同时运行多个 Goroutine：
// - Goroutine A：持续 Register 不同连接。
// - Goroutine B：持续 RecordHeartbeat。
// - Goroutine C：检测器周期性清理超时连接。
// - Goroutine D：持续查询连接状态。
// 目标是验证：
// 1. Map 不发生并发读写竞争。
// 2. Entry 字段不发生数据竞争。
// 3. 连接替换不会导致误删。
// 4. 所有 Goroutine 都能正常退出。
func TestHeartbeatCheckerConcurrentOperations(t *testing.T) {
	var wg sync.WaitGroup
	checker := NewHeartbeatChecker(50 * time.Millisecond)
	require.NoError(t, checker.Start())

	stop := make(chan struct{})
	conns := make([]net.Conn, 0)

	wg.Go(func() {
		ticker := time.NewTicker(10 * time.Millisecond)
		defer ticker.Stop()
		id := 0
	outer:
		for {
			id++
			select {
			case <-ticker.C:
				conn, peer := net.Pipe()
				conns = append(conns, peer)
				err := checker.Register(fmt.Sprintf("conn-%d", id), conn)
				assert.NoError(t, err)
			case <-stop:
				break outer
			}
		}
	})
	wg.Go(func() {
		ticker := time.NewTicker(30 * time.Millisecond)
		defer ticker.Stop()
	outer:
		for {
			select {
			case <-ticker.C:
				checker.mu.Lock()
				ids := make([]string, 0, len(checker.entries))
				for id := range checker.entries {
					ids = append(ids, id)
				}
				checker.mu.Unlock()
				for _, id := range ids {
					err := checker.RecordHeartbeat(id)
					if err != nil {
						assert.ErrorIs(t, err, ErrConnectionNotFound)
					}
				}
			case <-stop:
				break outer
			}
		}
	})
	time.Sleep(3 * time.Second)
	close(stop)
	wg.Wait()
	checker.Stop()
	checker.mu.Lock()
	entries := make([]*HeartbeatEntry, 0)
	for _, entry := range checker.entries {
		entries = append(entries, entry)
	}
	checker.mu.Unlock()
	for _, entry := range entries {
		entry.conn.Close()
	}
	for _, conn := range conns {
		conn.Close()
	}
}
