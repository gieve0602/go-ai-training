package main

import (
	"fmt"
	"testing"
)

var (
	globalData [][]byte
	globalByte byte
)

func processA(n int) {
	for i := 0; i < n; i++ {
		data := make([]byte, 1024)
		data[0] = byte(i)
		globalData = append(globalData, data)
	}
}

func processB(n int) {
	data := make([]byte, 1024)

	for i := 0; i < n; i++ {
		data[0] = byte(i)
	}

	globalByte = data[0]
	globalData = append(globalData, data)
}

func main() {
	const n = 1024

	avgA := testing.AllocsPerRun(100, func() {
		globalData = nil
		processA(n)
	})

	avgB := testing.AllocsPerRun(100, func() {
		globalData = nil
		processB(n)
	})

	fmt.Printf("processA allocations: %.2f\n", avgA)
	fmt.Printf("processB allocations: %.2f\n", avgB)
	fmt.Printf("globalByte: %d\n", globalByte)
}
