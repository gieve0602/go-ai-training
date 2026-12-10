package main

import (
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof"
	"runtime"
	"time"
)

const (
	shortBatchSize = 1000
	longBatchSize  = 100
	objectSize     = 10 * 1024 // 10 KB
)

// 保留长生命周期对象，避免被 GC 回收。
var longLivedObjects [][]byte

func allocateShortLived() {
	for i := 0; i < shortBatchSize; i++ {
		data := make([]byte, objectSize)
		data[0] = byte(i)
	}
}

func allocateLongLived() {
	for i := 0; i < longBatchSize; i++ {
		data := make([]byte, objectSize)
		data[0] = byte(i)
		longLivedObjects = append(longLivedObjects, data)
	}
}

func main() {
	go func() {
		if err := http.ListenAndServe("localhost:6060", nil); err != nil {
			log.Println("pprof server:", err)
		}
	}()

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	after := time.After(600 * time.Second)

	for {
		select {
		case <-ticker.C:
			// 每轮分配短生命周期对象。
			allocateShortLived()

			// 每轮保留长生命周期对象。
			allocateLongLived()

			var m runtime.MemStats
			runtime.ReadMemStats(&m)

			fmt.Printf(
				"HeapAlloc=%d KB, HeapObjects=%d, NumGC=%d, LongLived=%d\n",
				m.HeapAlloc/1024,
				m.HeapObjects,
				m.NumGC,
				len(longLivedObjects),
			)

		case <-after:
			return
		}
	}
}
