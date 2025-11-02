package scheduler

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jonnyjiang/decentralized-task-scheduler/internal/model"
	"github.com/jonnyjiang/decentralized-task-scheduler/pkg/logger"
	"go.uber.org/zap"
)

// WorkerPool Worker池（Phase 1.3 + 1.4优化）
// 特性：
// 1. 可配置的Worker数量
// 2. 背压机制（Backpressure）
// 3. 优雅关闭
// 4. 实时指标监控
type WorkerPool struct {
	// 配置
	workerCount       int           // Worker数量
	queueSize         int           // 任务队列大小
	enableBackpressure bool         // 是否启用背压
	backpressureLimit int           // 背压阈值
	
	// 任务队列
	taskQueue         chan *WorkerTask // 任务队列
	
	// Worker管理
	workers           []*Worker        // Worker列表
	wg                sync.WaitGroup   // Worker等待组
	ctx               context.Context  // 上下文
	cancel            context.CancelFunc // 取消函数
	
	// 统计指标（原子操作）
	activeWorkers     int64  // 当前活跃Worker数
	totalSubmitted    int64  // 总提交任务数
	totalExecuted     int64  // 总执行任务数
	totalRejected     int64  // 总拒绝任务数（背压）
	totalSucceeded    int64  // 总成功任务数
	totalFailed       int64  // 总失败任务数
	
	// 任务执行器
	executor          *TaskExecutor
	executionRepo     ExecutionRepository
}

// WorkerTask Worker任务封装
type WorkerTask struct {
	Task      *model.Task           // 原始任务
	Callback  func(*ExecuteResult)  // 执行回调
	SubmitTime time.Time             // 提交时间
}

// Worker 单个Worker
type Worker struct {
	id            int
	pool          *WorkerPool
	tasksExecuted int64 // 该Worker执行的任务数
}

// NewWorkerPool 创建Worker池
func NewWorkerPool(
	workerCount int,
	queueSize int,
	enableBackpressure bool,
	backpressureLimit int,
	executor *TaskExecutor,
	executionRepo ExecutionRepository,
) *WorkerPool {
	// 自动检测Worker数量
	if workerCount <= 0 {
		workerCount = runtime.NumCPU() * 2
		logger.Info("Auto-detected worker count", zap.Int("workers", workerCount))
	}
	
	// 默认队列大小
	if queueSize <= 0 {
		queueSize = 10000
	}
	
	// 默认背压阈值（队列的90%）
	if backpressureLimit <= 0 {
		backpressureLimit = int(float64(queueSize) * 0.9)
	}
	
	ctx, cancel := context.WithCancel(context.Background())
	
	wp := &WorkerPool{
		workerCount:       workerCount,
		queueSize:         queueSize,
		enableBackpressure: enableBackpressure,
		backpressureLimit: backpressureLimit,
		taskQueue:         make(chan *WorkerTask, queueSize),
		workers:           make([]*Worker, workerCount),
		ctx:               ctx,
		cancel:            cancel,
		executor:          executor,
		executionRepo:     executionRepo,
	}
	
	// 创建Worker
	for i := 0; i < workerCount; i++ {
		wp.workers[i] = &Worker{
			id:   i,
			pool: wp,
		}
	}
	
	logger.Info("Worker pool created",
		zap.Int("worker_count", workerCount),
		zap.Int("queue_size", queueSize),
		zap.Bool("enable_backpressure", enableBackpressure),
		zap.Int("backpressure_limit", backpressureLimit),
	)
	
	return wp
}

// Start 启动Worker池
func (wp *WorkerPool) Start() {
	logger.Info("Starting worker pool", zap.Int("workers", wp.workerCount))
	
	for i := 0; i < wp.workerCount; i++ {
		wp.wg.Add(1)
		go wp.workers[i].run()
	}
	
	logger.Info("Worker pool started successfully")
}

// Submit 提交任务到Worker池
// 返回false表示任务被拒绝（背压）
func (wp *WorkerPool) Submit(task *model.Task, callback func(*ExecuteResult)) bool {
	atomic.AddInt64(&wp.totalSubmitted, 1)
	
	// 【Phase 1.4背压机制】检查队列长度
	if wp.enableBackpressure {
		queueLen := len(wp.taskQueue)
		if queueLen >= wp.backpressureLimit {
			atomic.AddInt64(&wp.totalRejected, 1)
			logger.Warn("Task rejected due to backpressure",
				zap.String("task_id", task.ID),
				zap.Int("queue_length", queueLen),
				zap.Int("backpressure_limit", wp.backpressureLimit),
			)
			return false
		}
	}
	
	workerTask := &WorkerTask{
		Task:       task,
		Callback:   callback,
		SubmitTime: time.Now(),
	}
	
	// 非阻塞提交
	select {
	case wp.taskQueue <- workerTask:
		return true
	case <-wp.ctx.Done():
		atomic.AddInt64(&wp.totalRejected, 1)
		return false
	default:
		// 队列满，拒绝任务
		atomic.AddInt64(&wp.totalRejected, 1)
		logger.Warn("Task rejected, queue full",
			zap.String("task_id", task.ID),
			zap.Int("queue_size", wp.queueSize),
		)
		return false
	}
}

// run Worker运行循环
func (w *Worker) run() {
	defer w.pool.wg.Done()
	
	logger.Debug("Worker started", zap.Int("worker_id", w.id))
	
	for {
		select {
		case workerTask := <-w.pool.taskQueue:
			// 执行任务
			w.executeTask(workerTask)
			
		case <-w.pool.ctx.Done():
			logger.Debug("Worker stopping", zap.Int("worker_id", w.id))
			return
		}
	}
}

// executeTask 执行任务
func (w *Worker) executeTask(workerTask *WorkerTask) {
	// 更新活跃Worker数
	atomic.AddInt64(&w.pool.activeWorkers, 1)
	defer atomic.AddInt64(&w.pool.activeWorkers, -1)
	
	// 更新执行计数
	atomic.AddInt64(&w.pool.totalExecuted, 1)
	atomic.AddInt64(&w.tasksExecuted, 1)
	
	task := workerTask.Task
	
	// 计算调度延迟
	scheduleDelay := time.Since(workerTask.SubmitTime)
	if scheduleDelay > 100*time.Millisecond {
		logger.Warn("High schedule delay detected",
			zap.String("task_id", task.ID),
			zap.Duration("delay", scheduleDelay),
		)
	}
	
	// 创建超时上下文
	ctx, cancel := context.WithTimeout(w.pool.ctx, time.Duration(task.Timeout)*time.Millisecond)
	defer cancel()
	
	// 执行任务
	startTime := time.Now()
	result := w.pool.executor.Execute(ctx, task)
	duration := time.Since(startTime)
	
	// 更新统计
	if result.Err == nil {
		atomic.AddInt64(&w.pool.totalSucceeded, 1)
	} else {
		atomic.AddInt64(&w.pool.totalFailed, 1)
	}
	
	// 保存执行记录
	if result.Execution != nil {
		if err := w.pool.executionRepo.Create(ctx, result.Execution); err != nil {
			logger.Error("Failed to save execution",
				zap.String("task_id", task.ID),
				zap.Error(err),
			)
		}
	}
	
	// 执行回调
	if workerTask.Callback != nil {
		workerTask.Callback(result)
	}
	
	logger.Debug("Task executed by worker",
		zap.Int("worker_id", w.id),
		zap.String("task_id", task.ID),
		zap.Duration("duration", duration),
		zap.Duration("schedule_delay", scheduleDelay),
		zap.Bool("success", result.Err == nil),
	)
}

// Stop 优雅停止Worker池
func (wp *WorkerPool) Stop() {
	logger.Info("Stopping worker pool",
		zap.Int("queue_length", len(wp.taskQueue)),
		zap.Int64("active_workers", atomic.LoadInt64(&wp.activeWorkers)),
	)
	
	// 发送停止信号
	wp.cancel()
	
	// 等待所有Worker完成
	wp.wg.Wait()
	
	// 关闭任务队列
	close(wp.taskQueue)
	
	logger.Info("Worker pool stopped",
		zap.Int64("total_submitted", atomic.LoadInt64(&wp.totalSubmitted)),
		zap.Int64("total_executed", atomic.LoadInt64(&wp.totalExecuted)),
		zap.Int64("total_rejected", atomic.LoadInt64(&wp.totalRejected)),
		zap.Int64("total_succeeded", atomic.LoadInt64(&wp.totalSucceeded)),
		zap.Int64("total_failed", atomic.LoadInt64(&wp.totalFailed)),
	)
}

// GetMetrics 获取Worker池指标
func (wp *WorkerPool) GetMetrics() WorkerPoolMetrics {
	return WorkerPoolMetrics{
		WorkerCount:       wp.workerCount,
		QueueSize:         wp.queueSize,
		QueueLength:       len(wp.taskQueue),
		ActiveWorkers:     int(atomic.LoadInt64(&wp.activeWorkers)),
		TotalSubmitted:    atomic.LoadInt64(&wp.totalSubmitted),
		TotalExecuted:     atomic.LoadInt64(&wp.totalExecuted),
		TotalRejected:     atomic.LoadInt64(&wp.totalRejected),
		TotalSucceeded:    atomic.LoadInt64(&wp.totalSucceeded),
		TotalFailed:       atomic.LoadInt64(&wp.totalFailed),
		BackpressureEnabled: wp.enableBackpressure,
		BackpressureLimit: wp.backpressureLimit,
		RejectRate:        wp.calculateRejectRate(),
	}
}

// WorkerPoolMetrics Worker池指标
type WorkerPoolMetrics struct {
	WorkerCount         int     `json:"workerCount"`
	QueueSize           int     `json:"queueSize"`
	QueueLength         int     `json:"queueLength"`
	ActiveWorkers       int     `json:"activeWorkers"`
	TotalSubmitted      int64   `json:"totalSubmitted"`
	TotalExecuted       int64   `json:"totalExecuted"`
	TotalRejected       int64   `json:"totalRejected"`
	TotalSucceeded      int64   `json:"totalSucceeded"`
	TotalFailed         int64   `json:"totalFailed"`
	BackpressureEnabled bool    `json:"backpressureEnabled"`
	BackpressureLimit   int     `json:"backpressureLimit"`
	RejectRate          float64 `json:"rejectRate"` // 拒绝率（%）
}

// calculateRejectRate 计算拒绝率
func (wp *WorkerPool) calculateRejectRate() float64 {
	totalSubmitted := atomic.LoadInt64(&wp.totalSubmitted)
	if totalSubmitted == 0 {
		return 0
	}
	totalRejected := atomic.LoadInt64(&wp.totalRejected)
	return float64(totalRejected) / float64(totalSubmitted) * 100
}

// String 格式化输出
func (m WorkerPoolMetrics) String() string {
	return fmt.Sprintf(
		"Workers: %d/%d active, Queue: %d/%d, Submitted: %d, Executed: %d, Rejected: %d (%.2f%%), Success: %d, Failed: %d",
		m.ActiveWorkers,
		m.WorkerCount,
		m.QueueLength,
		m.QueueSize,
		m.TotalSubmitted,
		m.TotalExecuted,
		m.TotalRejected,
		m.RejectRate,
		m.TotalSucceeded,
		m.TotalFailed,
	)
}
