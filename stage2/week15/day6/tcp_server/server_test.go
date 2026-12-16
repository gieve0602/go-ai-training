package main

import (
	"context"
	"log"
	"net"
	"sync"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// 1. 正常启动和关闭。

func TestStartAndClose(t *testing.T) {
	s, err := NewTCPServer(":8080")
	require.NoError(t, err)
	err1 := s.Start()
	require.NoError(t, err1)
	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()
	err2 := s.Shutdown(ctx)
	require.NoError(t, err2)
	s.mu.Lock()
	assert.Equal(t, Stopped, s.status)
	s.mu.Unlock()
}

// 2. 多客户端并发连接。
func TestMultiClientConcurrency(t *testing.T) {
	s, err := NewTCPServer(":8080")
	require.NoError(t, err)
	err1 := s.Start()
	require.NoError(t, err1)

	var wg sync.WaitGroup
	startCh := make(chan struct{})
	errChs := make(chan error, 10)
	for range 10 {
		wg.Go(func() {
			<-startCh
			conn, err := net.Dial("tcp", s.listener.Addr().String())
			if err != nil {
				errChs <- err
				t.Errorf("connection server error: %v\n", err)
			}
			data := []byte("hello world")
			_, err1 := conn.Write(data)
			if err1 == nil {
				_, err2 := conn.Read(data)
				if err2 != nil {
					log.Printf("conn read error: %v\n", err2)
				}
			}
			err3 := conn.Close()
			if err3 != nil {
				log.Printf("close connection error: %v\n", err3)
			}
		})
	}
	close(startCh)
	wg.Wait()
	close(errChs)
	for err := range errChs {
		assert.ErrorIs(t, ErrServerHasStoped, err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	err2 := s.Shutdown(ctx)
	require.NoError(t, err2)
	s.mu.Lock()
	assert.Equal(t, Stopped, s.status)
	s.mu.Unlock()
}

// 3. Shutdown 时存在活跃连接。
func TestShutdownHasLiveConns(t *testing.T) {
	s, err := NewTCPServer(":8080")
	require.NoError(t, err)
	err1 := s.Start()
	require.NoError(t, err1)

	var wg sync.WaitGroup
	startCh := make(chan struct{})
	errChs := make(chan error, 10)
	for range 10 {
		wg.Go(func() {
			<-startCh
			conn, err := net.Dial("tcp", s.listener.Addr().String())
			if err != nil {
				errChs <- err
				t.Errorf("connection server error: %v\n", err)
			}
			err1 := conn.SetDeadline(time.Now().Add(200 * time.Millisecond))
			if err1 != nil {
				log.Printf("conn read error: %v\n", err1)
			}
			data := []byte("hello world")
			_, err2 := conn.Write(data)
			if err2 != nil {
				log.Printf("conn read error: %v\n", err2)
			}
			_, err3 := conn.Read(data)
			if err3 != nil {
				log.Printf("conn read error: %v\n", err3)
			}
			err4 := conn.Close()
			if err4 != nil {
				log.Printf("close connection error: %v\n", err4)
			}
		})
	}
	close(startCh)
	wg.Wait()
	close(errChs)
	for err := range errChs {
		assert.ErrorIs(t, ErrServerHasStoped, err)
	}
	s.mu.Lock()
	assert.NotEqual(t, 0, len(s.conns))
	s.mu.Unlock()
	ctx, cancel := context.WithTimeout(t.Context(), 1*time.Second)
	defer cancel()
	err2 := s.Shutdown(ctx)
	require.NoError(t, err2)
	s.mu.Lock()
	assert.Equal(t, Stopped, s.status)
	s.mu.Unlock()
}

// 4. Shutdown 时存在阻塞 Read。
func TestShutdownHasBlockRead(t *testing.T) {
	s, err := NewTCPServer(":8080")
	require.NoError(t, err)
	err1 := s.Start()
	require.NoError(t, err1)

	var wg sync.WaitGroup
	startCh := make(chan struct{})
	errChs := make(chan error, 10)
	conns := make(map[net.Conn]struct{}, 10)
	var mu sync.Mutex
	for range 10 {
		wg.Go(func() {
			<-startCh
			conn, err := net.Dial("tcp", s.listener.Addr().String())
			if err != nil {
				errChs <- err
				t.Errorf("connection server error: %v\n", err)
			}
			mu.Lock()
			conns[conn] = struct{}{}
			mu.Unlock()
		})
	}
	close(startCh)
	wg.Wait()
	close(errChs)
	for err := range errChs {
		assert.ErrorIs(t, ErrServerHasStoped, err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	err2 := s.Shutdown(ctx)
	require.NoError(t, err2)
	s.mu.Lock()
	assert.Equal(t, Stopped, s.status)
	s.mu.Unlock()
	for conn := range conns {
		conn.Close()
	}
}

// 5. Context 超时触发强制关闭。
func TestShutdownServerWithTimeout(t *testing.T) {
	s, err := NewTCPServer(":8080")
	require.NoError(t, err)
	err1 := s.Start()
	require.NoError(t, err1)
	ctx, cancel := context.WithTimeout(t.Context(), 150*time.Millisecond)
	defer cancel()
	var wg sync.WaitGroup
	startCh := make(chan struct{})
	errChs := make(chan error, 10)
	for range 10 {
		wg.Go(func() {
			<-startCh
			_, err := net.Dial("tcp", s.listener.Addr().String())
			if err != nil {
				errChs <- err
			}
		})
	}
	close(startCh)
	wg.Wait()
	close(errChs)
	for err := range errChs {
		assert.ErrorIs(t, ErrServerHasStoped, err)
	}
	time.Sleep(200 * time.Millisecond)
	err2 := s.Shutdown(ctx)
	require.ErrorIs(t, err2, context.DeadlineExceeded)
}

// 6. 多个 Goroutine 并发调用 Shutdown。
func TestShutdownServerParallel(t *testing.T) {
	s, err := NewTCPServer(":8080")
	require.NoError(t, err)
	err1 := s.Start()
	require.NoError(t, err1)
	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	var wg sync.WaitGroup
	startCh := make(chan struct{})
	errChs := make(chan error, 10)
	for range 10 {
		wg.Go(func() {
			<-startCh
			err := s.Shutdown(ctx)
			if err != nil {
				errChs <- err
			}
		})
	}
	close(startCh)
	wg.Wait()
	close(errChs)
	for err := range errChs {
		assert.ErrorIs(t, err, ErrServerHasStoped)
	}
}

// 7. Shutdown 后尝试注册新连接。
func TestRegisteConnAfterShutdown(t *testing.T) {
	s, err := NewTCPServer(":8080")
	require.NoError(t, err)
	err1 := s.Start()
	require.NoError(t, err1)
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	err2 := s.Shutdown(ctx)
	require.NoError(t, err2)
	ok := s.registeConnection(&net.TCPConn{})
	require.False(t, ok)
}

// 8. 重复调用 Shutdown。
func TestRepeatShutdown(t *testing.T) {
	s, err := NewTCPServer(":8080")
	require.NoError(t, err)
	err1 := s.Start()
	require.NoError(t, err1)
	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()
	err2 := s.Shutdown(ctx)
	require.NoError(t, err2)
	err3 := s.Shutdown(ctx)
	require.ErrorIs(t, err3, ErrServerHasStoped)
	err4 := s.Shutdown(ctx)
	require.ErrorIs(t, err4, ErrServerHasStoped)
}
