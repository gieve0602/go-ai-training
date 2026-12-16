package main

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sync"
	"sync/atomic"
	"time"
)

var (
	ErrInvalidParameter  = errors.New("invalid parameter")
	ErrInvalidStatus     = errors.New("invalid status")
	ErrTokenBucketClosed = errors.New("token bucket has closed")
)

type (
	CleanupFunc  func() error
	BucketStatus int
)

const (
	Init BucketStatus = iota
	Running
	Terminated
	Closed
)

type TokenBucket struct {
	capacity     float64
	rate         float64
	tokens       float64
	lastRefill   time.Time
	mu           sync.Mutex
	status       BucketStatus
	closeErr     error
	closeCh      chan struct{}
	doneCh       chan struct{}
	cleanupCount atomic.Int32
	cleanupFunc  CleanupFunc
}

func NewTokenBucket(capacity, rate float64) (*TokenBucket, error) {
	if capacity <= 0 || rate <= 0 || math.IsNaN(rate) || math.IsInf(rate, 0) || math.IsNaN(capacity) || math.IsInf(capacity, 0) {
		return nil, ErrInvalidParameter
	}
	return &TokenBucket{
		capacity:   capacity,
		rate:       rate,
		tokens:     capacity,
		lastRefill: time.Now(),
		status:     Init,
		closeCh:    make(chan struct{}),
		doneCh:     make(chan struct{}),
	}, nil
}

func (b *TokenBucket) refillLocked(now time.Time) {
	if !now.After(b.lastRefill) {
		return
	}
	elapsed := now.Sub(b.lastRefill)
	newTokens := min(b.capacity, b.tokens+elapsed.Seconds()*b.rate)
	b.tokens = newTokens
	b.lastRefill = now
}

func (b *TokenBucket) Allow() (bool, error) {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.status != Running {
		return false, ErrTokenBucketClosed
	}
	b.refillLocked(time.Now())
	if b.tokens < 1 {
		return false, nil
	}
	b.tokens--
	return true, nil
}

func (b *TokenBucket) AllowN(n int) (bool, error) {
	fn := float64(n)
	if fn <= 0 || fn > b.capacity {
		return false, nil
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.status != Running {
		return false, ErrTokenBucketClosed
	}
	b.refillLocked(time.Now())
	if fn > b.tokens {
		return false, nil
	}
	b.tokens -= fn
	return true, nil
}

func waitForToken(ctx context.Context, closeCh <-chan struct{}, d time.Duration) error {
	timer := time.NewTimer(time.Duration(d))
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-closeCh:
		return ErrTokenBucketClosed
	case <-timer.C:
		return nil
	}
}

func (b *TokenBucket) Wait(ctx context.Context) error {
	for {
		if err := ctx.Err(); err != nil {
			return err
		}
		ok, err := b.Allow()
		if err != nil {
			return err
		}
		if ok {
			return nil
		}
		b.mu.Lock()
		if b.status != Running {
			b.mu.Unlock()
			return ErrTokenBucketClosed
		}
		waitTime := (1 - b.tokens) / b.rate
		b.mu.Unlock()
		if waitTime <= 0 {
			ok, err := b.Allow()
			if err != nil {
				return err
			}
			if ok {
				return nil
			}
			continue
		}
		if err := waitForToken(ctx, b.closeCh, time.Duration(waitTime*float64(time.Second))); err != nil {
			return err
		}
	}
}

func (b *TokenBucket) Start() error {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.status != Init {
		return ErrInvalidStatus
	}
	b.status = Running
	return nil
}

func (b *TokenBucket) cleanup() error {
	b.cleanupCount.Add(1)
	if b.cleanupFunc != nil {
		return b.cleanupFunc()
	}
	return nil
}

func (b *TokenBucket) Close() (err error) {
	b.mu.Lock()
	switch b.status {
	case Init, Running:
		b.status = Terminated
		close(b.closeCh)
		b.mu.Unlock()
	case Terminated:
		b.mu.Unlock()
		<-b.doneCh
		b.mu.Lock()
		err = b.closeErr
		b.mu.Unlock()
		return err
	case Closed:
		err = b.closeErr
		b.mu.Unlock()
		return err
	default:
		b.mu.Unlock()
		return ErrInvalidStatus
	}

	defer func() {
		if p := recover(); p != nil {
			err = fmt.Errorf("cleanup panic: %v", p)
		}
		b.mu.Lock()
		b.closeErr = err
		b.status = Closed
		close(b.doneCh)
		b.mu.Unlock()
	}()

	err = b.cleanup()
	return err
}
