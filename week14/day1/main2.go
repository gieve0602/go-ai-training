package main

import (
	"fmt"
	"runtime"
	"runtime/metrics"
)

type Node2 struct {
	next    *Node2
	payload []byte
}

var allocationSink byte

func allocationPressure(rounds int) {
	for range rounds {
		head := allocate2(1)
		if head != nil {
			allocationSink ^= head.payload[0]
		}
	}
}

func allocate2(size int) *Node2 {
	var head *Node2
	count := size * 1024

	for range count {
		node := &Node2{
			payload: make([]byte, 1024),
		}
		node.next = head
		head = node
	}
	return head
}

func metric2(names []string) map[string]float64 {
	samples := make([]metrics.Sample, len(names))

	for i, name := range names {
		samples[i].Name = name
	}

	metrics.Read(samples)
	data := make(map[string]float64)
	for _, sample := range samples {
		if sample.Value.Kind() == metrics.KindFloat64 {
			data[sample.Name] = sample.Value.Float64()
		}
		if sample.Value.Kind() == metrics.KindUint64 {
			data[sample.Name] = float64(sample.Value.Uint64())
		}
	}

	return data
}

func printStats(numGc uint32, heapAlloc, sys int64, heapReleased int64, totalCpu float64, runtimeMemory uint64) {
	fmt.Printf("NumGC: %v\n", numGc)
	fmt.Printf("HeapAlloc:  %v\n", heapAlloc)
	fmt.Printf("sys:  %v\n", sys)
	fmt.Printf("HeapReleased:  %v\n", heapReleased)
	fmt.Printf("Total cpu: %v\n", totalCpu)
	fmt.Printf("Runtime memory: %v\n", runtimeMemory)
}

func main() {
	names := []string{
		"/cpu/classes/gc/total:cpu-seconds",
		"/memory/classes/total:bytes",
		"/memory/classes/heap/released:bytes",
	}
	// init allocate
	data1 := allocate2(96)

	stage1_sample_before := metric2(names)
	var stage1_ms_before runtime.MemStats
	runtime.ReadMemStats(&stage1_ms_before)
	allocationPressure(100)
	stage1_sample_after := metric2(names)
	var stage1_ms_after runtime.MemStats
	runtime.ReadMemStats(&stage1_ms_after)
	numGc1 := stage1_ms_after.NumGC - stage1_ms_before.NumGC
	heapAlloc1 := int64(stage1_ms_after.HeapAlloc) - int64(stage1_ms_before.HeapAlloc)
	sys1 := int64(stage1_ms_after.Sys) - int64(stage1_ms_before.Sys)
	heapReleased1 := int64(stage1_ms_after.HeapReleased) - int64(stage1_ms_before.HeapReleased)
	totalCpu1 := stage1_sample_after[names[0]] - stage1_sample_before[names[0]]
	runtimeMemory1 := uint64(stage1_sample_after[names[1]] - stage1_sample_after[names[2]])

	printStats(numGc1, heapAlloc1, sys1, heapReleased1, totalCpu1, runtimeMemory1)
	runtime.KeepAlive(data1)
}
