package main

import (
	"context"
	"errors"
	"log"
	"net"
	"slices"
	"sync"
)

var (
	ErrConnPoolClosed      = errors.New("connection has closed")
	ErrConnNotBelongToPool = errors.New("connection not belong to connection pool")
	ErrConnReachMaxLimit   = errors.New("connection request reached max limit")
)

type ConnPool struct {
	addr     string
	maxConns int
	total    int
	idle     []net.Conn
	active   map[net.Conn]struct{}
	closed   bool
	notify   chan struct{}
	mu       sync.Mutex
}

func NewConnPool(maxConns int, addr string) *ConnPool {
	if maxConns <= 0 {
		maxConns = 10
	}
	return &ConnPool{
		addr:     addr,
		maxConns: maxConns,
		idle:     make([]net.Conn, 0, maxConns),
		active:   make(map[net.Conn]struct{}),
		notify:   make(chan struct{}),
	}
}

func (c *ConnPool) signalLocked() {
	close(c.notify)
	c.notify = make(chan struct{})
}

func (c *ConnPool) Acquire(ctx context.Context) (net.Conn, error) {
	for {
		c.mu.Lock()
		if c.closed {
			c.mu.Unlock()
			return nil, ErrConnPoolClosed
		}
		if len(c.idle) > 0 {
			conn := c.idle[0]
			c.active[conn] = struct{}{}
			c.idle = slices.Delete(c.idle, 0, 1)
			c.mu.Unlock()
			return conn, nil
		}
		if c.total < c.maxConns {
			c.total++
			c.mu.Unlock()
			var d net.Dialer
			conn, err := d.DialContext(ctx, "tcp", c.addr)
			if err != nil {
				c.mu.Lock()
				c.total--
				c.signalLocked()
				c.mu.Unlock()
				return nil, err
			}
			c.mu.Lock()
			if !c.closed {
				c.active[conn] = struct{}{}
				c.mu.Unlock()
				return conn, nil
			}
			c.total--
			c.signalLocked()
			c.mu.Unlock()
			if err := conn.Close(); err != nil {
				log.Printf("close conn error: %v\n", err)
			}
		}

		notify := c.notify
		c.mu.Unlock()

		select {
		case <-notify:
			continue
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
}

func (c *ConnPool) Release(conn net.Conn, healthy bool) error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return ErrConnPoolClosed
	}
	_, ok := c.active[conn]
	if !ok {
		c.mu.Unlock()
		return ErrConnNotBelongToPool
	}
	delete(c.active, conn)
	if healthy {
		c.idle = append(c.idle, conn)
		c.signalLocked()
		c.mu.Unlock()
		return nil
	} else {
		c.total--
		c.signalLocked()
		c.mu.Unlock()
		if err := conn.Close(); err != nil {
			log.Printf("ConnPool release connection: close connection error %v\n", err)
		}
		return nil
	}
}

func (c *ConnPool) Close() error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}
	c.closed = true
	conns := make([]net.Conn, 0, c.maxConns)
	conns = append(conns, c.idle...)
	for conn := range c.active {
		conns = append(conns, conn)
	}
	c.idle = nil
	c.active = make(map[net.Conn]struct{})
	c.total -= len(conns)
	c.signalLocked()
	c.mu.Unlock()
	for _, conn := range conns {
		err := conn.Close()
		if err != nil {
			log.Printf("ConnPool: connection close error %v\n", err)
		}
	}
	return nil
}
