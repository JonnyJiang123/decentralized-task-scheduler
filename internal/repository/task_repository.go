package repository

import (
	"context"
	"time"

	"github.com/jonnyjiang/decentralized-task-scheduler/internal/model"
)

// TaskRepository 任务存储接口
type TaskRepository interface {
	Create(ctx context.Context, task *model.Task) error
	CreateBatch(ctx context.Context, tasks []*model.Task) error // 批量创建
	GetByID(ctx context.Context, id string) (*model.Task, error)
	Update(ctx context.Context, task *model.Task) error
	Delete(ctx context.Context, id string) error
	List(ctx context.Context, offset, limit int) ([]*model.Task, error)
	Count(ctx context.Context) (int64, error)
	GetActiveTasksDueForExecution(ctx context.Context, now time.Time) ([]*model.Task, error)
	UpdateExecutionInfo(ctx context.Context, taskID string, lastRunAt, nextRunAt *time.Time) error
	IncrementExecutionCount(ctx context.Context, taskID string) error
	UpdateStatus(ctx context.Context, taskID string, status model.TaskStatus) error
	GetByType(ctx context.Context, taskType model.TaskType) ([]*model.Task, error)
	GetByStatus(ctx context.Context, status model.TaskStatus) ([]*model.Task, error)
	Close() error // 关闭资源（如缓存）
}