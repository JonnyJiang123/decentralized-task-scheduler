package model

import "time"

// Execution 执行记录模型
type Execution struct {
	ID        uint      `json:"id" gorm:"primaryKey"`
	TaskID    string    `json:"taskId" gorm:"column:task_id;not null;index"`
	TaskName  string    `json:"taskName" gorm:"column:task_name;not null"`
	Success   bool      `json:"success" gorm:"not null;index"`
	IsTimeout bool      `json:"isTimeout" gorm:"column:is_timeout;not null;default:false;index"` // 是否超时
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
	TimeoutCount    int64   `json:"timeoutCount"`
	AverageDuration float64 `json:"averageDuration"`
}

// TrendStats 趋势统计（DOD/WOW）
type TrendStats struct {
	Today      PeriodStats `json:"today"`
	Yesterday  PeriodStats `json:"yesterday"`
	LastWeek   PeriodStats `json:"lastWeek"`
	DOD        ChangeStats `json:"dod"` // Day Over Day
	WOW        ChangeStats `json:"wow"` // Week Over Week
}

// PeriodStats 周期统计
type PeriodStats struct {
	TotalExecutions int64   `json:"totalExecutions"`
	SuccessCount    int64   `json:"successCount"`
	FailureCount    int64   `json:"failureCount"`
	TimeoutCount    int64   `json:"timeoutCount"`
	SuccessRate     float64 `json:"successRate"`
}

// ChangeStats 变化统计
type ChangeStats struct {
	TotalChange    int64   `json:"totalChange"`
	TotalPercent   float64 `json:"totalPercent"`
	SuccessChange  int64   `json:"successChange"`
	SuccessPercent float64 `json:"successPercent"`
	FailureChange  int64   `json:"failureChange"`
	FailurePercent float64 `json:"failurePercent"`
	TimeoutChange  int64   `json:"timeoutChange"`
	TimeoutPercent float64 `json:"timeoutPercent"`
}
