package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
)

type TaskHandler struct {
	store *TaskStore
}

func NewTaskHandler(store *TaskStore) *TaskHandler {
	return &TaskHandler{
		store: store,
	}
}

func (th *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	var task Task
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&task); err != nil {
		writeDecodeError(w, err)
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		if err == nil {
			http.Error(w, "request body must be single json data", http.StatusBadRequest)
			return
		}
		writeDecodeError(w, err)
		return
	}

	if strings.TrimSpace(task.Name) == "" {
		http.Error(w, "request body task.name is empty", http.StatusBadRequest)
		return
	}
	newTask := th.store.Create(task)
	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(newTask); err != nil {
		log.Printf("encode response error: %v\n", err)
	}
}

func (th *TaskHandler) ListTasks(w http.ResponseWriter, r *http.Request) {
	tasks := th.store.List()
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(tasks); err != nil {
		log.Printf("encode response error: %v\n", err)
	}
}

func (th *TaskHandler) GetTask(w http.ResponseWriter, r *http.Request) {
	paramID := r.PathValue("id")
	if strings.TrimSpace(paramID) == "" {
		http.Error(w, "path param cannot be empty", http.StatusBadRequest)
		return
	}
	id, err := strconv.Atoi(paramID)
	if err != nil {
		http.Error(w, "path param error", http.StatusBadRequest)
		return
	}
	task, ok := th.store.Get(id)
	if !ok {
		http.Error(w, "id not exists", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(task); err != nil {
		log.Printf("encode response error: %v\n", err)
	}
}

func (th *TaskHandler) UpdateTask(w http.ResponseWriter, r *http.Request) {
	paramID := r.PathValue("id")
	if strings.TrimSpace(paramID) == "" {
		http.Error(w, "path param cannot be empty", http.StatusBadRequest)
		return
	}
	id, err := strconv.Atoi(paramID)
	if err != nil || id <= 0 {
		http.Error(w, "path param error", http.StatusBadRequest)
		return
	}
	var task Task
	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
	decoder := json.NewDecoder(r.Body)
	if err := decoder.Decode(&task); err != nil {
		writeDecodeError(w, err)
		return
	}

	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		if err == nil {
			http.Error(w, "request body must be single json data", http.StatusBadRequest)
			return
		}
		writeDecodeError(w, err)
		return
	}

	if strings.TrimSpace(task.Name) == "" {
		http.Error(w, "request body task.name is empty", http.StatusBadRequest)
		return
	}
	newTask, ok := th.store.Update(id, task)
	if !ok {
		http.Error(w, "update task failed", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(newTask); err != nil {
		log.Printf("encode response error: %v\n", err)
	}
}

func (th *TaskHandler) DeleteTask(w http.ResponseWriter, r *http.Request) {
	paramID := r.PathValue("id")
	if strings.TrimSpace(paramID) == "" {
		http.Error(w, "path param cannot be empty", http.StatusBadRequest)
		return
	}
	id, err := strconv.Atoi(paramID)
	if err != nil || id <= 0 {
		http.Error(w, "path param error", http.StatusNotFound)
		return
	}

	if ok := th.store.Delete(id); ok {
		w.WriteHeader(http.StatusNoContent)
		return
	}
	w.WriteHeader(http.StatusNotFound)
}
