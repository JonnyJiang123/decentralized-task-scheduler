package repository

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/jonnyjiang/decentralized-task-scheduler/internal/model"
	"github.com/jonnyjiang/decentralized-task-scheduler/pkg/logger"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// TaskStatusCache 任务状态缓存（内存优先，定期刷盘）
type TaskStatusCache struct {
	db            *gorm.DB
	cache         map[string]*TaskStatusUpdate // taskID -> 状态更新
	cacheMu       sync.RWMutex
	flushInterval time.Duration
	stopChan      chan struct{}
	wg            sync.WaitGroup
}

// TaskStatusUpdate 任务状态更新记录
type TaskStatusUpdate struct {
	TaskID     string
	LastRunAt  *time.Time
	NextRunAt  *time.Time
	Status     *model.TaskStatus // 可能需要更新状态
	UpdateTime time.Time         // 最后更新时间
}

// NewTaskStatusCache 创建任务状态缓存
func NewTaskStatusCache(db *gorm.DB, flushInterval time.Duration) *TaskStatusCache {
	cache := &TaskStatusCache{
		db:            db,
		cache:         make(map[string]*TaskStatusUpdate, 10000),
		flushInterval: flushInterval,
		stopChan:      make(chan struct{}),
	}

	// 启动定期刷盘协程
	cache.wg.Add(1)
	go cache.flushLoop()

	logger.Info("Task status cache initialized",
		zap.Duration("flush_interval", flushInterval),
	)

	return cache
}

// UpdateTaskStatus 更新任务状态（写入内存缓存）
func (c *TaskStatusCache) UpdateTaskStatus(taskID string, lastRunAt, nextRunAt *time.Time) {
	c.cacheMu.Lock()
	defer c.cacheMu.Unlock()

	// 确定状态
	var status *model.TaskStatus
	if nextRunAt == nil {
		completed := model.TaskStatusCompleted
		status = &completed
	}

	c.cache[taskID] = &TaskStatusUpdate{
		TaskID:     taskID,
		LastRunAt:  lastRunAt,
		NextRunAt:  nextRunAt,
		Status:     status,
		UpdateTime: time.Now(),
	}
}

// GetCachedStatus 从缓存获取任务状态（用于快速查询）
func (c *TaskStatusCache) GetCachedStatus(taskID string) (*TaskStatusUpdate, bool) {
	c.cacheMu.RLock()
	defer c.cacheMu.RUnlock()
	
	update, exists := c.cache[taskID]
	return update, exists
}

// flushLoop 定期批量刷盘
func (c *TaskStatusCache) flushLoop() {
	defer c.wg.Done()

	ticker := time.NewTicker(c.flushInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			c.flush()
		case <-c.stopChan:
			// 停止前最后一次刷盘
			c.flush()
			return
		}
	}
}

// flush 批量刷盘到数据库
func (c *TaskStatusCache) flush() {
	// 获取当前缓存快照并清空
	c.cacheMu.Lock()
	if len(c.cache) == 0 {
		c.cacheMu.Unlock()
		return
	}
	
	snapshot := c.cache
	c.cache = make(map[string]*TaskStatusUpdate, 10000)
	c.cacheMu.Unlock()

	start := time.Now()
	
	// 批量更新数据库（使用事务）
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	err := c.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, update := range snapshot {
			// 构建更新数据（所有字段异步批量更新）
			updates := make(map[string]interface{})
			if update.LastRunAt != nil {
				updates["last_run_at"] = update.LastRunAt
			}
			if update.NextRunAt != nil {
				updates["next_run_at"] = update.NextRunAt
			} else {
				updates["next_run_at"] = nil
			}
			if update.Status != nil {
				updates["status"] = *update.Status
			}
			
			// 如果没有需要更新的字段，跳过
			if len(updates) == 0 {
				continue
			}

			// 执行更新
			if err := tx.Model(&model.Task{}).
				Where("id = ?", update.TaskID).
				Updates(updates).Error; err != nil {
				return fmt.Errorf("failed to update task %s: %w", update.TaskID, err)
			}
		}
		return nil
	})

	duration := time.Since(start)

	if err != nil {
		logger.Error("Failed to flush task status cache",
			zap.Error(err),
			zap.Int("count", len(snapshot)),
			zap.Duration("duration", duration),
		)
		
		// 失败的更新重新放回缓存（避免丢失）
		c.cacheMu.Lock()
		for id, update := range snapshot {
			if _, exists := c.cache[id]; !exists {
				c.cache[id] = update
			}
		}
		c.cacheMu.Unlock()
	} else {
		logger.Debug("Flushed task status cache",
			zap.Int("count", len(snapshot)),
			zap.Duration("duration", duration),
			zap.Float64("rate", float64(len(snapshot))/duration.Seconds()),
		)
	}
}

// Close 优雅关闭（确保所有数据刷盘）
func (c *TaskStatusCache) Close() error {
	logger.Info("Closing task status cache")
	
	close(c.stopChan)
	c.wg.Wait()
	
	logger.Info("Task status cache closed successfully")
	return nil
}

// GetStats 获取缓存统计
func (c *TaskStatusCache) GetStats() map[string]interface{} {
	c.cacheMu.RLock()
	defer c.cacheMu.RUnlock()
	
	return map[string]interface{}{
		"cached_updates": len(c.cache),
	}
}
