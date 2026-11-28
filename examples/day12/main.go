package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"golang.org/x/sync/errgroup"
)

func main() {
	group, ctx := errgroup.WithContext(context.Background())
	group.SetLimit(2)
	group.Go(func() error {
		time.Sleep(time.Second)
		return errors.New("Task-A failed")
	})

	group.Go(func() error {
		for {
			select {
			case <-ctx.Done():
				fmt.Println("Task-B canceled")
				return ctx.Err()
			default:
				time.Sleep(100 * time.Millisecond)
				fmt.Println("Task-B running")
			}
		}
	})

	group.Go(func() error {
		time.Sleep(2000 * time.Millisecond)
		return nil
	})

	if err := group.Wait(); err != nil {
		fmt.Printf("error group failed: %v\n", err)
	}
	fmt.Println("main exit")
}
