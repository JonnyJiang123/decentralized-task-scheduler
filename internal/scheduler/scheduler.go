package scheduler

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/google/uuid"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/common"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/config"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/model"
	"github.com/jonnyjiang/decentralized-task-scheduler/pkg/logger"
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

// Scheduler 任务调度器
type Scheduler struct {
	cfg            *config.SchedulerConfig
	taskRepo       TaskRepository
	executionRepo  ExecutionRepository
	executor       *TaskExecutor
	runningTasks   map[string]context.CancelFunc
	runningMu      sync.RWMutex
	workerID       string
	ctx            context.Context
	cancel         context.CancelFunc
	wg             sync.WaitGroup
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

	return &Scheduler{
		cfg:           cfg,
		taskRepo:      taskRepo,
		executionRepo: executionRepo,
		executor:      NewTaskExecutor(workerID, 30*time.Second),
		runningTasks:  make(map[string]context.CancelFunc),
		workerID:      workerID,
		ctx:           ctx,
		cancel:        cancel,
	}
}

// Start 启动调度器
func (s *Scheduler) Start() error {
	logger.Sugar.Infow("Starting scheduler",
		"worker_id", s.workerID,
		"max_concurrent_tasks", s.cfg.MaxConcurrentTasks,
		"scan_interval", s.cfg.ScanInterval,
	)

	// 启动任务扫描器
	s.wg.Add(1)
	go s.scanLoop()

	logger.Sugar.Info("Scheduler started successfully")
	return nil
}

// Stop 停止调度器
func (s *Scheduler) Stop() error {
	logger.Sugar.Info("Stopping scheduler...")

	// 取消上下文
	s.cancel()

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

// scanLoop 任务扫描循环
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
	taskCtx, taskCancel := context.WithCancel(s.ctx)

	// 注册正在运行的任务
	s.runningMu.Lock()
	s.runningTasks[task.ID] = taskCancel
	s.runningMu.Unlock()

	s.wg.Add(1)
	go func() {
		defer s.wg.Done()
		defer func() {
			// 清理正在运行的任务
			s.runningMu.Lock()
			delete(s.runningTasks, task.ID)
			s.runningMu.Unlock()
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

		// 更新任务执行信息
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

// isTaskRunning 检查任务是否正在运行
func (s *Scheduler) isTaskRunning(taskID string) bool {
	s.runningMu.RLock()
	defer s.runningMu.RUnlock()
	_, exists := s.runningTasks[taskID]
	return exists
}

// GetWorkerID 获取 worker ID
func (s *Scheduler) GetWorkerID() string {
	return s.workerID
}

// GetRunningTasksCount 获取正在运行的任务数量（导出方法）
func (s *Scheduler) GetRunningTasksCount() int {
	return s.getRunningTasksCount()
}
