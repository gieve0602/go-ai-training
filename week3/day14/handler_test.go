package main

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestCreateTask(t *testing.T) {
	store := NewTaskStore()
	ts := NewTaskHandler(store)

	reader := strings.NewReader(`{"name": "learn Go","status": "pending"}`)
	req := httptest.NewRequest(http.MethodPost, "/task", reader)
	rec := httptest.NewRecorder()
	ts.CreateTask(rec, req)
	res := rec.Result()

	assert.Equal(t, "application/json", res.Header.Get("Content-Type"))
	assert.Equal(t, http.StatusCreated, res.StatusCode)
	var task Task
	err := json.NewDecoder(res.Body).Decode(&task)
	assert.NoError(t, err)
	assert.Equal(t, 1, task.ID)
	assert.Equal(t, "learn Go", task.Name)
	err = res.Body.Close()
	assert.NoError(t, err)

	storedTask, ok := store.Get(task.ID)
	assert.True(t, ok)
	assert.Equal(t, task, storedTask)
}

func TestCreateTaskEmptyName(t *testing.T) {
	store := NewTaskStore()
	ts := NewTaskHandler(store)

	reader := strings.NewReader(`{"name": "","status": "pending"}`)
	req := httptest.NewRequest(http.MethodPost, "/task", reader)
	rec := httptest.NewRecorder()
	ts.CreateTask(rec, req)
	res := rec.Result()
	assert.Equal(t, http.StatusBadRequest, res.StatusCode)

	assert.Empty(t, store.List())

	err := res.Body.Close()
	assert.NoError(t, err)
}

func TestCreateTaskInvalidJSON(t *testing.T) {
	store := NewTaskStore()
	ts := NewTaskHandler(store)

	reader := strings.NewReader(`{"name": ,"status": "pending"}`)
	req := httptest.NewRequest(http.MethodPost, "/task", reader)
	rec := httptest.NewRecorder()
	ts.CreateTask(rec, req)
	res := rec.Result()
	assert.Equal(t, http.StatusBadRequest, res.StatusCode)

	assert.Empty(t, store.List())

	err := res.Body.Close()
	assert.NoError(t, err)
}

func TestCreateTaskBodyTooLarge(t *testing.T) {
	store := NewTaskStore()
	ts := NewTaskHandler(store)

	name := strings.Repeat("a", 1<<20)
	reader := strings.NewReader(`{"name": "` + name + `","status": "pending"}`)
	req := httptest.NewRequest(http.MethodPost, "/task", reader)
	rec := httptest.NewRecorder()
	ts.CreateTask(rec, req)
	res := rec.Result()
	assert.Equal(t, http.StatusRequestEntityTooLarge, res.StatusCode)

	assert.Empty(t, store.List())

	err := res.Body.Close()
	assert.NoError(t, err)
}

func TestCreateTaskMultipleJSONValues(t *testing.T) {
	store := NewTaskStore()
	ts := NewTaskHandler(store)

	data := `{"name":"learn Go","status":"pending"} {"name":"learn Rust"}`
	reader := strings.NewReader(data)
	req := httptest.NewRequest(http.MethodPost, "/task", reader)
	rec := httptest.NewRecorder()
	ts.CreateTask(rec, req)
	res := rec.Result()
	assert.Equal(t, http.StatusBadRequest, res.StatusCode)

	assert.Empty(t, store.List())

	err := res.Body.Close()
	assert.NoError(t, err)
}

func TestListTasks(t *testing.T) {
	store := NewTaskStore()
	ts := NewTaskHandler(store)

	req := httptest.NewRequest(http.MethodGet, "/task/list", nil)
	rec := httptest.NewRecorder()
	ts.ListTasks(rec, req)
	res := rec.Result()
	assert.Equal(t, http.StatusOK, res.StatusCode)

	assert.Empty(t, store.List())

	err := res.Body.Close()
	assert.NoError(t, err)
}

func TestListTasksEmpty(t *testing.T) {
	store := NewTaskStore()
	ts := NewTaskHandler(store)

	req := httptest.NewRequest(http.MethodGet, "/task/list", nil)
	rec := httptest.NewRecorder()
	ts.ListTasks(rec, req)
	res := rec.Result()
	assert.Equal(t, http.StatusOK, res.StatusCode)
	assert.Equal(t, "application/json", res.Header.Get("Content-Type"))

	var tasks []Task
	err := json.NewDecoder(res.Body).Decode(&tasks)
	assert.NoError(t, err)
	assert.Equal(t, 0, len(tasks))

	err = res.Body.Close()
	assert.NoError(t, err)
}

func TestGetTask(t *testing.T) {
	store := NewTaskStore()
	ts := NewTaskHandler(store)
	oldTask := Task{
		Name:   "task-1",
		Status: "finish",
	}
	oldTask = store.Create(oldTask)

	req := httptest.NewRequest(http.MethodGet, "/task", nil)
	req.SetPathValue("id", strconv.Itoa(oldTask.ID))
	rec := httptest.NewRecorder()
	ts.GetTask(rec, req)
	res := rec.Result()
	assert.Equal(t, http.StatusOK, res.StatusCode)
	assert.Equal(t, "application/json", res.Header.Get("Content-Type"))

	var task Task
	err := json.NewDecoder(res.Body).Decode(&task)
	assert.NoError(t, err)
	assert.Equal(t, oldTask, task)

	err = res.Body.Close()
	assert.NoError(t, err)
}

func TestGetTaskNotFound(t *testing.T) {
	store := NewTaskStore()
	ts := NewTaskHandler(store)
	req := httptest.NewRequest(http.MethodGet, "/task", nil)
	req.SetPathValue("id", "999")
	rec := httptest.NewRecorder()
	ts.GetTask(rec, req)
	res := rec.Result()
	assert.Equal(t, http.StatusNotFound, res.StatusCode)

	tasks := store.List()
	assert.Equal(t, 0, len(tasks))

	err := res.Body.Close()
	assert.NoError(t, err)
}

func TestGetTaskInvalidID(t *testing.T) {
	store := NewTaskStore()
	ts := NewTaskHandler(store)
	req := httptest.NewRequest(http.MethodGet, "/task", nil)
	req.SetPathValue("id", "abc")
	rec := httptest.NewRecorder()
	ts.GetTask(rec, req)
	res := rec.Result()
	assert.Equal(t, http.StatusBadRequest, res.StatusCode)

	tasks := store.List()
	assert.Equal(t, 0, len(tasks))

	err := res.Body.Close()
	assert.NoError(t, err)
}

func TestUpdateTaskPathIDOverridesBodyID(t *testing.T) {
	store := NewTaskStore()
	ts := NewTaskHandler(store)
	task1 := store.Create(Task{Name: "task-1", Status: "finish"})
	task2 := store.Create(Task{Name: "task-2", Status: "pending"})
	data := `{"id":2,"name":"task-2","status":"pending"}`
	req := httptest.NewRequest(http.MethodPut, "/tasks/1", strings.NewReader(data))
	req.SetPathValue("id", strconv.Itoa(task1.ID))
	rec := httptest.NewRecorder()
	ts.UpdateTask(rec, req)
	res := rec.Result()
	assert.Equal(t, http.StatusOK, res.StatusCode)
	var newTask1 Task
	err := json.NewDecoder(res.Body).Decode(&newTask1)
	assert.NoError(t, err)
	assert.Equal(t, task2.Name, newTask1.Name)
	assert.Equal(t, task2.Status, newTask1.Status)

	oldTask2, ok2 := store.Get(task2.ID)
	assert.Equal(t, true, ok2)
	assert.Equal(t, task2, oldTask2)

	err = res.Body.Close()
	assert.NoError(t, err)
}

func TestUpdateTaskNotFound(t *testing.T) {
	store := NewTaskStore()
	ts := NewTaskHandler(store)
	data := `{"id":999 ,"name":"task-999","status":"pending"}`
	req := httptest.NewRequest(http.MethodPut, "/tasks", strings.NewReader(data))
	req.SetPathValue("id", "999")
	rec := httptest.NewRecorder()
	ts.UpdateTask(rec, req)
	res := rec.Result()
	assert.Equal(t, http.StatusNotFound, res.StatusCode)
	tasks := store.List()
	assert.Equal(t, 0, len(tasks))

	err := res.Body.Close()
	assert.NoError(t, err)
}

// 请先只提交 TestDeleteTask，验证以下行为：
// 1. 创建一个 Task。
// 2. 构造 DELETE 请求，并设置路径参数。
// 3. 调用 DeleteTask。
// 4. 响应状态码为 204 No Content。
// 5. 响应 Body 为空。
// 6. 通过 store.Get() 确认 Task 已不存在。

func TestDeleteTask(t *testing.T) {
	store := NewTaskStore()
	ts := NewTaskHandler(store)
	task1 := store.Create(Task{Name: "task-1", Status: "finish"})
	_ = store.Create(Task{Name: "task-2", Status: "pending"})
	req := httptest.NewRequest(http.MethodDelete, "/tasks", nil)
	req.SetPathValue("id", strconv.Itoa(task1.ID))
	rec := httptest.NewRecorder()
	ts.DeleteTask(rec, req)
	res := rec.Result()
	assert.Equal(t, http.StatusNoContent, res.StatusCode)
	body, err := io.ReadAll(res.Body)
	assert.NoError(t, err)
	assert.Empty(t, body)
	_, ok := store.Get(task1.ID)
	assert.Equal(t, false, ok)

	err = res.Body.Close()
	assert.NoError(t, err)
}
