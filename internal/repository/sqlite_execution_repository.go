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
	db             *gorm.DB
	reliableWriter *ReliableExecutionWriter
}

// NewSQLiteExecutionRepository creates a new SQLite execution repository
func NewSQLiteExecutionRepository(db *gorm.DB, walPath string) (ExecutionRepository, error) {
	// 创建零丢失的可靠写入器：每批1000条或每50ms刷新
	writer, err := NewReliableExecutionWriter(db, walPath, 1000, 50*time.Millisecond)
	if err != nil {
		return nil, fmt.Errorf("failed to create reliable writer: %w", err)
	}
	
	return &SQLiteExecutionRepository{
		db:             db,
		reliableWriter: writer,
	}, nil
}

// Create creates a new execution record（零丢失异步写入）
func (r *SQLiteExecutionRepository) Create(ctx context.Context, execution *model.Execution) error {
	// 使用可靠写入器：先写WAL，再异步批量入库
	return r.reliableWriter.Write(execution)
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

// GetTrendStats calculates trend statistics (DOD/WOW)
func (r *SQLiteExecutionRepository) GetTrendStats(ctx context.Context, taskID string) (*model.TrendStats, error) {
	now := time.Now()
	todayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	yesterdayStart := todayStart.Add(-24 * time.Hour)
	lastWeekStart := todayStart.Add(-7 * 24 * time.Hour)
	lastWeekEnd := lastWeekStart.Add(24 * time.Hour)

	stats := &model.TrendStats{}

	// Helper function to get stats for a period
	getPeriodStats := func(startTime, endTime time.Time) (model.PeriodStats, error) {
		var ps model.PeriodStats
		query := r.db.WithContext(ctx).Model(&model.Execution{}).
			Where("start_time >= ? AND start_time < ?", startTime.Unix()*1000, endTime.Unix()*1000)

		if taskID != "" {
			query = query.Where("task_id = ?", taskID)
		}

		// Total executions
		if err := query.Count(&ps.TotalExecutions).Error; err != nil {
			return ps, err
		}

		// Success count
		successQuery := r.db.WithContext(ctx).Model(&model.Execution{}).
			Where("start_time >= ? AND start_time < ? AND success = ?", startTime.Unix()*1000, endTime.Unix()*1000, true)
		if taskID != "" {
			successQuery = successQuery.Where("task_id = ?", taskID)
		}
		if err := successQuery.Count(&ps.SuccessCount).Error; err != nil {
			return ps, err
		}

		// Timeout count
		timeoutQuery := r.db.WithContext(ctx).Model(&model.Execution{}).
			Where("start_time >= ? AND start_time < ? AND is_timeout = ?", startTime.Unix()*1000, endTime.Unix()*1000, true)
		if taskID != "" {
			timeoutQuery = timeoutQuery.Where("task_id = ?", taskID)
		}
		if err := timeoutQuery.Count(&ps.TimeoutCount).Error; err != nil {
			return ps, err
		}

		// Calculate failure and success rate
		ps.FailureCount = ps.TotalExecutions - ps.SuccessCount
		if ps.TotalExecutions > 0 {
			ps.SuccessRate = float64(ps.SuccessCount) / float64(ps.TotalExecutions)
		}

		return ps, nil
	}

	// Calculate percent change
	calcPercent := func(current, previous int64) float64 {
		if previous == 0 {
			if current == 0 {
				return 0
			}
			return 100
		}
		return float64(current-previous) / float64(previous) * 100
	}

	// Get today's stats
	var err error
	stats.Today, err = getPeriodStats(todayStart, now)
	if err != nil {
		return nil, fmt.Errorf("failed to get today's stats: %w", err)
	}

	// Get yesterday's stats
	stats.Yesterday, err = getPeriodStats(yesterdayStart, todayStart)
	if err != nil {
		return nil, fmt.Errorf("failed to get yesterday's stats: %w", err)
	}

	// Get last week's stats (same day)
	stats.LastWeek, err = getPeriodStats(lastWeekStart, lastWeekEnd)
	if err != nil {
		return nil, fmt.Errorf("failed to get last week's stats: %w", err)
	}

	// Calculate DOD (Day Over Day)
	stats.DOD = model.ChangeStats{
		TotalChange:    stats.Today.TotalExecutions - stats.Yesterday.TotalExecutions,
		TotalPercent:   calcPercent(stats.Today.TotalExecutions, stats.Yesterday.TotalExecutions),
		SuccessChange:  stats.Today.SuccessCount - stats.Yesterday.SuccessCount,
		SuccessPercent: calcPercent(stats.Today.SuccessCount, stats.Yesterday.SuccessCount),
		FailureChange:  stats.Today.FailureCount - stats.Yesterday.FailureCount,
		FailurePercent: calcPercent(stats.Today.FailureCount, stats.Yesterday.FailureCount),
		TimeoutChange:  stats.Today.TimeoutCount - stats.Yesterday.TimeoutCount,
		TimeoutPercent: calcPercent(stats.Today.TimeoutCount, stats.Yesterday.TimeoutCount),
	}

	// Calculate WOW (Week Over Week)
	stats.WOW = model.ChangeStats{
		TotalChange:    stats.Today.TotalExecutions - stats.LastWeek.TotalExecutions,
		TotalPercent:   calcPercent(stats.Today.TotalExecutions, stats.LastWeek.TotalExecutions),
		SuccessChange:  stats.Today.SuccessCount - stats.LastWeek.SuccessCount,
		SuccessPercent: calcPercent(stats.Today.SuccessCount, stats.LastWeek.SuccessCount),
		FailureChange:  stats.Today.FailureCount - stats.LastWeek.FailureCount,
		FailurePercent: calcPercent(stats.Today.FailureCount, stats.LastWeek.FailureCount),
		TimeoutChange:  stats.Today.TimeoutCount - stats.LastWeek.TimeoutCount,
		TimeoutPercent: calcPercent(stats.Today.TimeoutCount, stats.LastWeek.TimeoutCount),
	}

	return stats, nil
}

