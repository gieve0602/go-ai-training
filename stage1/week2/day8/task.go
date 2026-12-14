package main

import (
	"fmt"
	"time"
)

type Task struct {
	ID   int
	Name string
}

type Result struct {
	TaskID int
	Output string
}

func ExecuteTask(task Task) Result {
	fmt.Printf("Task-%d start\n", task.ID)
	time.Sleep(500 * time.Millisecond)
	fmt.Printf("Task-%d finish\n", task.ID)
	return Result{
		TaskID: task.ID,
		Output: fmt.Sprintf("Task-%d completed", task.ID),
	}
}
