package repository

import (
	"context"
	"sync"
	"time"

	"github.com/jonnyjiang/decentralized-task-scheduler/internal/model"
	"github.com/jonnyjiang/decentralized-task-scheduler/pkg/logger"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// AsyncExecutionWriter 异步批量写入Execution记录
type AsyncExecutionWriter struct {
	db           *gorm.DB
	buffer       []*model.Execution
	bufferMu     sync.Mutex
	flushChan    chan struct{}
	stopChan     chan struct{}
	wg           sync.WaitGroup
	batchSize    int           // 批量大小
	flushInterval time.Duration // 刷新间隔
}

// NewAsyncExecutionWriter 创建异步写入器
func NewAsyncExecutionWriter(db *gorm.DB, batchSize int, flushInterval time.Duration) *AsyncExecutionWriter {
	w := &AsyncExecutionWriter{
		db:            db,
		buffer:        make([]*model.Execution, 0, batchSize*2),
		flushChan:     make(chan struct{}, 1),
		stopChan:      make(chan struct{}),
		batchSize:     batchSize,
		flushInterval: flushInterval,
	}

	w.wg.Add(1)
	go w.flushLoop()

	return w
}

// Write 写入一条Execution记录（异步）
func (w *AsyncExecutionWriter) Write(exec *model.Execution) {
	w.bufferMu.Lock()
	w.buffer = append(w.buffer, exec)
	bufferLen := len(w.buffer)
	w.bufferMu.Unlock()

	// 如果buffer达到批量大小，触发刷新
	if bufferLen >= w.batchSize {
		select {
		case w.flushChan <- struct{}{}:
		default:
		}
	}
}

// flushLoop 定期刷新缓冲区
func (w *AsyncExecutionWriter) flushLoop() {
	defer w.wg.Done()

	ticker := time.NewTicker(w.flushInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			w.flush()
		case <-w.flushChan:
			w.flush()
		case <-w.stopChan:
			w.flush() // 最后刷新一次
			return
		}
	}
}

// flush 批量写入数据库
func (w *AsyncExecutionWriter) flush() {
	w.bufferMu.Lock()
	if len(w.buffer) == 0 {
		w.bufferMu.Unlock()
		return
	}

	// 取出buffer
	toWrite := w.buffer
	w.buffer = make([]*model.Execution, 0, w.batchSize*2)
	w.bufferMu.Unlock()

	// 批量写入
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	start := time.Now()
	err := w.db.WithContext(ctx).CreateInBatches(toWrite, w.batchSize).Error
	if err != nil {
		logger.Error("Failed to batch write executions",
			zap.Error(err),
			zap.Int("count", len(toWrite)),
		)
	} else {
		logger.Debug("Batch wrote executions",
			zap.Int("count", len(toWrite)),
			zap.Duration("duration", time.Since(start)),
		)
	}
}

// Close 关闭写入器（等待所有数据刷新）
func (w *AsyncExecutionWriter) Close() {
	close(w.stopChan)
	w.wg.Wait()
}
