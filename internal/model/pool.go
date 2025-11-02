package model

import (
	"sync"
	"time"
)

// TaskPool 任务对象池
var TaskPool = sync.Pool{
	New: func() interface{} {
		return &Task{
			Params: make(map[string]string),
		}
	},
}

// ExecutionPool 执行记录对象池
var ExecutionPool = sync.Pool{
	New: func() interface{} {
		return &Execution{}
	},
}

// AcquireTask 从对象池获取Task对象
func AcquireTask() *Task {
	task := TaskPool.Get().(*Task)
	// 重置对象状态
	resetTask(task)
	return task
}

// ReleaseTask 将Task对象归还到对象池
func ReleaseTask(task *Task) {
	if task != nil {
		// 清理大对象引用，防止内存泄漏
		task.Params = nil
		TaskPool.Put(task)
	}
}

// AcquireExecution 从对象池获取Execution对象
func AcquireExecution() *Execution {
	exec := ExecutionPool.Get().(*Execution)
	// 重置对象状态
	resetExecution(exec)
	return exec
}

// ReleaseExecution 将Execution对象归还到对象池
func ReleaseExecution(exec *Execution) {
	if exec != nil {
		// 清理大字符串，防止内存泄漏
		exec.Error = ""
		exec.Response = ""
		ExecutionPool.Put(exec)
	}
}

// resetTask 重置Task对象到初始状态
func resetTask(task *Task) {
	task.ID = ""
	task.Name = ""
	task.URL = ""
	task.Type = ""
	task.CronExpression = ""
	task.Interval = 0
	task.Delay = 0
	if task.Params == nil {
		task.Params = make(map[string]string)
	} else {
		// 清空map但保留底层数组
		for k := range task.Params {
			delete(task.Params, k)
		}
	}
	task.Timeout = 30000
	task.RetryCount = 3
	task.RetryInterval = 1000
	task.Description = ""
	task.Status = TaskStatusActive
	task.ExecutionCount = 0
	task.LastRunAt = nil
	task.NextRunAt = nil
	task.CreatedAt = time.Time{}
	task.UpdatedAt = time.Time{}
}

// resetExecution 重置Execution对象到初始状态
func resetExecution(exec *Execution) {
	exec.ID = 0
	exec.TaskID = ""
	exec.TaskName = ""
	exec.Success = false
	exec.IsTimeout = false
	exec.StartTime = 0
	exec.EndTime = 0
	exec.Duration = 0
	exec.Error = ""
	exec.Response = ""
	exec.WorkerID = ""
	exec.CreatedAt = time.Time{}
}

// PoolStats 对象池统计信息
type PoolStats struct {
	TaskPoolSize      int `json:"taskPoolSize"`
	ExecutionPoolSize int `json:"executionPoolSize"`
}

// GetPoolStats 获取对象池统计信息（用于监控）
// 注意：sync.Pool不提供直接的大小查询，这里只是示例接口
func GetPoolStats() PoolStats {
	// sync.Pool是动态的，无法准确统计当前大小
	// 这里返回0，实际使用时可以通过其他方式统计
	return PoolStats{
		TaskPoolSize:      0,
		ExecutionPoolSize: 0,
	}
}
