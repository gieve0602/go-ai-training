package main

import (
	"fmt"
	"sync"
	"sync/atomic"
)

func RunAtomic() {
	var wg sync.WaitGroup
	var count atomic.Int64

	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 1000 {
				count.Add(1)
			}
		}()
	}
	wg.Wait()
	fmt.Printf("expect count: 100000; final count: %d\n", count.Load())
}
