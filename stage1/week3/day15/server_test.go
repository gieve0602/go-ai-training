package main

import (
	"net"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConcurrentShutdown(t *testing.T) {
	var wg sync.WaitGroup
	server := NewTCPServer()
	defer server.Shutdown()
	err := server.Start()
	assert.NoError(t, err)
	assert.Equal(t, Running, server.status)
	start := make(chan struct{})
	for range 10 {
		wg.Go(func() {
			<-start
			server.Shutdown()
		})
	}
	close(start)
	wg.Wait()
	server.mu.Lock()
	assert.Equal(t, Closed, server.status)
	server.mu.Unlock()
}

func TestShutdownWithActiveConnection(t *testing.T) {
	server := NewTCPServer()
	err := server.Start()
	assert.NoError(t, err)
	server.mu.Lock()
	assert.Equal(t, Running, server.status)
	server.mu.Unlock()
	conn, conErr := net.Dial("tcp", ":8080")
	defer conn.Close()
	require.NoError(t, conErr)

	timer := time.After(3 * time.Second)
	ticker := time.NewTicker(10 * time.Millisecond)
	for {
		server.mu.Lock()
		connected := len(server.conns) != 0
		server.mu.Unlock()
		if connected {
			break
		}
		select {
		case <-timer:
			t.Fatal("connect timeout")
		case <-ticker.C:
		}
	}

	server.Shutdown()
	server.mu.Lock()
	assert.Equal(t, Closed, server.status)
	server.mu.Unlock()
}

// 现在请实现 TestConcurrentShutdownWithActiveConnections。

// 具体要求：
// 1. 启动 Server。
// 2. 建立 5 个 TCP 客户端连接。
// 3. 等待 len(server.conns) == 5。
// 4. 用 10 个 Goroutine 并发调用 Shutdown。
// 5. 等待所有 Goroutine 退出。
// 6. 验证 status == Closed。
// 7. 验证 len(server.conns) == 0。
// 8. 运行 go test -count=1 -race ./...。
func TestConcurrentShutdownWithActiveConnections(t *testing.T) {
	server := NewTCPServer()
	err := server.Start()
	assert.NoError(t, err)
	server.mu.Lock()
	assert.Equal(t, Running, server.status)
	server.mu.Unlock()
	for range 5 {
		conn, conErr := net.Dial("tcp", ":8080")
		defer conn.Close()
		require.NoError(t, conErr)

	}

	timer := time.After(3 * time.Second)
	ticker := time.NewTicker(10 * time.Millisecond)
	for {
		server.mu.Lock()
		connected := len(server.conns) == 5
		server.mu.Unlock()
		if connected {
			break
		}
		select {
		case <-timer:
			t.Fatal("connect timeout")
		case <-ticker.C:
		}
	}

	var wg sync.WaitGroup
	start := make(chan struct{})
	for range 10 {
		wg.Go(func() {
			<-start
			server.Shutdown()
		})
	}
	close(start)
	wg.Wait()
	server.mu.Lock()
	assert.Equal(t, Closed, server.status)
	assert.Equal(t, 0, len(server.conns))
	server.mu.Unlock()
}
