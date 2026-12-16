package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"net"
	"strings"
	"sync"
	"time"
)

type ServerStatus int

const (
	Init ServerStatus = iota
	Running
	Terminated
	Stopped
)

var (
	ErrInvalidParameter    = errors.New("invalid parameter")
	ErrServerHasStoped     = errors.New("server has stopped")
	ErrServerHasTerminated = errors.New("server has terminated")
	ErrInvalidStatus       = errors.New("invalid status")
)

type TCPServer struct {
	addr     string
	listener net.Listener

	closeErr error
	status   ServerStatus
	conns    map[net.Conn]struct{}

	mu sync.Mutex
	wg sync.WaitGroup

	ctx        context.Context
	cancel     context.CancelFunc
	closeOnce  sync.Once
	acceptDone chan struct{}
	doneCh     chan struct{}
}

func NewTCPServer(addr string) (*TCPServer, error) {
	if strings.TrimSpace(addr) == "" {
		return nil, ErrInvalidParameter
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &TCPServer{
		addr:       addr,
		status:     Init,
		conns:      make(map[net.Conn]struct{}),
		ctx:        ctx,
		cancel:     cancel,
		acceptDone: make(chan struct{}),
		doneCh:     make(chan struct{}),
	}, nil
}

func (s *TCPServer) registeConnection(conn net.Conn) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.status != Running {
		return false
	}
	s.conns[conn] = struct{}{}
	return true
}

func (s *TCPServer) unregisteConnection(conn net.Conn) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.conns, conn)
}

func (s *TCPServer) addConnection(conn net.Conn) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.status != Running {
		return false
	}
	s.conns[conn] = struct{}{}
	s.wg.Go(func() {
		s.handleConnection(conn)
	})
	return true
}

func writeAll(conn net.Conn, data []byte) error {
	for len(data) > 0 {
		n, writeErr := conn.Write(data)
		if writeErr != nil {
			return writeErr
		}
		if n == 0 {
			return io.ErrShortWrite
		}
		data = data[n:]
	}
	return nil
}

func (s *TCPServer) handleConnection(conn net.Conn) {
	defer s.unregisteConnection(conn)
	data := make([]byte, 1024)
	for {
		err := conn.SetDeadline(time.Now().Add(200 * time.Millisecond))
		if err != nil {
			break
		}
		n, readErr := conn.Read(data)
		if n > 0 {
			err := writeAll(conn, data[:n])
			if err != nil {
				log.Printf("server write data error: %v\n", err)
				break
			}
		}
		if errors.Is(readErr, io.EOF) {
			log.Printf("server connection disconnected")
		}
		if readErr != nil {
			break
		}
	}
	_ = conn.Close()
	//log.Printf("connection close error: %v\n", err)
}

func (s *TCPServer) Start() error {
	s.mu.Lock()
	if s.status != Init {
		s.mu.Unlock()
		return ErrInvalidStatus
	}
	s.mu.Unlock()
	listener, err := net.Listen("tcp", s.addr)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.status = Running
	s.listener = listener
	go func() {
		for {
			s.mu.Lock()
			if s.status != Running {
				s.mu.Unlock()
				break
			}
			s.mu.Unlock()

			conn, err := s.listener.Accept()
			if errors.Is(err, net.ErrClosed) {
				break
			}
			if err != nil {
				log.Printf("accept connection failed: %v\n", err)
				break
			}
			log.Printf("accept new connection: %v\n", conn.RemoteAddr().String())
			if ok := s.addConnection(conn); !ok {
				err := conn.Close()
				if err != nil {
					log.Printf("close connection error: %v\n", err)
				}
			}
		}
		close(s.acceptDone)
	}()
	return nil
}

func (s *TCPServer) cleanup() {
	<-s.acceptDone
	s.mu.Lock()
	s.cancel()
	liveConns := make([]net.Conn, 0, len(s.conns))
	for conn := range s.conns {
		liveConns = append(liveConns, conn)
	}
	s.mu.Unlock()
	for _, conn := range liveConns {
		err := conn.Close()
		if err != nil {
			fmt.Printf("close live connection error: %v\n", err)
		}
	}
}

func (s *TCPServer) Shutdown(ctx context.Context) (err error) {
	s.mu.Lock()
	switch s.status {
	case Init, Running:
		s.status = Terminated
		s.mu.Unlock()
	case Terminated:
		s.mu.Unlock()
	case Stopped:
		err = s.closeErr
		s.mu.Unlock()
		return err
	default:
		s.mu.Unlock()
		return ErrInvalidStatus
	}

	s.closeOnce.Do(func() {
		err = s.listener.Close()
		go func() {
			<-s.acceptDone
			s.wg.Wait()
			s.mu.Lock()
			if err != nil {
				s.closeErr = err
			}
			s.status = Stopped
			s.mu.Unlock()
			close(s.doneCh)
		}()
	})

	select {
	case <-s.doneCh:
		return s.closeErr
	case <-ctx.Done():
		s.cleanup()
		return ctx.Err()
	}
}
