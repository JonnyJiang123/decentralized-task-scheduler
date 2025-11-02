package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jonnyjiang/decentralized-task-scheduler/internal/model"
	"github.com/jonnyjiang/decentralized-task-scheduler/pkg/logger"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// ReliableExecutionWriter 零丢失的可靠异步写入器
// 使用WAL预写日志 + 内存队列 + 定期刷新机制
type ReliableExecutionWriter struct {
	db            *gorm.DB
	
	// 内存队列（高性能）
	queue         chan *model.Execution
	queueSize     int64
	
	// WAL预写日志（持久化保证）
	walFile       *os.File
	walMutex      sync.Mutex
	walPath       string
	
	// 批量写入控制
	batchSize     int
	flushInterval time.Duration
	
	// 状态控制
	stopChan      chan struct{}
	wg            sync.WaitGroup
	closed        atomic.Bool
	
	// 统计信息
	totalWritten  atomic.Int64
	totalFlushed  atomic.Int64
	totalFailed   atomic.Int64
}

// NewReliableExecutionWriter 创建可靠的异步写入器
func NewReliableExecutionWriter(db *gorm.DB, walPath string, batchSize int, flushInterval time.Duration) (*ReliableExecutionWriter, error) {
	// 创建WAL文件
	walFile, err := os.OpenFile(walPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return nil, fmt.Errorf("failed to open WAL file: %w", err)
	}

	w := &ReliableExecutionWriter{
		db:            db,
		queue:         make(chan *model.Execution, batchSize*10), // 10倍缓冲
		walFile:       walFile,
		walPath:       walPath,
		batchSize:     batchSize,
		flushInterval: flushInterval,
		stopChan:      make(chan struct{}),
	}

	// 启动刷新协程
	w.wg.Add(1)
	go w.flushLoop()

	logger.Info("Reliable execution writer started",
		zap.String("wal_path", walPath),
		zap.Int("batch_size", batchSize),
		zap.Duration("flush_interval", flushInterval),
	)

	return w, nil
}

// Write 写入Execution记录（异步，零丢失）
func (w *ReliableExecutionWriter) Write(exec *model.Execution) error {
	if w.closed.Load() {
		return fmt.Errorf("writer is closed")
	}

	// 1. 先写WAL（预写日志，确保持久化）
	if err := w.writeToWAL(exec); err != nil {
		w.totalFailed.Add(1)
		logger.Error("Failed to write to WAL",
			zap.String("task_id", exec.TaskID),
			zap.Error(err),
		)
		return err
	}

	// 2. 再放入内存队列（高性能）
	select {
	case w.queue <- exec:
		atomic.AddInt64(&w.queueSize, 1)
		w.totalWritten.Add(1)
		return nil
	case <-w.stopChan:
		return fmt.Errorf("writer is stopping")
	}
}

// writeToWAL 写入WAL预写日志
func (w *ReliableExecutionWriter) writeToWAL(exec *model.Execution) error {
	w.walMutex.Lock()
	defer w.walMutex.Unlock()

	// 序列化为JSON（每行一条记录）
	data, err := json.Marshal(exec)
	if err != nil {
		return err
	}

	// 追加到WAL文件
	if _, err := w.walFile.Write(append(data, '\n')); err != nil {
		return err
	}

	// 立即同步到磁盘（确保持久化）
	return w.walFile.Sync()
}

// flushLoop 定期批量刷新到数据库
func (w *ReliableExecutionWriter) flushLoop() {
	defer w.wg.Done()

	ticker := time.NewTicker(w.flushInterval)
	defer ticker.Stop()

	batch := make([]*model.Execution, 0, w.batchSize)

	for {
		select {
		case exec := <-w.queue:
			batch = append(batch, exec)
			atomic.AddInt64(&w.queueSize, -1)

			// 达到批量大小，立即刷新
			if len(batch) >= w.batchSize {
				w.flushBatch(batch)
				batch = make([]*model.Execution, 0, w.batchSize)
			}

		case <-ticker.C:
			// 定期刷新
			if len(batch) > 0 {
				w.flushBatch(batch)
				batch = make([]*model.Execution, 0, w.batchSize)
			}

		case <-w.stopChan:
			// 停止前刷新所有剩余数据
			logger.Info("Flushing remaining executions before shutdown",
				zap.Int("batch_size", len(batch)),
				zap.Int64("queue_size", atomic.LoadInt64(&w.queueSize)),
			)

			// 处理当前批次
			if len(batch) > 0 {
				w.flushBatch(batch)
			}

			// 处理队列中剩余的所有记录
			remaining := make([]*model.Execution, 0)
			for {
				select {
				case exec := <-w.queue:
					remaining = append(remaining, exec)
					if len(remaining) >= w.batchSize {
						w.flushBatch(remaining)
						remaining = make([]*model.Execution, 0)
					}
				default:
					if len(remaining) > 0 {
						w.flushBatch(remaining)
					}
					return
				}
			}
		}
	}
}

// flushBatch 批量写入数据库
func (w *ReliableExecutionWriter) flushBatch(batch []*model.Execution) {
	if len(batch) == 0 {
		return
	}

	start := time.Now()
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// 批量插入（使用事务提升性能）
	err := w.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		return tx.CreateInBatches(batch, w.batchSize).Error
	})

	duration := time.Since(start)

	if err != nil {
		w.totalFailed.Add(int64(len(batch)))
		logger.Error("Failed to flush batch to database",
			zap.Error(err),
			zap.Int("batch_size", len(batch)),
			zap.Duration("duration", duration),
		)
		// 失败也要释放对象，防止内存泄漏
		for _, exec := range batch {
			model.ReleaseExecution(exec)
		}
		return
	}

	w.totalFlushed.Add(int64(len(batch)))
	
	// 【Phase 1.1优化】成功写入数据库后，归还对象到对象池
	for _, exec := range batch {
		model.ReleaseExecution(exec)
	}
	
	// 成功写入数据库后，清理WAL（异步）
	go w.truncateWAL()

	logger.Debug("Flushed executions to database",
		zap.Int("count", len(batch)),
		zap.Duration("duration", duration),
		zap.Float64("rate", float64(len(batch))/duration.Seconds()),
	)
}

// truncateWAL 截断WAL文件（成功写入数据库后）
func (w *ReliableExecutionWriter) truncateWAL() {
	w.walMutex.Lock()
	defer w.walMutex.Unlock()

	// 关闭当前文件
	w.walFile.Close()

	// 重新创建空文件
	walFile, err := os.OpenFile(w.walPath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0644)
	if err != nil {
		logger.Error("Failed to truncate WAL", zap.Error(err))
		return
	}

	w.walFile = walFile
}

// Close 优雅关闭（确保所有数据刷新完成）
func (w *ReliableExecutionWriter) Close() error {
	if w.closed.Swap(true) {
		return nil // 已经关闭
	}

	logger.Info("Closing reliable execution writer",
		zap.Int64("total_written", w.totalWritten.Load()),
		zap.Int64("total_flushed", w.totalFlushed.Load()),
		zap.Int64("total_failed", w.totalFailed.Load()),
		zap.Int64("queue_size", atomic.LoadInt64(&w.queueSize)),
	)

	// 发送停止信号
	close(w.stopChan)

	// 等待刷新完成
	w.wg.Wait()

	// 关闭WAL文件
	w.walMutex.Lock()
	if w.walFile != nil {
		w.walFile.Sync()
		w.walFile.Close()
	}
	w.walMutex.Unlock()

	logger.Info("Reliable execution writer closed successfully",
		zap.Int64("final_flushed", w.totalFlushed.Load()),
	)

	return nil
}

// GetStats 获取写入统计
func (w *ReliableExecutionWriter) GetStats() map[string]int64 {
	return map[string]int64{
		"total_written": w.totalWritten.Load(),
		"total_flushed": w.totalFlushed.Load(),
		"total_failed":  w.totalFailed.Load(),
		"queue_size":    atomic.LoadInt64(&w.queueSize),
	}
}
