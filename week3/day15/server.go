package main

import (
	"errors"
	"io"
	"log"
	"net"
	"sync"
)

var ErrInvalidStatus = errors.New("invalid server status")

type ServerStatus int

const (
	Init ServerStatus = iota
	Running
	Shutdown
	Closed
)

type TCPServer struct {
	listener     net.Listener
	mu           sync.Mutex
	wg           sync.WaitGroup
	conns        map[net.Conn]struct{}
	status       ServerStatus
	shutdownDone chan struct{}
}

func NewTCPServer() *TCPServer {
	return &TCPServer{
		conns:        make(map[net.Conn]struct{}),
		status:       Init,
		shutdownDone: make(chan struct{}),
	}
}

func (s *TCPServer) registerConn(conn net.Conn) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.status != Running {
		return false
	}
	s.conns[conn] = struct{}{}
	return true
}

func (s *TCPServer) addConnection(conn net.Conn) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.status != Running {
		return false
	}
	s.conns[conn] = struct{}{}
	s.wg.Add(1)
	go s.handleConnection(conn)
	return true
}

func (s *TCPServer) unregisterConn(conn net.Conn) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.conns, conn)
}

func writeAll(conn net.Conn, data []byte) error {
	for len(data) > 0 {
		n, err := conn.Write(data)
		if err != nil {
			return err
		}
		if n == 0 {
			return io.ErrShortWrite
		}
		data = data[n:]
	}
	return nil
}

func (s *TCPServer) handleConnection(conn net.Conn) {
	defer s.wg.Done()
	defer conn.Close()
	defer s.unregisterConn(conn)
	data := make([]byte, 1024)
	for {
		n, readErr := conn.Read(data)
		if n > 0 {
			err := writeAll(conn, data[:n])
			if err != nil {
				log.Printf("server write data failed: %v\n", err)
				break
			}
		}
		if errors.Is(readErr, io.EOF) {
			log.Println("client connection disconnect")
			break
		}
		if readErr != nil {
			break
		}
	}
}

func (s *TCPServer) Shutdown() {
	s.mu.Lock()
	if s.status == Init {
		s.status = Closed
		close(s.shutdownDone)
		s.mu.Unlock()
		return
	}
	if s.status == Shutdown {
		done := s.shutdownDone
		s.mu.Unlock()
		<-done
		return
	}
	if s.status == Closed {
		s.mu.Unlock()
		return
	}
	s.status = Shutdown
	conns := make([]net.Conn, 0, len(s.conns))
	for conn := range s.conns {
		conns = append(conns, conn)
	}
	s.mu.Unlock()
	err := s.listener.Close()
	if err != nil && !errors.Is(err, net.ErrClosed) {
		log.Printf("close listener error: %v\n", err)
	}
	for _, conn := range conns {
		err := conn.Close()
		if err != nil && !errors.Is(err, net.ErrClosed) {
			log.Printf("close client connection error: %v\n", err)
		}
	}
	s.wg.Wait()
	s.mu.Lock()
	s.status = Closed
	close(s.shutdownDone)
	s.mu.Unlock()
}

func (s *TCPServer) Start() error {
	listener, err := net.Listen("tcp", ":8080")
	if err != nil {
		return err
	}
	s.mu.Lock()
	if s.status != Init {
		s.mu.Unlock()
		listener.Close()
		return ErrInvalidStatus
	}
	s.listener = listener
	s.status = Running
	s.mu.Unlock()

	s.wg.Go(func() {
		for {
			conn, err := listener.Accept()
			if errors.Is(err, net.ErrClosed) {
				break
			}
			if err != nil {
				log.Printf("accept tcp connection failed: %v\n", err)
				break
			}
			log.Printf("accept client connection： %s\n", conn.RemoteAddr().String())
			if ok := s.addConnection(conn); !ok {
				connErr := conn.Close()
				if connErr != nil {
					log.Printf("close connection error: %v\n", connErr)
				}
			}
		}
	})
	return nil
}
