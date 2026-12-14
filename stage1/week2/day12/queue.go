package main

import (
	"context"
	"errors"
	"sync"
)

var ErrContextNil = errors.New("context must not be nil")

type Queue struct {
	mu    sync.Mutex
	cond  *sync.Cond
	tasks []Task
}

func NewQueue() *Queue {
	q := &Queue{
		tasks: make([]Task, 0),
	}

	q.cond = sync.NewCond(&q.mu)
	return q
}

func (q *Queue) Put(task Task) {
	q.cond.L.Lock()
	defer q.cond.L.Unlock()
	q.tasks = append(q.tasks, task)
	q.cond.Signal()
}

func (q *Queue) Get() Task {
	q.cond.L.Lock()
	defer q.cond.L.Unlock()
	for len(q.tasks) == 0 {
		q.cond.Wait()
	}
	task := q.tasks[0]
	q.tasks = q.tasks[1:]
	return task
}

func (q *Queue) GetContext(ctx context.Context) (Task, error) {
	if ctx == nil {
		return Task{}, ErrContextNil
	}

	q.cond.L.Lock()
	defer q.cond.L.Unlock()
	stop := context.AfterFunc(ctx, func() {
		q.cond.L.Lock()
		defer q.cond.L.Unlock()
		q.cond.Broadcast()
	})
	defer stop()
	for len(q.tasks) == 0 && ctx.Err() == nil {
		q.cond.Wait()
	}
	if err := ctx.Err(); err != nil {
		return Task{}, err
	}
	task := q.tasks[0]
	q.tasks = q.tasks[1:]
	return task, nil
}

func (q *Queue) RemoveSentinels(sentinel Task) {
	q.cond.L.Lock()
	defer q.cond.L.Unlock()

	oldTasks := q.tasks
	q.tasks = make([]Task, 0)
	for _, oldTask := range oldTasks {
		if oldTask == sentinel {
			continue
		}
		q.tasks = append(q.tasks, oldTask)
	}
}
