package main

import (
	"errors"
	"sync"
	"time"
)

var ErrInvalidParameter = errors.New("invalid parameter")

type TokenBucket struct {
	capacity   float64
	rate       float64
	tokens     float64
	lastRefill time.Time
	mu         sync.Mutex
}

func NewTokenBucket(capacity, rate float64) (*TokenBucket, error) {
	if capacity <= 0 || rate <= 0 {
		return nil, ErrInvalidParameter
	}
	return &TokenBucket{
		capacity:   capacity,
		rate:       rate,
		tokens:     capacity,
		lastRefill: time.Now(),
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

func (b *TokenBucket) Allow() bool {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.refillLocked(time.Now())
	if b.tokens < 1 {
		return false
	}
	b.tokens--
	return true
}
