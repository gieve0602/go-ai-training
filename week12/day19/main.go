package main

import (
	"fmt"
	"log"
	"net/http"
	_ "net/http/pprof"
	"runtime"
	"runtime/metrics"
	"time"
)

// 要求：
// 1. 使用 runtime/metrics。
// 2. 使用 metrics.Read()。
// 3. 不使用第三方库。
// 4. 只提交这个函数的实现，不需要提交整个文件。

func printRuntimeMetrics() {
	m := []metrics.Sample{
		{Name: "/sched/goroutines:goroutines"},
		{Name: "/sched/threads/total:threads"},
	}
	metrics.Read(m)
	fmt.Println(" Num goroutines: ", m[0].Value.Uint64())
	fmt.Println(" Num threads: ", m[1].Value.Uint64())
	fmt.Println("GOMAXPROCS: ", runtime.GOMAXPROCS(0))
}

func worker() {
	ch := make(chan int)
	<-ch
}

func main() {
	go func() {
		err := http.ListenAndServe("localhost:6060", nil)
		if err != nil {
			log.Println("pprof server:", err)
		}
	}()
	for range 1000 {
		go worker()
	}

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	after := time.After(600 * time.Second)
outer:
	for {
		select {
		case <-ticker.C:
			fmt.Println("Goroutines:", runtime.NumGoroutine())
		case <-after:
			break outer
		}
	}
}
