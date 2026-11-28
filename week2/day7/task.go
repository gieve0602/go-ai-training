package main

import (
	"fmt"
	"time"
)

// 要求：
//	1. 使用 fmt.Printf 输出任务开始信息。
//	2. 使用 time.Sleep(500 * time.Millisecond) 模拟任务执行。
//	3. 输出任务完成信息。
//	4. 不允许修改 Task 的 ID 和 Name。

type Task struct {
	ID   int
	Name string
}

func ExecuteTask(task *Task) {
	fmt.Printf("Task-%d start\n", task.ID)
	time.Sleep(500 * time.Millisecond)
	fmt.Printf("Task-%d finish\n", task.ID)
}
