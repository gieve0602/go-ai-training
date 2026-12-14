package main

import (
	"context"
	"errors"
	"sync"
)

const DefaultWorkerCount = 3

var (
	ErrTasksEmpty  = errors.New("task list cannot be empty")
	ErrNilReceiver = errors.New("receiver cannot be nil")
)

type Pool struct {
	WorkerCount int
	Tasks       []Task
	ctx         context.Context
	cancel      context.CancelFunc
}

func NewPool(count int, tasks []Task) (*Pool, error) {
	if count <= 0 {
		count = DefaultWorkerCount
	}
	if len(tasks) == 0 {
		return nil, ErrTasksEmpty
	}
	ctx, cancel := context.WithCancel(context.Background())
	return &Pool{
		WorkerCount: count,
		Tasks:       tasks,
		ctx:         ctx,
		cancel:      cancel,
	}, nil
}

func (p *Pool) Run() ([]Result, error) {
	if p == nil {
		return nil, ErrNilReceiver
	}
	jobs := make(chan Task)
	results := make(chan Result)
	var wg sync.WaitGroup

	// create 3 worker
	wg.Add(p.WorkerCount)
	for i := 1; i <= p.WorkerCount; i++ {
		go Worker(p.ctx, i, jobs, results, &wg)
	}

	var producerWg sync.WaitGroup
	producerWg.Add(1)
	go func() {
		defer producerWg.Done()
		defer close(jobs)
		for _, task := range p.Tasks {
			select {
			case <-p.ctx.Done():
				return
			case jobs <- task:
			}
		}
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
	producerWg.Wait()
	wg.Wait()
	close(results)
	collectorWg.Wait()
	return r, nil
}

func (p *Pool) Stop() error {
	if p == nil {
		return ErrNilReceiver
	}
	p.cancel()
	return nil
}
