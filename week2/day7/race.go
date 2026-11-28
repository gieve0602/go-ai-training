package main

import (
	"fmt"
	"sync"
)

func RunRace() {
	var wg sync.WaitGroup
	count := 0

	for range 100 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for range 1000 {
				count++
			}
		}()
	}
	wg.Wait()
	fmt.Printf("expect count: %d;final count: %d\n", 100000, count)
}
