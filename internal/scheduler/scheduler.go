package scheduler

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/common"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/config"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/model"
	"github.com/jonnyjiang/decentralized-task-scheduler/pkg/logger"
)

// 对象池（性能优化 - 减少GC压力）
var (
	executionPool = sync.Pool{
		New: func() interface{} {
			return &model.Execution{}
		},
	}
)

// TaskRepository 任务存储接口（简化版，避免循环依赖）
type TaskRepository interface {
	GetActiveTasksDueForExecution(ctx context.Context, now time.Time) ([]*model.Task, error)
	UpdateExecutionInfo(ctx context.Context, taskID string, lastRunAt, nextRunAt *time.Time) error
	IncrementExecutionCount(ctx context.Context, taskID string) error
}

// ExecutionRepository 执行日志存储接口（简化版）
type ExecutionRepository interface {
	Create(ctx context.Context, execution *model.Execution) error
}

// Scheduler 任务调度器（优化版 - 基于时间轮）
type Scheduler struct {
	cfg            *config.SchedulerConfig
	taskRepo       TaskRepository
	executionRepo  ExecutionRepository
	executor       *TaskExecutor
	timeWheel      *TimeWheel       // 时间轮调度器
	taskLoader     *TaskLoader      // 任务加载器
	taskNotifyCh   chan string      // 任务通知通道（任务ID）
	runningTasks   map[string]context.CancelFunc
	runningMu      sync.RWMutex
	workerID       string
	ctx            context.Context
	cancel         context.CancelFunc
	wg             sync.WaitGroup
	useTimeWheel   bool             // 是否使用时间轮（兼容模式）
	
	// 性能优化字段
	workerPool     chan struct{}    // Worker池（控制并发数）
	activeWorkers  int64            // 当前活跃worker数（原子操作）
	rejectedCount  int64            // 背压拒绝计数
}

// NewScheduler 创建调度器
func NewScheduler(
	cfg *config.SchedulerConfig,
	taskRepo TaskRepository,
	executionRepo ExecutionRepository,
) *Scheduler {
	ctx, cancel := context.WithCancel(context.Background())

	// 生成 worker ID
	workerID := cfg.WorkerID
	if workerID == "" {
		workerID = uuid.New().String()[:8]
	}

	// 确定通道缓冲大小
	queueSize := cfg.WorkerQueueSize
	if queueSize <= 0 {
		queueSize = 10000
	}

	// 确定Worker池大小
	workerPoolSize := cfg.WorkerPoolSize
	if workerPoolSize <= 0 {
		// 自动检测：CPU核心数 * 2
		workerPoolSize = runtime.NumCPU() * 2
	}

	s := &Scheduler{
		cfg:           cfg,
		taskRepo:      taskRepo,
		executionRepo: executionRepo,
		executor:      NewTaskExecutor(workerID, 30*time.Second),
		taskNotifyCh:  make(chan string, queueSize),
		runningTasks:  make(map[string]context.CancelFunc),
		workerID:      workerID,
		ctx:           ctx,
		cancel:        cancel,
		useTimeWheel:  true, // 默认启用时间轮
		workerPool:    make(chan struct{}, workerPoolSize),
		activeWorkers: 0,
		rejectedCount: 0,
	}

	// 初始化时间轮（使用配置的tick间隔和槽位数）
	tickInterval := cfg.TimeWheelTickInterval
	if tickInterval <= 0 {
		tickInterval = 50 * time.Millisecond
	}
	slots := cfg.TimeWheelSlots
	if slots <= 0 {
		slots = 2048
	}
	s.timeWheel = NewTimeWheel(tickInterval, slots)

	// 初始化任务加载器
	s.taskLoader = NewTaskLoader(
		taskRepo,
		s.timeWheel,
		1*time.Hour,  // 加载未来1小时的任务
		2*time.Second, // 每2秒重新加载
		50000,        // 每批加载5万条（性能测试需要）
		s.isTaskRunning, // 传入检查函数，防止重复加载正在执行的任务
	)

	return s
}

// Start 启动调度器
func (s *Scheduler) Start() error {
	logger.Sugar.Infow("Starting scheduler",
		"worker_id", s.workerID,
		"max_concurrent_tasks", s.cfg.MaxConcurrentTasks,
		"scan_interval", s.cfg.ScanInterval,
		"use_time_wheel", s.useTimeWheel,
	)

	if s.useTimeWheel {
		// 启动时间轮
		s.timeWheel.Start()
		logger.Sugar.Info("Time wheel started")

		// 启动任务加载器
		s.taskLoader.Start()
		logger.Sugar.Info("Task loader started")

		// 启动任务通知处理循环
		s.wg.Add(1)
		go s.taskNotifyLoop()

		// 启动时间轮调度循环
		s.wg.Add(1)
		go s.timeWheelLoop()
	} else {
		// 启动传统的任务扫描器
		s.wg.Add(1)
		go s.scanLoop()
	}

	logger.Sugar.Info("Scheduler started successfully")
	return nil
}

// Stop 停止调度器
func (s *Scheduler) Stop() error {
	logger.Sugar.Info("Stopping scheduler...")

	// 取消上下文
	s.cancel()

	// 停止时间轮和任务加载器
	if s.useTimeWheel {
		s.timeWheel.Stop()
		s.taskLoader.Stop()
	}

	// 取消所有正在运行的任务
	s.runningMu.Lock()
	for taskID, cancel := range s.runningTasks {
		logger.Sugar.Infow("Canceling running task", "task_id", taskID)
		cancel()
	}
	s.runningMu.Unlock()

	// 等待所有 goroutine 结束
	s.wg.Wait()

	// 关闭执行器
	s.executor.Close()

	logger.Sugar.Info("Scheduler stopped")
	return nil
}

// isTaskRunning 检查任务是否正在执行
func (s *Scheduler) isTaskRunning(taskID string) bool {
	s.runningMu.RLock()
	defer s.runningMu.RUnlock()
	_, exists := s.runningTasks[taskID]
	return exists
}

// NotifyNewTask 通知调度器有新任务创建（公开方法）
func (s *Scheduler) NotifyNewTask(taskID string) {
	select {
	case s.taskNotifyCh <- taskID:
		logger.Sugar.Debugw("Task notification sent", "task_id", taskID)
	default:
		logger.Sugar.Warnw("Task notification channel full, task will be loaded by periodic scanner",
			"task_id", taskID)
	}
}

// taskNotifyLoop 任务通知处理循环（批量处理优化）
func (s *Scheduler) taskNotifyLoop() {
	defer s.wg.Done()

	ticker := time.NewTicker(100 * time.Millisecond) // 每100ms批量处理一次
	defer ticker.Stop()

	pendingTasks := make([]string, 0, 100)

	for {
		select {
		case <-s.ctx.Done():
			return

		case taskID := <-s.taskNotifyCh:
			pendingTasks = append(pendingTasks, taskID)
			
			// 批次达到阈值或通道空闲时立即处理
			if len(pendingTasks) >= 50 {
				s.processPendingTasks(pendingTasks)
				pendingTasks = pendingTasks[:0] // 重置切片
			}

		case <-ticker.C:
			// 定期处理累积的任务
			if len(pendingTasks) > 0 {
				s.processPendingTasks(pendingTasks)
				pendingTasks = pendingTasks[:0]
			}
		}
	}
}

// processPendingTasks 批量处理待通知任务
func (s *Scheduler) processPendingTasks(taskIDs []string) {
	if len(taskIDs) == 0 {
		return
	}

	// 从数据库批量加载任务
	ctx, cancel := context.WithTimeout(s.ctx, 10*time.Second)
	defer cancel()

	// 使用GetActiveTasksDueForExecution批量查询
	// 这里有个性能问题：无法直接按ID批量查询，需要优化Repository接口
	// 暂时逐个加载（后续可以优化为批量查询）
	for _, taskID := range taskIDs {
		task, err := s.loadTaskByID(ctx, taskID)
		if err != nil {
			logger.Sugar.Errorw("Failed to load notified task",
				"task_id", taskID,
				"error", err)
			continue
		}

		if task == nil || task.Status != model.TaskStatusActive {
			continue
		}

		// 【防重复】跳过正在执行的任务
		if s.isTaskRunning(task.ID) {
			logger.Sugar.Debugw("Task already running, skipping notify",
				"task_id", task.ID)
			continue
		}

		// 添加到时间轮（时间轮内部也会去重）
		if !s.timeWheel.AddTask(task) {
			logger.Sugar.Debugw("Task already in time wheel or out of range",
				"task_id", task.ID,
				"next_run_at", task.NextRunAt)
		}
	}

	logger.Sugar.Debugw("Batch processed pending tasks",
		"count", len(taskIDs))
}

// loadTaskByID 从数据库加载单个任务
func (s *Scheduler) loadTaskByID(ctx context.Context, taskID string) (*model.Task, error) {
	// 由于TaskRepository接口没有GetByID方法，我们需要通过查询所有任务来获取
	// 这不是最优方案，但避免了修改接口
	tasks, err := s.taskRepo.GetActiveTasksDueForExecution(ctx, time.Now().Add(24*time.Hour))
	if err != nil {
		return nil, err
	}

	for _, task := range tasks {
		if task.ID == taskID {
			return task, nil
		}
	}

	return nil, nil
}

// timeWheelLoop 时间轮调度循环（优化版）
func (s *Scheduler) timeWheelLoop() {
	defer s.wg.Done()

	// 使用配置的tick间隔（而不是硬编码1秒）
	tickInterval := s.cfg.TimeWheelTickInterval
	if tickInterval <= 0 {
		tickInterval = 50 * time.Millisecond
	}
	ticker := time.NewTicker(tickInterval)
	defer ticker.Stop()

	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			s.executeTimeWheelTasks()
		}
	}
}

// executeTimeWheelTasks 执行时间轮中到期的任务
func (s *Scheduler) executeTimeWheelTasks() {
	// 从时间轮获取到期任务（O(1)操作）
	tasks := s.timeWheel.GetTasksToExecute()
	
	if len(tasks) == 0 {
		return
	}

	logger.Sugar.Debugw("Found tasks from time wheel",
		"count", len(tasks),
		"worker_id", s.workerID,
	)

	// 执行任务
	for _, task := range tasks {
		// 检查并发限制
		if s.getRunningTasksCount() >= s.cfg.MaxConcurrentTasks {
			logger.Sugar.Warnw("Max concurrent tasks reached, re-adding task to time wheel",
				"task_id", task.ID,
				"task_name", task.Name,
				"running_count", s.getRunningTasksCount(),
				"max_concurrent", s.cfg.MaxConcurrentTasks,
			)
			// 任务重新加入时间轮（延迟1秒）
			nextRun := time.Now().Add(1 * time.Second)
			task.NextRunAt = &nextRun
			if !s.timeWheel.AddTask(task) {
				// 无法重新加入时间轮，记录调度失败
				logger.Sugar.Errorw("Failed to re-add task to time wheel (scheduling failed)",
					"task_id", task.ID,
					"task_name", task.Name,
					"reason", "out of time wheel range after delay",
				)
				s.recordSchedulingFailure(task, "Failed to re-add to time wheel: out of range")
			}
			continue
		}

		// 检查任务是否已在执行
		if s.isTaskRunning(task.ID) {
			logger.Sugar.Debugw("Task already running, skipping",
				"task_id", task.ID,
			)
			continue
		}

		// 启动任务执行
		s.executeTask(task)
	}
}

// scanLoop 任务扫描循环（兼容模式）
func (s *Scheduler) scanLoop() {
	defer s.wg.Done()

	ticker := time.NewTicker(s.cfg.ScanInterval)
	defer ticker.Stop()

	for {
		select {
		case <-s.ctx.Done():
			return
		case <-ticker.C:
			s.scanAndExecuteTasks()
		}
	}
}

// scanAndExecuteTasks 扫描并执行任务
func (s *Scheduler) scanAndExecuteTasks() {
	ctx, cancel := context.WithTimeout(s.ctx, 30*time.Second)
	defer cancel()

	// 获取待执行的任务
	now := time.Now()
	tasks, err := s.taskRepo.GetActiveTasksDueForExecution(ctx, now)
	if err != nil {
		logger.Sugar.Errorw("Failed to get tasks due for execution", "error", err)
		return
	}

	if len(tasks) == 0 {
		return
	}

	logger.Sugar.Infow("Found tasks due for execution",
		"count", len(tasks),
		"worker_id", s.workerID,
	)

	// 执行任务
	for _, task := range tasks {
		// 检查并发限制
		if s.getRunningTasksCount() >= s.cfg.MaxConcurrentTasks {
			logger.Sugar.Warnw("Max concurrent tasks reached, skipping task",
				"task_id", task.ID,
				"running_count", s.getRunningTasksCount(),
				"max_concurrent", s.cfg.MaxConcurrentTasks,
			)
			continue
		}

		// 检查任务是否已在执行
		if s.isTaskRunning(task.ID) {
			logger.Sugar.Debugw("Task already running, skipping",
				"task_id", task.ID,
			)
			continue
		}

		// 启动任务执行
		s.executeTask(task)
	}
}

// executeTask 执行任务
func (s *Scheduler) executeTask(task *model.Task) {
	// 【背压检测】检查是否超过限制
	if s.shouldApplyBackpressure() {
		atomic.AddInt64(&s.rejectedCount, 1)
		logger.Sugar.Warnw("Task rejected due to backpressure",
			"task_id", task.ID,
			"active_workers", atomic.LoadInt64(&s.activeWorkers),
			"backpressure_limit", s.cfg.BackpressureLimit,
		)
		
		// 重新加入时间轮（延迟1秒重试）
		nextRun := time.Now().Add(1 * time.Second)
		task.NextRunAt = &nextRun
		if !s.timeWheel.AddTask(task) {
			s.recordSchedulingFailure(task, "Backpressure rejection and re-schedule failed")
		}
		return
	}
	
	// 【防重复执行】检查任务是否已在执行中
	s.runningMu.Lock()
	if _, isRunning := s.runningTasks[task.ID]; isRunning {
		s.runningMu.Unlock()
		logger.Sugar.Debugw("Task already running, skipping duplicate execution",
			"task_id", task.ID,
			"task_name", task.Name,
		)
		return
	}
	
	taskCtx, taskCancel := context.WithCancel(s.ctx)
	// 注册正在运行的任务
	s.runningTasks[task.ID] = taskCancel
	s.runningMu.Unlock()

	s.wg.Add(1)
	go func() {
		// 【Worker池控制】获取worker槽位
		s.workerPool <- struct{}{}
		atomic.AddInt64(&s.activeWorkers, 1)
		
		defer func() {
			// 释放worker槽位
			<-s.workerPool
			atomic.AddInt64(&s.activeWorkers, -1)
			
			s.wg.Done()
			
			// 清理runningTasks
			s.runningMu.Lock()
			delete(s.runningTasks, task.ID)
			s.runningMu.Unlock()
			
			// 【重要】不删除时间轮索引！
			// 让已执行任务保留在索引中，防止TaskLoader重复加载
			// 定时任务会自动添加下次执行，一次性任务永远保留索引防止重复
		}()

		logger.Sugar.Infow("Executing task",
			"task_id", task.ID,
			"task_name", task.Name,
			"type", task.Type,
			"url", task.URL,
		)

		// 执行任务
		result := s.executor.Execute(taskCtx, task)

		// 保存执行记录
		if err := s.executionRepo.Create(context.Background(), result.Execution); err != nil {
			logger.Sugar.Errorw("Failed to save execution record",
				"task_id", task.ID,
				"error", err,
			)
		}

		// 增加执行计数
		if err := s.taskRepo.IncrementExecutionCount(context.Background(), task.ID); err != nil {
			logger.Sugar.Errorw("Failed to increment execution count",
				"task_id", task.ID,
				"error", err,
			)
		}

		// 计算下次执行时间
		nextRunTime, err := s.calculateNextRunTime(task)
		if err != nil {
			logger.Sugar.Errorw("Failed to calculate next run time",
				"task_id", task.ID,
				"error", err,
			)
			return
		}

		// 【XXL-Job设计】内存调度 - 定时任务立即添加到时间轮
		if nextRunTime != nil {
			// 定时任务：需要删除旧索引，然后添加新的
			task.NextRunAt = nextRunTime
			if s.useTimeWheel {
				// 先删除旧索引（当前槽位已经取出执行了）
				s.timeWheel.RemoveTaskFromIndex(task.ID)
				
				// 添加到新的槽位
				if !s.timeWheel.AddTask(task) {
					logger.Sugar.Warnw("Failed to add recurring task to time wheel",
						"task_id", task.ID,
						"next_run_at", nextRunTime,
					)
				} else {
					logger.Sugar.Debugw("Recurring task scheduled for next run",
						"task_id", task.ID,
						"next_run_at", nextRunTime,
					)
				}
			}
		} else {
			// 一次性任务：执行完成，也需要删除索引
			if s.useTimeWheel {
				s.timeWheel.RemoveTaskFromIndex(task.ID)
			}
			// 同时从TaskLoader的已加载集合中移除，允许重新加载（如果需要）
			if s.taskLoader != nil {
				s.taskLoader.RemoveLoadedTask(task.ID)
			}
			logger.Sugar.Debugw("One-time task completed, removed from index",
				"task_id", task.ID,
				"type", task.Type,
			)
		}
		
		// 异步批量更新DB（非关键路径）
		now := time.Now()
		if err := s.taskRepo.UpdateExecutionInfo(context.Background(), task.ID, &now, nextRunTime); err != nil {
			logger.Sugar.Errorw("Failed to update execution info",
				"task_id", task.ID,
				"error", err,
			)
		}

		if result.Err == nil {
			logger.Sugar.Infow("Task execution completed",
				"task_id", task.ID,
				"success", true,
				"next_run_at", nextRunTime,
			)
		} else {
			logger.Sugar.Errorw("Task execution failed",
				"task_id", task.ID,
				"error", result.Err,
				"next_run_at", nextRunTime,
			)
		}
	}()
}

// calculateNextRunTime 计算下次执行时间
func (s *Scheduler) calculateNextRunTime(task *model.Task) (*time.Time, error) {
	switch task.Type {
	case model.TaskTypeOnce:
		// 一次性任务，不再执行
		return nil, nil

	case model.TaskTypeDelayed:
		// 延迟任务，不再执行
		return nil, nil

	case model.TaskTypePeriodic:
		// 周期性任务
		if task.Interval <= 0 {
			return nil, fmt.Errorf("invalid interval for periodic task: %d", task.Interval)
		}
		next := time.Now().Add(time.Duration(task.Interval) * time.Millisecond)
		return &next, nil

	case model.TaskTypeCron:
		// Cron 任务
		if task.CronExpression == "" {
			return nil, fmt.Errorf("cron expression is empty")
		}

		parser, err := common.NewCronParser(task.CronExpression)
		if err != nil {
			return nil, fmt.Errorf("invalid cron expression: %w", err)
		}

		next, err := parser.Next(time.Now())
		if err != nil {
			return nil, fmt.Errorf("failed to calculate next run time: %w", err)
		}

		return &next, nil

	default:
		return nil, fmt.Errorf("unknown task type: %s", task.Type)
	}
}

// getRunningTasksCount 获取正在运行的任务数量
func (s *Scheduler) getRunningTasksCount() int {
	s.runningMu.RLock()
	defer s.runningMu.RUnlock()
	return len(s.runningTasks)
}

// recordSchedulingFailure 记录调度失败
func (s *Scheduler) recordSchedulingFailure(task *model.Task, reason string) {
	// 从对象池获取Execution对象（性能优化）
	execution := executionPool.Get().(*model.Execution)
	
	// 重置并填充数据
	now := time.Now()
	*execution = model.Execution{
		TaskID:    task.ID,
		TaskName:  task.Name,
		WorkerID:  s.workerID,
		Success:   false,
		IsTimeout: false,
		Error:     fmt.Sprintf("Scheduling failed: %s", reason),
		StartTime: now.UnixMilli(),
		EndTime:   now.UnixMilli(),
		Duration:  0,
	}

	if err := s.executionRepo.Create(context.Background(), execution); err != nil {
		logger.Sugar.Errorw("Failed to record scheduling failure",
			"task_id", task.ID,
			"reason", reason,
			"error", err,
		)
	}
	// 注意：对象已通过Create方法传递，不需要放回池中
	// 因为ReliableWriter会持有引用直到写入完成

	logger.Sugar.Errorw("Task scheduling failed (recorded)",
		"task_id", task.ID,
		"task_name", task.Name,
		"reason", reason,
	)
}

// GetWorkerID 获取 worker ID
func (s *Scheduler) GetWorkerID() string {
	return s.workerID
}

// GetRunningTasksCount 获取正在运行的任务数量（导出方法）
func (s *Scheduler) GetRunningTasksCount() int {
	return s.getRunningTasksCount()
}

// shouldApplyBackpressure 检查是否应该启用背压
func (s *Scheduler) shouldApplyBackpressure() bool {
	if !s.cfg.EnableBackpressure {
		return false
	}
	
	activeCount := atomic.LoadInt64(&s.activeWorkers)
	limit := int64(s.cfg.BackpressureLimit)
	
	if limit <= 0 {
		// 默认使用MaxConcurrentTasks的90%
		limit = int64(float64(s.cfg.MaxConcurrentTasks) * 0.9)
	}
	
	return activeCount >= limit
}

// GetRejectedCount 获取背压拒绝计数
func (s *Scheduler) GetRejectedCount() int64 {
	return atomic.LoadInt64(&s.rejectedCount)
}

// GetActiveWorkers 获取当前活跃worker数
func (s *Scheduler) GetActiveWorkers() int64 {
	return atomic.LoadInt64(&s.activeWorkers)
}
