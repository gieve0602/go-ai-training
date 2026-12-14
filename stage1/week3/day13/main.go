package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os/signal"
	"sync/atomic"
	"syscall"
	"time"
)

type TaskHandler struct {
	ID     int
	Name   string
	Status int
}

func (t *TaskHandler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/tasks" {
		http.NotFound(w, r)
		return
	}
	w.WriteHeader(http.StatusOK)
	if _, err := w.Write([]byte("tasks endpoint")); err != nil {
		log.Printf("task endpoint error: %v\n", err)
	}
}

// GET /count：请求计数器加一，返回当前计数。
// 使用 atomic.Int64 保证并发安全。
// 使用 GET /health 返回 ok。
// 使用独立的 http.ServeMux。
// 使用 http.Server，不要使用全局 http.Handle。
// Server 启动时打印监听地址。

type Counter struct {
	count atomic.Int64
}

func (counter *Counter) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	time.Sleep(10 * time.Second)
	counter.count.Add(1)
	w.WriteHeader(http.StatusOK)
	result := fmt.Sprintf("current count: %d", counter.count.Load())
	if _, err := w.Write([]byte(result)); err != nil {
		log.Printf("count request error: %v\n", err)
	}
}

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM)
	defer stop()
	counter := &Counter{}
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte("ok")); err != nil {
			log.Printf("Health check error: %v\n", err)
		}
	})
	mux.Handle("/count", counter)
	server := &http.Server{
		Addr:    ":8080",
		Handler: mux,
	}
	errCh := make(chan error, 1)
	go func() {
		log.Println("server listen on :8080")
		errCh <- server.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		sctx, scancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer scancel()
		err := server.Shutdown(sctx)
		if err != nil {
			log.Printf("graceful shutdown error: %v\n", err)
			if err = server.Close(); err != nil {
				log.Printf("server close error: %v\n", err)
			}
		}
	case err := <-errCh:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Printf("server error: %v\n", err)
		}
	}
}
