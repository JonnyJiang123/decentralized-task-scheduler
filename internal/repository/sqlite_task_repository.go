package repository

import (
"context"
"fmt"
"time"

"github.com/jonnyjiang/decentralized-task-scheduler/internal/model"
"gorm.io/gorm"
)

type sqliteTaskRepository struct {
db *gorm.DB
}

func NewSQLiteTaskRepository(db *gorm.DB) TaskRepository {
return &sqliteTaskRepository{db: db}
}

func (r *sqliteTaskRepository) Create(ctx context.Context, task *model.Task) error {
if err := r.db.WithContext(ctx).Create(task).Error; err != nil {
return fmt.Errorf("failed to create task: %w", err)
}
return nil
}

func (r *sqliteTaskRepository) GetByID(ctx context.Context, id string) (*model.Task, error) {
var task model.Task
if err := r.db.WithContext(ctx).Where("id = ?", id).First(&task).Error; err != nil {
if err == gorm.ErrRecordNotFound {
return nil, nil
}
return nil, fmt.Errorf("failed to get task: %w", err)
}
return &task, nil
}

func (r *sqliteTaskRepository) Update(ctx context.Context, task *model.Task) error {
if err := r.db.WithContext(ctx).Save(task).Error; err != nil {
return fmt.Errorf("failed to update task: %w", err)
}
return nil
}

func (r *sqliteTaskRepository) Delete(ctx context.Context, id string) error {
if err := r.db.WithContext(ctx).Where("id = ?", id).Delete(&model.Task{}).Error; err != nil {
return fmt.Errorf("failed to delete task: %w", err)
}
return nil
}

func (r *sqliteTaskRepository) List(ctx context.Context, offset, limit int) ([]*model.Task, error) {
var tasks []*model.Task
query := r.db.WithContext(ctx).Order("created_at DESC")

if limit > 0 {
query = query.Limit(limit)
}
if offset > 0 {
query = query.Offset(offset)
}

if err := query.Find(&tasks).Error; err != nil {
return nil, fmt.Errorf("failed to list tasks: %w", err)
}
return tasks, nil
}

func (r *sqliteTaskRepository) Count(ctx context.Context) (int64, error) {
var count int64
if err := r.db.WithContext(ctx).Model(&model.Task{}).Count(&count).Error; err != nil {
return 0, fmt.Errorf("failed to count tasks: %w", err)
}
return count, nil
}

func (r *sqliteTaskRepository) GetActiveTasksDueForExecution(ctx context.Context, now time.Time) ([]*model.Task, error) {
var tasks []*model.Task
if err := r.db.WithContext(ctx).
Where("status = ?", model.TaskStatusActive).
Where("next_run_at IS NOT NULL AND next_run_at <= ?", now).
Find(&tasks).Error; err != nil {
return nil, fmt.Errorf("failed to get active tasks due for execution: %w", err)
}
return tasks, nil
}

func (r *sqliteTaskRepository) UpdateExecutionInfo(ctx context.Context, taskID string, lastRunAt, nextRunAt *time.Time) error {
updates := map[string]interface{}{
"last_run_at": lastRunAt,
"next_run_at": nextRunAt,
}

if err := r.db.WithContext(ctx).
Model(&model.Task{}).
Where("id = ?", taskID).
Updates(updates).Error; err != nil {
return fmt.Errorf("failed to update execution info: %w", err)
}
return nil
}

func (r *sqliteTaskRepository) IncrementExecutionCount(ctx context.Context, taskID string) error {
if err := r.db.WithContext(ctx).
Model(&model.Task{}).
Where("id = ?", taskID).
UpdateColumn("execution_count", gorm.Expr("execution_count + 1")).Error; err != nil {
return fmt.Errorf("failed to increment execution count: %w", err)
}
return nil
}

func (r *sqliteTaskRepository) UpdateStatus(ctx context.Context, taskID string, status model.TaskStatus) error {
if err := r.db.WithContext(ctx).
Model(&model.Task{}).
Where("id = ?", taskID).
Update("status", status).Error; err != nil {
return fmt.Errorf("failed to update status: %w", err)
}
return nil
}

func (r *sqliteTaskRepository) GetByType(ctx context.Context, taskType model.TaskType) ([]*model.Task, error) {
var tasks []*model.Task
if err := r.db.WithContext(ctx).
Where("type = ?", taskType).
Order("created_at DESC").
Find(&tasks).Error; err != nil {
return nil, fmt.Errorf("failed to get tasks by type: %w", err)
}
return tasks, nil
}

func (r *sqliteTaskRepository) GetByStatus(ctx context.Context, status model.TaskStatus) ([]*model.Task, error) {
var tasks []*model.Task
if err := r.db.WithContext(ctx).
Where("status = ?", status).
Order("created_at DESC").
Find(&tasks).Error; err != nil {
return nil, fmt.Errorf("failed to get tasks by status: %w", err)
}
return tasks, nil
}
