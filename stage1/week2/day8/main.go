package main

import (
	"fmt"
	"log"
)

func main() {
	tasks := make([]Task, 0)
	for i := 1; i <= 10; i++ {
		task := Task{
			ID:   i,
			Name: fmt.Sprintf("Task-%d", i),
		}
		tasks = append(tasks, task)
	}
	p, err := NewPool(3, tasks)
	if err != nil {
		log.Fatalf("worker pool create failed: %v\n", err)
	}

	results := p.Run()
	for _, result := range results {
		fmt.Println(result)
	}
	fmt.Printf("result size: %d\n", len(results))
}
