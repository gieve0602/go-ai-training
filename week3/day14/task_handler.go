package main

import (
	"encoding/json"
	"errors"
	"io"
	"log"
	"net/http"
)

type Task struct {
	ID     int    `json:"id,omitempty"`
	Name   string `json:"name,omitempty"`
	Status string `json:"status,omitempty"`
}

func writeDecodeError(w http.ResponseWriter, err error) {
	if _, ok := errors.AsType[*http.MaxBytesError](err); ok {
		http.Error(w, "request body must less than 1Mib", http.StatusRequestEntityTooLarge)
		return
	}
	http.Error(w, "invalid json data", http.StatusBadRequest)
}

func CreateTaskHandler(w http.ResponseWriter, r *http.Request) {
	var task Task
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&task); err != nil {
		writeDecodeError(w, err)
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		if err == nil {
			http.Error(w, "request body must contain a single json value", http.StatusBadRequest)
			return
		}
		writeDecodeError(w, err)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(task); err != nil {
		log.Printf("encode response error: %v\n", err)
	}
}
