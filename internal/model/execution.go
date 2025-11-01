package model

import "time"

// Execution 执行记录模型
type Execution struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	TaskID    string    `json:"taskId" gorm:"column:task_id;not null;index"`
	TaskName  string    `json:"taskName" gorm:"column:task_name;not null"`
	Success   bool      `json:"success" gorm:"not null;index"`
	StartTime int64     `json:"startTime" gorm:"column:start_time;not null;index"`
	EndTime   int64     `json:"endTime" gorm:"column:end_time;not null"`
	Duration  int64     `json:"duration" gorm:"not null"` // 毫秒
	Error     string    `json:"error,omitempty"`
	Response  string    `json:"response,omitempty"`
	WorkerID  string    `json:"workerId" gorm:"column:worker_id;not null;index"`
	CreatedAt time.Time `json:"createdAt" gorm:"autoCreateTime"`
}

// TableName 指定表名
func (Execution) TableName() string {
	return "executions"
}

// ExecutionStats 执行统计
type ExecutionStats struct {
	TotalExecutions int64   `json:"totalExecutions"`
	SuccessCount    int64   `json:"successCount"`
	FailureCount    int64   `json:"failureCount"`
	AverageDuration float64 `json:"averageDuration"`
}
