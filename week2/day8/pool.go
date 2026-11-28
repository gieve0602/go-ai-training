package main

import (
	"errors"
	"sync"
)

const DefaultWorkerCount = 3

var ErrTasksEmpty = errors.New("task list cannot be empty")

type Pool struct {
	WorkerCount int
	Tasks       []Task
}

func NewPool(count int, tasks []Task) (*Pool, error) {
	if count <= 0 {
		count = DefaultWorkerCount
	}
	if len(tasks) == 0 {
		return nil, ErrTasksEmpty
	}
	return &Pool{
		WorkerCount: count,
		Tasks:       tasks,
	}, nil
}

//这一步只完成三个动作：
//1. 创建 jobs Channel，类型为 chan Task。
//2. 创建 results Channel，类型为 chan Result。
//3. 创建 WaitGroup，并启动 p.WorkerCount 个 Worker。
//要求：
//- jobs 暂时使用无缓冲 Channel。
//- results 暂时使用无缓冲 Channel。
//- 启动 Worker 前调用 wg.Add()。
//- Worker ID 从 1 开始。
//- 暂时不要投递任务。
//- 暂时不要关闭任何 Channel。
//- 暂时不要调用 wg.Wait()。

func (p *Pool) Run() []Result {
	jobs := make(chan Task)
	results := make(chan Result)
	var wg sync.WaitGroup

	// create 3 worker
	wg.Add(p.WorkerCount)
	for i := 1; i <= p.WorkerCount; i++ {
		go Worker(i, jobs, results, &wg)
	}

	go func() {
		for _, task := range p.Tasks {
			jobs <- task
		}
		close(jobs)
	}()

	var collectorWg sync.WaitGroup
	var r []Result
	collectorWg.Add(1)
	go func() {
		defer collectorWg.Done()
		for result := range results {
			r = append(r, result)
		}
	}()
	wg.Wait()
	close(results)
	collectorWg.Wait()
	return r
}
