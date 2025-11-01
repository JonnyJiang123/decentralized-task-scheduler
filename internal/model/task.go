package model

import "time"

// TaskType 任务类型
type TaskType string

const (
	TaskTypeOnce     TaskType = "once"     // 一次性任务
	TaskTypeDelayed  TaskType = "delayed"  // 延迟执行任务
	TaskTypePeriodic TaskType = "periodic" // 周期执行任务
	TaskTypeCron     TaskType = "cron"     // Cron 表达式任务
)

// TaskStatus 任务状态
type TaskStatus string

const (
	TaskStatusActive    TaskStatus = "active"    // 激活状态
	TaskStatusPaused    TaskStatus = "paused"    // 暂停状态
	TaskStatusCompleted TaskStatus = "completed" // 已完成状态（一次性任务）
)

// Task 任务模型
type Task struct {
	ID             string            `json:"id" gorm:"primaryKey"`
	Name           string            `json:"name" gorm:"not null"`
	URL            string            `json:"url" gorm:"not null"`
	Type           TaskType          `json:"type" gorm:"not null"`
	CronExpression string            `json:"cronExpression,omitempty" gorm:"column:cron_expression"`
	Interval       int64             `json:"interval,omitempty"`       // 毫秒
	Delay          int64             `json:"delay,omitempty"`          // 毫秒
	Params         map[string]string `json:"params,omitempty" gorm:"serializer:json"`
	Timeout        int64             `json:"timeout" gorm:"default:30000"`       // 毫秒
	RetryCount     int               `json:"retryCount" gorm:"default:3"`        // 重试次数
	RetryInterval  int64             `json:"retryInterval" gorm:"default:1000"`  // 重试间隔（毫秒）
	Description    string            `json:"description,omitempty"`
	Status         TaskStatus        `json:"status" gorm:"default:active"`
	ExecutionCount int64             `json:"executionCount" gorm:"default:0"`
	LastRunAt      *time.Time        `json:"lastRunAt,omitempty" gorm:"column:last_run_at"`
	NextRunAt      *time.Time        `json:"nextRunAt,omitempty" gorm:"column:next_run_at;index"`
	CreatedAt      time.Time         `json:"createdAt" gorm:"autoCreateTime"`
	UpdatedAt      time.Time         `json:"updatedAt" gorm:"autoUpdateTime"`
}

// TableName 指定表名
func (Task) TableName() string {
	return "tasks"
}

// CreateTaskRequest 创建任务请求
type CreateTaskRequest struct {
	Name           string            `json:"name" binding:"required"`
	URL            string            `json:"url" binding:"required"` // 移除url验证，由handler处理
	Type           TaskType          `json:"type" binding:"required,oneof=once delayed periodic cron"`
	CronExpression string            `json:"cronExpression,omitempty"`
	Interval       int64             `json:"interval,omitempty"`
	Delay          int64             `json:"delay,omitempty"`
	Params         map[string]string `json:"params,omitempty"`
	Timeout        int64             `json:"timeout,omitempty"`
	RetryCount     int               `json:"retryCount,omitempty"`
	RetryInterval  int64             `json:"retryInterval,omitempty"`
	Description    string            `json:"description,omitempty"`
}

// UpdateTaskRequest 更新任务请求
type UpdateTaskRequest struct {
	Name           *string            `json:"name,omitempty"`
	URL            *string            `json:"url,omitempty"`
	Type           *TaskType          `json:"type,omitempty"`
	CronExpression *string            `json:"cronExpression,omitempty"`
	Interval       *int64             `json:"interval,omitempty"`
	Delay          *int64             `json:"delay,omitempty"`
	Params         *map[string]string `json:"params,omitempty"`
	Timeout        *int64             `json:"timeout,omitempty"`
	RetryCount     *int               `json:"retryCount,omitempty"`
	RetryInterval  *int64             `json:"retryInterval,omitempty"`
	Description    *string            `json:"description,omitempty"`
	Status         *TaskStatus        `json:"status,omitempty"`
}
