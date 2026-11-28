package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

func RunWithCancel(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			fmt.Println("Worker: context canceled")
			fmt.Println("Worker: exit")
			return
		case <-ticker.C:
			fmt.Println("Worker: running")
		}
	}
}
