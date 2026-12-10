package main

import (
	"errors"
	"sync"
	"time"
)

var ErrInvalidStatus = errors.New("invalid worker status")

type WorkerStatus int

const (
	Init WorkerStatus = iota
	Running
	Stopping
	Stopped
)

type TTLEvictionWorker struct {
	timingWheel *TimingWheel
	store       *Store
	interval    time.Duration
	mu          sync.Mutex
	status      WorkerStatus
	stopCh      chan struct{}
	doneCh      chan struct{}
}

func NewTTLEvictionWorker() (*TTLEvictionWorker, error) {
	tw, err := NewTimingWheel(60, 1*time.Second)
	if err != nil {
		return nil, err
	}
	return &TTLEvictionWorker{
		timingWheel: tw,
		store:       NewStore(),
		interval:    1 * time.Second,
		status:      Init,
		stopCh:      make(chan struct{}),
		doneCh:      make(chan struct{}),
	}, nil
}

func (w *TTLEvictionWorker) worker() {
	ticker := time.NewTicker(w.interval)
	defer func() {
		w.mu.Lock()
		w.status = Stopped
		w.mu.Unlock()
		ticker.Stop()
		close(w.doneCh)
	}()

	for {
		select {
		case <-w.stopCh:
			return
		case <-ticker.C:
			nodes := w.timingWheel.Advance()
			for _, node := range nodes {
				w.store.EvictByTimerNode(node, time.Now())
			}
		}
	}
}

func (w *TTLEvictionWorker) Start() error {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.status != Init {
		return ErrInvalidStatus
	}
	w.status = Running
	go w.worker()
	return nil
}

func (w *TTLEvictionWorker) Stop() error {
	w.mu.Lock()
	switch w.status {
	case Running:
		w.status = Stopping
		close(w.stopCh)
		w.mu.Unlock()
		<-w.doneCh
		return nil
	case Stopping:
		w.mu.Unlock()
		<-w.doneCh
		return nil
	case Stopped:
		w.mu.Unlock()
		return nil
	case Init:
		w.status = Stopped
		close(w.stopCh)
		close(w.doneCh)
		w.mu.Unlock()
		return nil
	default:
		w.mu.Unlock()
		return ErrInvalidStatus
	}
}

func (w *TTLEvictionWorker) Status() WorkerStatus {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.status
}
