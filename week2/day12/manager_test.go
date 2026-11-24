package main

import (
	"context"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
)

//TestTaskManagerRestartRecovery
//
//测试要求：
//1. 创建 TaskManager。
//2. 启动 Manager。
//3. 提交 3 个任务。
//4. 让 Task-1 第一次执行时失败。
//5. 等待 Manager 进入 ManagerFailed。
//6. 验证失败后 In-flight 已清空，未完成任务已恢复到 Queue。
//7. 调用 Restart。
//8. 验证三个任务最终都出现在 Cache 中。

func TestTaskManagerRestartRecovery(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	tm := NewTaskManager()
	err := tm.Start(ctx)
	firstRun := tm.managerRun
	assert.NoError(t, err)
	for i := 1; i <= 3; i++ {
		err = tm.Submit(Task{
			ID:   i,
			Name: fmt.Sprintf("Task-%d", i),
		})
		assert.NoError(t, err)
	}
	<-firstRun.shutdownDone
	assert.ErrorIs(t, tm.managerRun.err, ErrTaskFailed)
	err = tm.Restart(ctx)
	assert.NoError(t, err)
	tm.Shutdown(ctx)
	for i := 1; i <= 3; i++ {
		data, loaded := tm.cache.Get(i)
		assert.Equal(t, i, data.TaskID)
		assert.Equal(t, true, loaded)
	}
}
