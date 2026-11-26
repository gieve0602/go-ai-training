package main

import (
	"net/http"
)

type ResponseWriter struct {
	ResponseWriter http.ResponseWriter
	wroteHeader    bool
}

func (resp *ResponseWriter) Header() http.Header {
	return resp.ResponseWriter.Header()
}

func (resp *ResponseWriter) WriteHeader(statusCode int) {
	if resp.wroteHeader {
		return
	}
	resp.wroteHeader = true
	resp.ResponseWriter.WriteHeader(statusCode)
}

func (resp *ResponseWriter) Write(data []byte) (int, error) {
	if !resp.wroteHeader {
		resp.ResponseWriter.WriteHeader(http.StatusOK)
	}
	resp.wroteHeader = true
	return resp.ResponseWriter.Write(data)
}
