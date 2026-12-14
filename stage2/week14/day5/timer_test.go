package main

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

func TestCaculateSlot(t *testing.T) {
	slot, err := calculateSlot(0, 60, 1*time.Second, 500*time.Millisecond)
	assert.NoError(t, err)
	assert.Equal(t, slot, int64(1))
	slot, err = calculateSlot(0, 60, 1*time.Second, 1*time.Second)
	assert.NoError(t, err)
	assert.Equal(t, slot, int64(1))
	slot, err = calculateSlot(0, 60, 1*time.Second, 60*time.Second)
	assert.NoError(t, err)
	assert.Equal(t, slot, int64(0))
	slot, err = calculateSlot(0, 60, 1*time.Second, 70*time.Second)
	assert.NoError(t, err)
	assert.Equal(t, slot, int64(10))
	slot, err = calculateSlot(50, 60, 1*time.Second, 20*time.Second)
	assert.NoError(t, err)
	assert.Equal(t, slot, int64(10))
	slot, err = calculateSlot(59, 60, 1*time.Second, 1*time.Second)
	assert.NoError(t, err)
	assert.Equal(t, slot, int64(0))
	slot, err = calculateSlot(59, 60, 1*time.Second, 2*time.Second)
	assert.NoError(t, err)
	assert.Equal(t, slot, int64(1))
}
