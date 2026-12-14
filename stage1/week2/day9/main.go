package main

import (
	"fmt"
	"sync"
	"time"
)

func main() {
	var wg sync.WaitGroup
	tasks := make([]Task, 0)
	for i := 1; i <= 10; i++ {
		tasks = append(tasks, Task{
			ID:   i,
			Name: fmt.Sprintf("Task-%d", i),
		})
	}
	pool, err := NewPool(3, tasks)
	if err != nil {
		fmt.Printf("Main: pool create faile %v\n", err)
		return
	}
	var results []Result
	wg.Add(1)
	go func() {
		defer wg.Done()
		runResults, runErr := pool.Run()
		if runErr != nil {
			fmt.Printf("Pool: run failed %v\n", runErr)
		}
		results = runResults
	}()

	time.Sleep(2 * time.Second)
	stopErr := pool.Stop()
	if stopErr != nil {
		fmt.Printf("Pool: stop failed %v\n", stopErr)
	}
	wg.Wait()

	for _, result := range results {
		fmt.Println(result)
	}
	fmt.Printf("result size: %d\n", len(results))
}
