package main

import (
	"context"
	"errors"
	"io"
	"log"
	"net"
	"runtime/debug"
	"strings"
	"sync"
	"time"
)

var (
	ErrNilContext       = errors.New("context can not be nil")
	ErrInvalidParameter = errors.New("invalid parameter")
	ErrInvalidStatus    = errors.New("invalid status")
	ErrServerClosed     = errors.New("tcp server has closed")
	ErrServerStarted    = errors.New("tcp server has started")
	ErrReachMaxRetry    = errors.New("accept connection reach max retry time")
	ErrHandlePanic      = errors.New("handle connection panic")
)

type ServerStatus int

const (
	Init ServerStatus = iota
	Running
	Terminated
	Stopped
)

const (
	DefaultGracePeriod = 5 * time.Second
	MinBackOff         = 100 * time.Millisecond
	MaxBackOff         = 1000 * time.Millisecond
	MaxRetry           = 3
)

type TCPServer struct {
	addr        string
	listener    net.Listener
	gracePeriod time.Duration
	maxRetry    int

	conns  map[net.Conn]struct{}
	status ServerStatus

	ctx    context.Context
	cancel context.CancelFunc

	mu sync.Mutex
	wg sync.WaitGroup

	acceptDone chan struct{}
	doneCh     chan struct{}

	closeErr error
}

func NewTCPServer(addr string, gracePeriod time.Duration) (*TCPServer, error) {
	if strings.TrimSpace(addr) == "" {
		return nil, ErrInvalidParameter
	}
	if gracePeriod <= 0 {
		gracePeriod = DefaultGracePeriod
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &TCPServer{
		addr:        addr,
		gracePeriod: gracePeriod,
		maxRetry:    MaxRetry,
		conns:       make(map[net.Conn]struct{}),
		status:      Init,
		ctx:         ctx,
		cancel:      cancel,
		acceptDone:  make(chan struct{}),
		doneCh:      make(chan struct{}),
	}, nil
}

func (s *TCPServer) checkServerAndStart(listener net.Listener, listenErr error) (err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch s.status {
	case Init:
		if listenErr != nil {
			return listenErr
		}
		if listener != nil {
			s.listener = listener
			s.status = Running
			go s.acceptLoop()
		}
	case Running:
		err = ErrServerStarted
	case Terminated, Stopped:
		err = ErrServerClosed
	default:
		err = ErrInvalidStatus
	}
	return err
}

func (s *TCPServer) Start() (err error) {
	err = s.checkServerAndStart(nil, nil)
	if err != nil {
		return
	}
	listener, err := net.Listen("tcp", s.addr)
	err = s.checkServerAndStart(listener, err)
	if err != nil && listener != nil {
		lerr := listener.Close()
		if lerr != nil {
			log.Printf("listener close error: %v\n", lerr)
		}
	}
	return
}

func (s *TCPServer) recoverAccept() (conn net.Conn, err error) {
	retry := 1
	for retry <= s.maxRetry {
		s.mu.Lock()
		if s.status != Running {
			s.mu.Unlock()
			return nil, ErrServerClosed
		}
		s.mu.Unlock()
		delay := min(time.Duration((1<<(retry-1)))*MinBackOff, MaxBackOff)
		timer := time.NewTimer(delay)
		select {
		case <-timer.C:
			conn, err = s.listener.Accept()
			if errors.Is(err, net.ErrClosed) {
				return nil, net.ErrClosed
			}
			var netErr net.Error
			if errors.As(err, &netErr) && (netErr.Temporary() || netErr.Timeout()) {
				retry++
				continue
			}
			if err != nil {
				return nil, err
			}
			return conn, nil
		case <-s.ctx.Done():
			timer.Stop()
			return nil, s.ctx.Err()
		}
	}
	return nil, errors.Join(ErrReachMaxRetry, err)
}

func (s *TCPServer) acceptLoop() {
	defer close(s.acceptDone)
	for {
		if err := s.ctx.Err(); err != nil {
			log.Printf("context canceled, quit accept loop")
			break
		}
		s.mu.Lock()
		if s.status != Running {
			s.mu.Unlock()
			break
		}
		s.mu.Unlock()
		conn, err := s.listener.Accept()
		if errors.Is(err, net.ErrClosed) {
			log.Printf("acceptLoop tcp server has closed, quit accept loop")
			s.mu.Lock()
			if s.status == Running {
				s.mu.Unlock()
				go s.Shutdown(context.Background())
				break
			}
			s.mu.Unlock()
			break
		}
		if err != nil {
			log.Printf("acceptLoop accept connection error: %v\n", err)
			conn, err = s.recoverAccept()
			if errors.Is(err, ErrServerClosed) {
				break
			}
			if errors.Is(err, context.Canceled) {
				break
			}
			if err != nil {
				go s.Shutdown(context.Background())
				break
			}
		}

		s.mu.Lock()
		if s.status != Running {
			s.mu.Unlock()
			err := conn.Close()
			log.Printf("acceptLoop close connection error: %v\n", err)
			break
		}
		s.conns[conn] = struct{}{}
		s.wg.Go(func() {
			err := s.handleConnection(conn)
			if err != nil {
				log.Printf("handle connection error: %v\n", err)
			}
		})
		s.mu.Unlock()
	}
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

func (s *TCPServer) handleConnection(conn net.Conn) (err error) {
	defer func() {
		if p := recover(); p != nil {
			log.Println(string(debug.Stack()))
			err = errors.Join(err, ErrHandlePanic)
			log.Printf("handleConnection panic: %v\n", p)
		}
		if err := conn.Close(); err != nil {
			log.Printf("handleConnection close connection error: %v\n", err)
		}

		s.mu.Lock()
		delete(s.conns, conn)
		s.mu.Unlock()
	}()
	data := make([]byte, 1024)
	for {
		n, readErr := conn.Read(data)
		if n > 0 {
			err := writeAll(conn, data[:n])
			if err != nil {
				log.Printf("server write data error: %v\n", err)
				return err
			}
		}
		if errors.Is(readErr, io.EOF) {
			log.Printf("server connection disconnected")
			return readErr
		}
		if readErr != nil {
			return readErr
		}
	}
}

func (s *TCPServer) forceCloseConnections() {
	s.mu.Lock()
	conns := make([]net.Conn, 0, len(s.conns))
	for conn := range s.conns {
		conns = append(conns, conn)
	}
	s.mu.Unlock()
	for _, conn := range conns {
		if err := conn.Close(); err != nil {
			log.Printf("force close connection error: %v\n", err)
		}
	}
}

func (s *TCPServer) runShutdown() {
	s.mu.Lock()
	if s.status == Terminated {
		listener := s.listener
		s.mu.Unlock()
		s.cancel()
		if err := listener.Close(); err != nil {
			s.mu.Lock()
			s.closeErr = err
			s.mu.Unlock()
			log.Printf("shutdown: close listener error: %v\n", err)
		}
		<-s.acceptDone
		timer := time.NewTimer(s.gracePeriod)
		defer timer.Stop()
		handlerDone := make(chan struct{})
		go func() {
			s.wg.Wait()
			close(handlerDone)
		}()
		select {
		case <-handlerDone:
		case <-timer.C:
			s.forceCloseConnections()
			<-handlerDone
		}
		s.mu.Lock()
		s.status = Stopped
		s.mu.Unlock()
		close(s.doneCh)
		return
	}
	s.mu.Unlock()
}

func (s *TCPServer) Shutdown(ctx context.Context) error {
	if ctx == nil {
		return ErrNilContext
	}
	s.mu.Lock()
	switch s.status {
	case Init:
		s.status = Stopped
		s.mu.Unlock()
		s.cancel()
		close(s.doneCh)
		return nil
	case Running:
		s.status = Terminated
		s.mu.Unlock()
		go s.runShutdown()
	case Terminated:
		s.mu.Unlock()
	case Stopped:
		err := s.closeErr
		s.mu.Unlock()
		return err
	default:
		s.mu.Unlock()
		return ErrInvalidStatus
	}
	select {
	case <-s.doneCh:
		s.mu.Lock()
		err := s.closeErr
		s.mu.Unlock()
		return err
	case <-ctx.Done():
		return ctx.Err()
	}
}
