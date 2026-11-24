package main

import (
	"sync"
)

type Cache struct {
	data sync.Map
}

func NewCache() *Cache {
	return &Cache{}
}

func (c *Cache) Set(taskID int, value Result) {
	c.data.Store(taskID, value)
}

func (c *Cache) Get(taskID int) (Result, bool) {
	res, loaded := c.data.Load(taskID)
	if !loaded {
		return Result{}, false
	}

	result, ok := res.(Result)
	if !ok {
		return Result{}, false
	}
	return result, true
}

func (c *Cache) Delete(taskID int) {
	c.data.Delete(taskID)
}
