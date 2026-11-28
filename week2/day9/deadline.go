package main

import (
	"context"
	"fmt"
	"time"
)

func RunWithDeadline(ctx context.Context) {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			fmt.Println("Worker: receive cancel signal")
			fmt.Println("Worker: exit")
			fmt.Printf("Worker: %v\n", ctx.Err())
			return
		case <-ticker.C:
			fmt.Println("Worker: running")
		}
	}
}
