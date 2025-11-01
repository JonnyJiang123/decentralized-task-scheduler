package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/jonnyjiang/decentralized-task-scheduler/internal/model"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type sqliteTaskRepository struct {
	db          *gorm.DB
	statusCache *TaskStatusCache // 状态缓存
}

func NewSQLiteTaskRepository(db *gorm.DB) TaskRepository {
	// 创建状态缓存：每1秒批量刷盘
	statusCache := NewTaskStatusCache(db, 1*time.Second)
	
	return &sqliteTaskRepository{
		db:          db,
		statusCache: statusCache,
	}
}

// CreateBatch 批量创建任务（性能优化）
func (r *sqliteTaskRepository) CreateBatch(ctx context.Context, tasks []*model.Task) error {
	if len(tasks) == 0 {
		return nil
	}
	
	fmt.Printf("CreateBatch: 准备创建 %d 个任务\n", len(tasks))
	
	// 使用批量插入，每批100条
	batchSize := 100
	if err := r.db.WithContext(ctx).
		Clauses(clause.OnConflict{DoNothing: true}).
		CreateInBatches(tasks, batchSize).Error; err != nil {
		fmt.Printf("CreateBatch: 批量插入失败: %v\n", err)
		return fmt.Errorf("failed to create tasks in batch: %w", err)
	}
	
	fmt.Printf("CreateBatch: 批量插入成功\n")
	
	// 验证插入结果
	var count int64
	r.db.Model(&model.Task{}).Count(&count)
	fmt.Printf("CreateBatch: 当前数据库中任务总数: %d\n", count)
	
	return nil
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
	// 查询所有到期的活跃任务
	// nextRunAt已经在UpdateExecutionInfo中立即同步更新，无需缓存过滤
	if err := r.db.WithContext(ctx).
		Where("status = ?", model.TaskStatusActive).
		Where("next_run_at IS NOT NULL AND next_run_at <= ?", now).
		Order("next_run_at ASC").
		Find(&tasks).Error; err != nil {
		return nil, fmt.Errorf("failed to get active tasks due for execution: %w", err)
	}
	return tasks, nil
}

// Close 关闭资源
func (r *sqliteTaskRepository) Close() error {
	if r.statusCache != nil {
		return r.statusCache.Close()
	}
	return nil
}

func (r *sqliteTaskRepository) UpdateExecutionInfo(ctx context.Context, taskID string, lastRunAt, nextRunAt *time.Time) error {
	// 【XXL-Job设计】完全异步更新，只用于持久化和展示
	// 调度完全基于内存（时间轮），不依赖DB实时状态
	// 
	// 对于一次性任务：
	//   - nextRunAt=nil后不会再被时间轮调度
	//   - DB更新延迟不影响正确性
	// 对于定时任务：
	//   - 执行完后计算新的nextRunAt，直接添加到时间轮
	//   - DB更新延迟不影响下次调度
	
	if r.statusCache != nil {
		r.statusCache.UpdateTaskStatus(taskID, lastRunAt, nextRunAt)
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
