package main

import (
	"fmt"
	"sync"
)

func RunMutex() {
	var wg sync.WaitGroup
	var mux sync.Mutex
	count := 0
	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 1000 {
				mux.Lock()
				count++
				mux.Unlock()
			}
		}()
	}
	wg.Wait()
	fmt.Printf("expect count: %d; final count: %d\n", 100000, count)
}
