package main

import (
	"fmt"
	"runtime"
	"runtime/metrics"
	"time"
)

type Node struct {
	next    *Node
	payload [64]byte
}

func allocate() {
	descs := metrics.All()
	for _, desc := range descs {
		fmt.Println(desc)
	}
	var head *Node

	for i := 0; i < 500000; i++ {
		node := &Node{
			payload: [64]byte{byte(i)},
		}
		node.next = head
		head = node
	}
	fmt.Println("allocated nodes:", 500000)
	runtime.KeepAlive(head)
}

func metric(names []string) map[string]float64 {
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
	}

	return data
}

func main() {
	names := []string{
		"/cpu/classes/gc/mark/assist:cpu-seconds",
		"/cpu/classes/gc/mark/dedicated:cpu-seconds",
		"/cpu/classes/gc/mark/idle:cpu-seconds",
		"/gc/limiter/last-enabled:gc-cycle",
	}
	samples1 := metric(names)

	var before, after runtime.MemStats

	runtime.ReadMemStats(&before)
	// 显式触发 GC
	runtime.GC()

	// 确保 data 在 GC 完成前保持可达
	allocate()
	runtime.ReadMemStats(&after)

	fmt.Printf("GC count delta: %d\n", after.NumGC-before.NumGC)
	fmt.Printf("GC pause delta: %d ns\n",
		after.PauseTotalNs-before.PauseTotalNs)
	time.Sleep(10 * time.Second)
	samples2 := metric(names)
	for _, name := range names {
		fmt.Printf("%s = %.6f\n", name, samples2[name]-samples1[name])
	}
}
