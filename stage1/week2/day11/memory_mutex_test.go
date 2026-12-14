package main

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
)

func TestMutexVisibility(t *testing.T) {
	var wg sync.WaitGroup
	var mu sync.Mutex
	var data int

	wg.Add(2)
	go func() {
		defer wg.Done()
		mu.Lock()
		data = 100
		mu.Unlock()
	}()
	go func() {
		defer wg.Done()
		mu.Lock()
		value := data
		mu.Unlock()
		fmt.Printf("data: %d\n", value)
	}()

	wg.Wait()
}

func TestBufferedChannelRace(t *testing.T) {
	var data int
	ch := make(chan struct{}, 1)

	go func() {
		data = 100
		<-ch
	}()

	ch <- struct{}{}
	fmt.Println(data)
}

func TestAtomicVisibility(t *testing.T) {
	var data int
	var flag atomic.Bool
	var wg sync.WaitGroup

	wg.Add(2)
	go func() {
		defer wg.Done()
		data = 100
		flag.Store(true)
	}()

	go func() {
		defer wg.Done()
		for {
			if flag.Load() {
				if data != 100 {
					t.Errorf("expected 100, but got %d\n", data)
				}
				break
			}
		}
	}()
	wg.Wait()
}
