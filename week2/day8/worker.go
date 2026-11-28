package main

import (
	"fmt"
	"sync"
)

func Worker(id int, jobs <-chan Task, results chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()
	defer fmt.Printf("Worker-%d exit\n", id)
	fmt.Printf("Worker-%d start\n", id)
	for task := range jobs {
		results <- ExecuteTask(task)
	}
}
