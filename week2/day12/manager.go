package main

import (
	"context"
	"errors"
	"fmt"
	"math"
	"sync"
	"sync/atomic"

	"golang.org/x/sync/errgroup"
)

var StopSentinel = Task{ID: math.MaxInt, Sentinel: true}

var (
	ErrTaskManagerNil           = errors.New("task manager cannot be nil")
	ErrInvalidTaskID            = errors.New("task id must be greater than zero")
	ErrInvalidManagerStatus     = errors.New("task manager status invalid")
	ErrWorkerExitedUnexpectedly = errors.New("worker exited unexpectedly")
	ErrNotLocked                = errors.New("current not locked")
	ErrTaskFailed               = errors.New("task running failed")
)

type ManagerStatus int

const (
	ManagerInit ManagerStatus = iota
	ManagerRunning
	ManagerDraining
	ManagerTerminated
	ManagerFailed
)

type ManagerRun struct {
	group    *errgroup.Group
	ctx      context.Context
	cancel   context.CancelFunc
	inflight map[int]*Task

	shutdownDone chan struct{}
	shutdownOnce sync.Once
	err          error
}

type TaskManager struct {
	configManager *ConfigManager
	cache         *Cache
	queue         *Queue
	workerCount   int
	managerStatus ManagerStatus
	mu            sync.Mutex
	managerRun    *ManagerRun
	attempts      atomic.Int64
}

func NewTaskManager() *TaskManager {
	return &TaskManager{
		configManager: NewConfigManager(),
		cache:         NewCache(),
		queue:         NewQueue(),
	}
}

func (tm *TaskManager) Submit(task Task) error {
	if tm == nil {
		return ErrTaskManagerNil
	}
	if task.ID <= 0 {
		return ErrInvalidTaskID
	}

	tm.mu.Lock()
	status := tm.managerStatus
	tm.mu.Unlock()
	if status != ManagerRunning {
		return ErrInvalidManagerStatus
	}
	tm.queue.Put(task)
	return nil
}

func (tm *TaskManager) Worker(ctx context.Context, run *ManagerRun) error {
	for {
		task, err := tm.acqureTask(ctx, run)
		if err != nil {
			return err
		}
		if task.Sentinel {
			return nil
		}
		if task.ID == 1 && tm.attempts.Add(1) == 1 {
			return ErrTaskFailed
		}
		result := Result{
			TaskID: task.ID,
			Output: fmt.Sprintf("Task-%d completed", task.ID),
		}
		tm.mu.Lock()
		tm.cache.Set(task.ID, result)
		delete(run.inflight, task.ID)
		tm.mu.Unlock()
		fmt.Printf("Worker: task-%d completed\n", task.ID)
	}
}

func (tm *TaskManager) Monitor(run *ManagerRun) {
	err := run.group.Wait()
	tm.mu.Lock()
	tm.queue.cond.L.Lock()
	for _, task := range run.inflight {
		tm.queue.tasks = append(tm.queue.tasks, *task)
	}
	clear(tm.managerRun.inflight)
	tm.queue.cond.Broadcast()
	tm.queue.cond.L.Unlock()
	if err != nil {
		tm.managerStatus = ManagerFailed
	}
	if err == nil && tm.managerStatus == ManagerRunning {
		tm.managerStatus = ManagerFailed
	}
	if err == nil && tm.managerStatus == ManagerDraining {
		tm.managerStatus = ManagerTerminated
	}
	run.err = err
	close(run.shutdownDone)
	cancel := run.cancel
	tm.mu.Unlock()
	cancel()
}

func (tm *TaskManager) startRunLocked(ctx context.Context) error {
	config, err := tm.configManager.GetConfig()
	if err != nil {
		return err
	}
	workerCtx, cancel := context.WithCancel(ctx)
	group, currCtx := errgroup.WithContext(workerCtx)

	run := &ManagerRun{
		group:        group,
		ctx:          currCtx,
		cancel:       cancel,
		inflight:     make(map[int]*Task),
		shutdownDone: make(chan struct{}),
	}
	tm.workerCount = config.WorkerCount
	tm.managerRun = run
	tm.managerStatus = ManagerRunning

	for range tm.workerCount {
		run.group.Go(func() error {
			return tm.Worker(currCtx, run)
		})
	}

	go tm.Monitor(run)
	return nil
}

func (tm *TaskManager) Start(ctx context.Context) error {
	if tm == nil {
		return ErrReceiverNil
	}
	if ctx == nil {
		return ErrContextNil
	}
	tm.mu.Lock()
	defer tm.mu.Unlock()
	if tm.managerStatus != ManagerInit {
		return ErrInvalidManagerStatus
	}
	return tm.startRunLocked(ctx)
}

func (tm *TaskManager) Shutdown(ctx context.Context) error {
	if tm == nil {
		return ErrReceiverNil
	}
	if ctx == nil {
		return ErrContextNil
	}

	tm.mu.Lock()
	run := tm.managerRun
	switch tm.managerStatus {
	case ManagerInit:
		tm.mu.Unlock()
		return ErrInvalidManagerStatus
	case ManagerTerminated:
		tm.mu.Unlock()
		return nil
	case ManagerFailed:
		tm.mu.Unlock()
		return run.err
	case ManagerRunning:
		tm.managerStatus = ManagerDraining
		run.shutdownOnce.Do(func() {
			for range tm.workerCount {
				tm.queue.Put(StopSentinel)
			}
		})
	case ManagerDraining:
	}
	tm.mu.Unlock()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-run.shutdownDone:
		return run.err
	}
}

func (tm *TaskManager) Restart(ctx context.Context) error {
	if tm == nil {
		return ErrReceiverNil
	}
	if ctx == nil {
		return ErrContextNil
	}

	tm.mu.Lock()
	defer tm.mu.Unlock()

	if tm.managerStatus != ManagerFailed {
		return ErrInvalidManagerStatus
	}

	tm.queue.RemoveSentinels(StopSentinel)
	return tm.startRunLocked(ctx)
}

func (tm *TaskManager) acqureTask(ctx context.Context, run *ManagerRun) (Task, error) {
	stop := context.AfterFunc(ctx, func() {
		tm.queue.cond.L.Lock()
		tm.queue.cond.Broadcast()
		tm.queue.cond.L.Unlock()
	})
	defer stop()

	for {
		tm.mu.Lock()
		tm.queue.cond.L.Lock()
		if err := ctx.Err(); err != nil {
			tm.mu.Unlock()
			tm.queue.cond.L.Unlock()
			return Task{}, err
		}
		if len(tm.queue.tasks) == 0 {
			tm.mu.Unlock()
			tm.queue.cond.Wait()
			tm.queue.cond.L.Unlock()
			continue
		}
		task := tm.queue.tasks[0]
		tm.queue.tasks = tm.queue.tasks[1:]
		if task != StopSentinel {
			run.inflight[task.ID] = &task
		}
		tm.mu.Unlock()
		tm.queue.cond.L.Unlock()
		return task, nil
	}
}
