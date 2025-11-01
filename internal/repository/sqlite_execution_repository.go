package repository

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/jonnyjiang/decentralized-task-scheduler/internal/model"
	"gorm.io/gorm"
)

// SQLiteExecutionRepository implements ExecutionRepository for SQLite
type SQLiteExecutionRepository struct {
	db *gorm.DB
}

// NewSQLiteExecutionRepository creates a new SQLite execution repository
func NewSQLiteExecutionRepository(db *gorm.DB) ExecutionRepository {
	return &SQLiteExecutionRepository{db: db}
}

// Create creates a new execution record
func (r *SQLiteExecutionRepository) Create(ctx context.Context, execution *model.Execution) error {
	if err := r.db.WithContext(ctx).Create(execution).Error; err != nil {
		return fmt.Errorf("failed to create execution: %w", err)
	}
	return nil
}

// GetByID retrieves an execution by ID
func (r *SQLiteExecutionRepository) GetByID(ctx context.Context, id string) (*model.Execution, error) {
	var execution model.Execution
	if err := r.db.WithContext(ctx).Where("task_id = ?", id).First(&execution).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to get execution: %w", err)
	}
	return &execution, nil
}

// List retrieves executions with pagination
func (r *SQLiteExecutionRepository) List(ctx context.Context, offset, limit int) ([]*model.Execution, error) {
	var executions []*model.Execution
	query := r.db.WithContext(ctx).Order("id DESC")
	
	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset > 0 {
		query = query.Offset(offset)
	}
	
	if err := query.Find(&executions).Error; err != nil {
		return nil, fmt.Errorf("failed to list executions: %w", err)
	}
	return executions, nil
}

// GetByTaskID retrieves executions for a specific task
func (r *SQLiteExecutionRepository) GetByTaskID(ctx context.Context, taskID string, offset, limit int) ([]*model.Execution, error) {
	var executions []*model.Execution
	query := r.db.WithContext(ctx).Where("task_id = ?", taskID).Order("id DESC")
	
	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset > 0 {
		query = query.Offset(offset)
	}
	
	if err := query.Find(&executions).Error; err != nil {
		return nil, fmt.Errorf("failed to get executions by task ID: %w", err)
	}
	return executions, nil
}

// Count returns the total number of executions
func (r *SQLiteExecutionRepository) Count(ctx context.Context) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.Execution{}).Count(&count).Error; err != nil {
		return 0, fmt.Errorf("failed to count executions: %w", err)
	}
	return count, nil
}

// CountByTaskID returns the number of executions for a specific task
func (r *SQLiteExecutionRepository) CountByTaskID(ctx context.Context, taskID string) (int64, error) {
	var count int64
	if err := r.db.WithContext(ctx).Model(&model.Execution{}).Where("task_id = ?", taskID).Count(&count).Error; err != nil {
		return 0, fmt.Errorf("failed to count executions by task ID: %w", err)
	}
	return count, nil
}

// GetStats retrieves execution statistics
func (r *SQLiteExecutionRepository) GetStats(ctx context.Context, startTime, endTime time.Time) (*model.ExecutionStats, error) {
	var stats model.ExecutionStats
	
	query := r.db.WithContext(ctx).Model(&model.Execution{}).
		Where("start_time >= ? AND start_time <= ?", startTime.Unix()*1000, endTime.Unix()*1000)
	
	// Get total count
	if err := query.Count(&stats.TotalExecutions).Error; err != nil {
		return nil, fmt.Errorf("failed to get total executions: %w", err)
	}
	
	// Get success count
	if err := query.Where("success = ?", true).Count(&stats.SuccessCount).Error; err != nil {
		return nil, fmt.Errorf("failed to get success count: %w", err)
	}
	
	// Get failed count
	stats.FailureCount = stats.TotalExecutions - stats.SuccessCount
	
	// Get average duration
	var avgDuration sql.NullFloat64
	if err := query.Select("AVG(duration)").Scan(&avgDuration).Error; err != nil {
		return nil, fmt.Errorf("failed to get average duration: %w", err)
	}
	if avgDuration.Valid {
		stats.AverageDuration = avgDuration.Float64
	}
	
	return &stats, nil
}

// GetByTimeRange retrieves executions within a time range
func (r *SQLiteExecutionRepository) GetByTimeRange(ctx context.Context, startTime, endTime time.Time, offset, limit int) ([]*model.Execution, error) {
	var executions []*model.Execution
	query := r.db.WithContext(ctx).
		Where("start_time >= ? AND start_time <= ?", startTime.Unix()*1000, endTime.Unix()*1000).
		Order("id DESC")
	
	if limit > 0 {
		query = query.Limit(limit)
	}
	if offset > 0 {
		query = query.Offset(offset)
	}
	
	if err := query.Find(&executions).Error; err != nil {
		return nil, fmt.Errorf("failed to get executions by time range: %w", err)
	}
	return executions, nil
}

// GetLatestByTaskID retrieves the latest execution for a task
func (r *SQLiteExecutionRepository) GetLatestByTaskID(ctx context.Context, taskID string, limit int) ([]*model.Execution, error) {
	var executions []*model.Execution
	query := r.db.WithContext(ctx).Where("task_id = ?", taskID).Order("id DESC")
	
	if limit > 0 {
		query = query.Limit(limit)
	}
	
	if err := query.Find(&executions).Error; err != nil {
		return nil, fmt.Errorf("failed to get latest execution: %w", err)
	}
	return executions, nil
}

// DeleteOldRecords deletes execution records older than the specified time
func (r *SQLiteExecutionRepository) DeleteOldRecords(ctx context.Context, before time.Time) (int64, error) {
	result := r.db.WithContext(ctx).Where("start_time < ?", before).Delete(&model.Execution{})
	if result.Error != nil {
		return 0, fmt.Errorf("failed to delete old records: %w", result.Error)
	}
	return result.RowsAffected, nil
}

// GetSuccessRate calculates the success rate for a task
func (r *SQLiteExecutionRepository) GetSuccessRate(ctx context.Context, taskID string) (float64, error) {
	var total int64
	if err := r.db.WithContext(ctx).Model(&model.Execution{}).Where("task_id = ?", taskID).Count(&total).Error; err != nil {
		return 0, fmt.Errorf("failed to count total executions: %w", err)
	}
	
	if total == 0 {
		return 0, nil
	}
	
	var success int64
	if err := r.db.WithContext(ctx).Model(&model.Execution{}).Where("task_id = ? AND success = ?", taskID, true).Count(&success).Error; err != nil {
		return 0, fmt.Errorf("failed to count successful executions: %w", err)
	}
	
	return float64(success) / float64(total), nil
}
