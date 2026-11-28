package main

import (
	"context"
	"fmt"
	"time"
)

type Task struct {
	ID   int
	Name string
}

type Result struct {
	TaskID   int
	Output   string
	Canceled bool
}

func ExecuteTask(ctx context.Context, task Task) Result {
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	count := 0
	for {
		select {
		case <-ctx.Done():
			fmt.Printf("Task-%d: receive cancel signal\n", task.ID)
			fmt.Printf("Task-%d: exit\n", task.ID)
			return Result{
				TaskID:   task.ID,
				Output:   fmt.Sprintf("Task-%d: receive cancel signal, task exit", task.ID),
				Canceled: true,
			}
		case <-ticker.C:
			if err := ctx.Err(); err != nil {
				return Result{
					TaskID:   task.ID,
					Output:   fmt.Sprintf("Task-%d: receive cancel signal, task exit", task.ID),
					Canceled: true,
				}
			}
			count++
			fmt.Printf("Task-%d: process %d%%\n", task.ID, count*10)
			if count == 10 {
				return Result{
					TaskID:   task.ID,
					Output:   fmt.Sprintf("Task-%d completed", task.ID),
					Canceled: false,
				}
			}
		}
	}
}
