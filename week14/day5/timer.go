package main

import (
	"errors"
	"strings"
	"sync"
	"time"
)

var ErrInvalidParameter = errors.New("invalid parameter")

type Entry struct {
	Value     any
	ExpiresAt time.Time
	Version   uint64
}
type TimerNode struct {
	key       string
	ExpiresAt time.Time
	Version   uint64
	Rounds    int64
}
type WheelSlot struct {
	nodes      []*TimerNode
	generation uint64
}
type TimingWheel struct {
	slots        []WheelSlot
	currentIndex int64
	tick         time.Duration
	mu           sync.Mutex
}

func calculateSlot(currentIndex, wheelSize int64, tick time.Duration, ttl time.Duration) (int64, error) {
	if currentIndex < 0 || wheelSize <= 0 || tick <= 0 || ttl <= 0 || currentIndex >= wheelSize {
		return -1, ErrInvalidParameter
	}
	ticks := int64(ttl / tick)
	if ttl%tick != 0 {
		ticks++
	}
	offset := ticks % wheelSize
	slot := currentIndex
	if offset >= wheelSize-currentIndex {
		slot = offset - (wheelSize - currentIndex)
	} else {
		slot += offset
	}
	return slot, nil
}

func calculateRounds(ttl, tick time.Duration, wheelSize int64) (int64, error) {
	if ttl <= 0 || tick <= 0 || wheelSize <= 0 {
		return -1, ErrInvalidParameter
	}
	ticks := int64(ttl / tick)
	if ttl%tick != 0 {
		ticks++
	}
	rounds := (ticks - 1) / wheelSize
	return rounds, nil
}

func calculateSchedule(
	currentIndex int64,
	wheelSize int64,
	tick time.Duration,
	ttl time.Duration,
) (slot int64, rounds int64, err error) {
	slot, err = calculateSlot(currentIndex, wheelSize, tick, ttl)
	if err != nil {
		return -1, -1, err
	}
	rounds, err = calculateRounds(ttl, tick, wheelSize)
	if err != nil {
		return -1, -1, err
	}
	return slot, rounds, nil
}

func NewTimingWheel(wheelSize int, tick time.Duration) (*TimingWheel, error) {
	if wheelSize <= 0 || tick <= 0 {
		return nil, ErrInvalidParameter
	}
	return &TimingWheel{
		slots: make([]WheelSlot, wheelSize),
		tick:  tick,
	}, nil
}

func (w *TimingWheel) Add(key string, ttl time.Duration, version uint64) error {
	if strings.TrimSpace(key) == "" || ttl <= 0 {
		return ErrInvalidParameter
	}
	w.mu.Lock()
	defer w.mu.Unlock()
	slot, rounds, err := calculateSchedule(w.currentIndex, int64(len(w.slots)), w.tick, ttl)
	if err != nil {
		return err
	}
	tn := &TimerNode{
		key:       key,
		ExpiresAt: time.Now().Add(ttl),
		Version:   version,
		Rounds:    rounds,
	}
	w.slots[slot].nodes = append(w.slots[slot].nodes, tn)
	w.slots[slot].generation++
	return nil
}

func (w *TimingWheel) Advance() []*TimerNode {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.currentIndex = (w.currentIndex + 1) % int64(len(w.slots))
	currentWs := w.slots[w.currentIndex]
	remainNodes := make([]*TimerNode, 0, len(currentWs.nodes))
	optionNodes := make([]*TimerNode, 0)

	for _, node := range currentWs.nodes {
		if node.Rounds > 0 {
			node.Rounds--
			remainNodes = append(remainNodes, node)
			continue
		}
		if node.Rounds == 0 {
			optionNodes = append(optionNodes, node)
		}
	}
	if len(currentWs.nodes) != 0 {
		w.slots[w.currentIndex].generation++
	}
	w.slots[w.currentIndex].nodes = remainNodes
	return optionNodes
}
