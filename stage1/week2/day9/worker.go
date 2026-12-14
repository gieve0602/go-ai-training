package main

import (
	"context"
	"fmt"
	"sync"
)

//要求：
//- 使用 defer wg.Done()。
//- 等待任务时使用 select 监听 ctx.Done() 和 jobs。
//- Channel 关闭后正常退出。
//- 执行任务时调用 ExecuteTask(ctx, task)。
//- 发送结果时使用 select 同时监听 ctx.Done() 和 results。
//- 每个 Worker 退出时打印日志。

func Worker(ctx context.Context, id int, jobs <-chan Task, results chan<- Result, wg *sync.WaitGroup) {
	defer wg.Done()
	defer fmt.Printf("Worker-%d exit\n", id)
	fmt.Printf("Worker-%d start\n", id)
	for {
		select {
		case <-ctx.Done():
			fmt.Printf("Worker-%d: receive cancel signal\n", id)
			return
		case task, ok := <-jobs:
			if !ok {
				return
			}
			result := ExecuteTask(ctx, task)
			select {
			case <-ctx.Done():
				fmt.Printf("Worker-%d: receive cancel signal\n", id)
				return
			case results <- result:
			}
		}
	}
}
