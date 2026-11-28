package main

import (
	"context"
	"fmt"
	"time"
)

func RunWithTimeout(ctx context.Context) {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	for {
		select {
		case <-ctx.Done():
			fmt.Println("Worker: receiver cancel signal")
			fmt.Println("Worker: exit")
			fmt.Printf("Worker: %s\n", ctx.Err())
			return
		case <-ticker.C:
			fmt.Println("Worker: running")
		}
	}
}
