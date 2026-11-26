package main

import (
	"log"
	"net/http"
	"time"
)

// 创建包装后的 ResponseWriter。
// 使用 defer + recover() 捕获 panic。
// 捕获 panic 后记录 Method、Path 和错误。
// 如果 Response 尚未提交，返回 HTTP 500。
// 如果 Response 已经提交，不再尝试修改状态码。
// 正常请求不受影响。

func LoggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		log.Printf("Request method: %v, path: %v\n", r.Method, r.URL.Path)
		next.ServeHTTP(w, r)
		log.Printf("Request elapsed: %s\n", time.Since(start))
	})
}

func RecoveryMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		writer := &ResponseWriter{
			ResponseWriter: w,
		}
		defer func() {
			if err := recover(); err != nil {
				log.Printf("Request [%s %s] panic: %v\n", r.Method, r.URL.Path, err)
				if !writer.wroteHeader {
					writer.WriteHeader(http.StatusInternalServerError)
				}
			}
		}()
		next.ServeHTTP(writer, r)
	})
}
