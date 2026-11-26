package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"
)

func main() {
	ctx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM)
	defer stop()
	mux := http.NewServeMux()
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		if _, err := w.Write([]byte("ok")); err != nil {
			log.Printf("Health check error: %v\n", err)
		}
	})

	store := NewTaskStore()
	taskHandler := NewTaskHandler(store)

	mux.Handle("POST /task", LoggingMiddleware(RecoveryMiddleware(http.HandlerFunc(taskHandler.CreateTask))))
	mux.Handle("GET /task/{id}", LoggingMiddleware(RecoveryMiddleware(http.HandlerFunc(taskHandler.GetTask))))
	mux.Handle("GET /task", LoggingMiddleware(RecoveryMiddleware(http.HandlerFunc(taskHandler.ListTasks))))
	mux.Handle("PUT /task/{id}", LoggingMiddleware(RecoveryMiddleware(http.HandlerFunc(taskHandler.UpdateTask))))
	mux.Handle("DELETE /task/{id}", LoggingMiddleware(RecoveryMiddleware(http.HandlerFunc(taskHandler.DeleteTask))))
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
