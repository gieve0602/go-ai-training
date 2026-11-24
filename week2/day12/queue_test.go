package main

import (
	"context"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestQueueGetContextCancel(t *testing.T) {
	q := NewQueue()

	ctx, cancel := context.WithCancel(t.Context())
	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()
		_, err := q.GetContext(ctx)
		assert.Equal(t, context.Canceled, err)
	}()

	time.Sleep(100 * time.Millisecond)
	cancel()
	wg.Wait()
}

func TestQueueGetContextCanceledWithTask(t *testing.T) {
	q := NewQueue()
	q.Put(Task{
		ID:   1,
		Name: "Task-1",
	})
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	_, err := q.GetContext(ctx)
	assert.ErrorIs(t, err, context.Canceled)
	assert.Equal(t, 1, len(q.tasks))
}

func TestQueueConcurrentPutAndGet(t *testing.T) {
	var wg sync.WaitGroup
	var consumed [100]atomic.Int64
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	stopTask := Task{ID: -1}
	q := NewQueue()
	wg.Add(4)
	go func() {
		defer wg.Done()
		for i := range 100 {
			q.Put(Task{
				ID:   i,
				Name: fmt.Sprintf("Task-%d", i),
			})
		}
		q.Put(stopTask)
		q.Put(stopTask)
		q.Put(stopTask)
	}()

	for range 3 {
		go func() {
			defer wg.Done()
			for {
				task, err := q.GetContext(ctx)
				if task.ID == -1 {
					return
				}
				if err == nil {
					consumed[int64(task.ID)].Add(1)
				}
			}
		}()
	}
	wg.Wait()
	for i := range 100 {
		assert.Equal(t, int64(1), consumed[int64(i)].Load())
	}
}
