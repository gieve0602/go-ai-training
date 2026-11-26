package main

import (
	"fmt"
	"sync"
	"testing"

	"github.com/go-playground/assert"
)

func TestTaskStoreConcurrentCreate(t *testing.T) {
	var wg sync.WaitGroup
	singleIds := make([]int, 101)
	ts := NewTaskStore()
	wg.Add(100)
	for i := 1; i <= 100; i++ {
		go func() {
			defer wg.Done()
			task := ts.Create(Task{
				Name:   fmt.Sprintf("task-%d", i),
				Status: fmt.Sprintf("%v", i%2 == 0),
			})
			singleIds[i] = task.ID
		}()
	}

	wg.Wait()
	tasks := ts.List()
	assert.Equal(t, 100, len(tasks))
	seen := make(map[int]bool)
	for _, i := range singleIds[1:] {
		assert.Equal(t, true, singleIds[i] > 0)
		assert.Equal(t, false, seen[i])
		seen[i] = true
	}
}
