package repository

import (
	"context"
	"time"

	"github.com/jonnyjiang/decentralized-task-scheduler/internal/model"
)

// ExecutionRepository 执行日志存储接口
type ExecutionRepository interface {
	Create(ctx context.Context, execution *model.Execution) error
	GetByID(ctx context.Context, id string) (*model.Execution, error)
	List(ctx context.Context, offset, limit int) ([]*model.Execution, error)
	GetByTaskID(ctx context.Context, taskID string, offset, limit int) ([]*model.Execution, error)
	Count(ctx context.Context) (int64, error)
	CountByTaskID(ctx context.Context, taskID string) (int64, error)
	GetStats(ctx context.Context, startTime, endTime time.Time) (*model.ExecutionStats, error)
	GetByTimeRange(ctx context.Context, startTime, endTime time.Time, offset, limit int) ([]*model.Execution, error)
	GetLatestByTaskID(ctx context.Context, taskID string, limit int) ([]*model.Execution, error)
	DeleteOldRecords(ctx context.Context, before time.Time) (int64, error)
	GetSuccessRate(ctx context.Context, taskID string) (float64, error)
	GetTrendStats(ctx context.Context, taskID string) (*model.TrendStats, error)
}