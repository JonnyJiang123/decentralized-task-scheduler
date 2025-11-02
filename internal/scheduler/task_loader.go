package scheduler

import (
	"context"
	"sync"
	"time"

	"github.com/jonnyjiang/decentralized-task-scheduler/internal/model"
	"github.com/jonnyjiang/decentralized-task-scheduler/pkg/logger"
)

// TaskLoader 任务加载器
// 后台定期从数据库加载未来的任务到时间轮
type TaskLoader struct {
	taskRepo         TaskRepository
	timeWheel        *TimeWheel
	loadWindow       time.Duration  // 加载窗口（如1小时）
	loadInterval     time.Duration  // 加载间隔（如10分钟）
	batchSize        int            // 每批加载数量
	isTaskRunningFn  func(string) bool // 检查任务是否正在执行的函数
	ctx              context.Context
	cancel           context.CancelFunc
	wg               sync.WaitGroup
	lastLoadTime     time.Time      // 上次加载时间
	loadedTasks      map[string]bool // 已加载到时间轮的任务ID集合（防止重复加载）
	mu               sync.Mutex
}

// NewTaskLoader 创建任务加载器
func NewTaskLoader(
	taskRepo TaskRepository,
	timeWheel *TimeWheel,
	loadWindow time.Duration,
	loadInterval time.Duration,
	batchSize int,
	isTaskRunningFn func(string) bool,
) *TaskLoader {
	ctx, cancel := context.WithCancel(context.Background())
	
	return &TaskLoader{
		taskRepo:        taskRepo,
		timeWheel:       timeWheel,
		loadWindow:      loadWindow,
		loadInterval:    loadInterval,
		batchSize:       batchSize,
		isTaskRunningFn: isTaskRunningFn,
		ctx:             ctx,
		cancel:          cancel,
		lastLoadTime:    time.Now(),
		loadedTasks:     make(map[string]bool, 10000), // 初始化已加载任务集合
	}
}

// Start 启动任务加载器
func (tl *TaskLoader) Start() {
	logger.Sugar.Infow("Starting task loader",
		"load_window", tl.loadWindow,
		"load_interval", tl.loadInterval,
		"batch_size", tl.batchSize,
	)

	// 立即执行一次初始加载
	tl.loadTasks()

	// 启动定期加载
	tl.wg.Add(1)
	go tl.loadLoop()
}

// Stop 停止任务加载器
func (tl *TaskLoader) Stop() {
	logger.Sugar.Info("Stopping task loader...")
	tl.cancel()
	tl.wg.Wait()
	logger.Sugar.Info("Task loader stopped")
}

// loadLoop 加载循环
func (tl *TaskLoader) loadLoop() {
	defer tl.wg.Done()

	ticker := time.NewTicker(tl.loadInterval)
	defer ticker.Stop()

	for {
		select {
		case <-tl.ctx.Done():
			return
		case <-ticker.C:
			tl.loadTasks()
		}
	}
}

// loadTasks 加载任务到时间轮
func (tl *TaskLoader) loadTasks() {
	startTime := time.Now()
	now := time.Now()
	endTime := now.Add(tl.loadWindow)

	logger.Sugar.Infow("Loading tasks to time wheel",
		"start_time", now.Format(time.RFC3339),
		"end_time", endTime.Format(time.RFC3339),
		"window", tl.loadWindow,
	)

	// 分批加载任务
	loadedCount := 0
	addedCount := 0
	skippedCount := 0

	// 简化版：获取时间窗口内的所有待执行任务
	ctx, cancel := context.WithTimeout(tl.ctx, 30*time.Second)
	defer cancel()

	// 查询到期任务（由于移除了LIMIT，需要在这里限制）
	allTasks, err := tl.taskRepo.GetActiveTasksDueForExecution(ctx, endTime)
	if err != nil {
		logger.Sugar.Errorw("Failed to load tasks from database",
			"error", err,
		)
		return
	}

	// 限制批次大小，避免一次加载过多任务到内存
	maxLoadSize := tl.batchSize
	
	// 【修复】先过滤掉已经加载过的任务，避免重复处理
	tl.mu.Lock()
	var unloadedTasks []*model.Task
	for _, task := range allTasks {
		if !tl.loadedTasks[task.ID] {
			unloadedTasks = append(unloadedTasks, task)
			if len(unloadedTasks) >= maxLoadSize {
				break // 达到批次上限，避免一次处理过多
			}
		}
	}
	tl.mu.Unlock()
	
	if len(unloadedTasks) > 0 {
		logger.Sugar.Infow("Loading new tasks to time wheel",
			"total_active_tasks", len(allTasks),
			"unloaded_tasks", len(unloadedTasks),
			"batch_size", maxLoadSize,
		)
	}
	
	tasks := unloadedTasks

	// 过滤出时间窗口内的任务
	runningFilteredCount := 0
	var taskIDsToMark []string // 批量标记已加载的任务ID
	var taskIDsSkipped []string // 记录被跳过的任务ID（用于调试）
	
	for _, task := range tasks {
		if task.NextRunAt == nil {
			continue
		}

		// 跳过超出窗口的任务
		if task.NextRunAt.After(endTime) {
			continue
		}

		loadedCount++

		// 【防重复】跳过正在执行的任务
		if tl.isTaskRunningFn != nil && tl.isTaskRunningFn(task.ID) {
			runningFilteredCount++
			continue
		}

		// 已过期的任务：立即执行（设置为当前时间）
		if task.NextRunAt.Before(now) {
			task.NextRunAt = &now
		}

		// 添加到时间轮
		if tl.timeWheel.AddTask(task) {
			addedCount++
		} else {
			skippedCount++
			taskIDsSkipped = append(taskIDsSkipped, task.ID)
		}
		
		// 【关键修复】无论AddTask成功与否，都标记为已加载
		// 这样可以避免重复尝试加载已失败的任务
		taskIDsToMark = append(taskIDsToMark, task.ID)
	}
	
	// 【修复】批量标记已加载的任务，避免循环中频繁加锁
	if len(taskIDsToMark) > 0 {
		tl.mu.Lock()
		for _, taskID := range taskIDsToMark {
			tl.loadedTasks[taskID] = true
		}
		tl.mu.Unlock()
	}

	tl.lastLoadTime = time.Now()
	duration := time.Since(startTime)

	logger.Sugar.Infow("Task loading completed",
		"loaded_count", loadedCount,
		"added_count", addedCount,
		"skipped_count", skippedCount,
		"running_filtered", runningFilteredCount,
		"duration_ms", duration.Milliseconds(),
		"tasks_in_wheel", tl.timeWheel.Size(),
	)
	
	// 如果有任务被skip，记录一些样本用于调试
	if len(taskIDsSkipped) > 0 && len(taskIDsSkipped) <= 5 {
		logger.Sugar.Warnw("Some tasks were skipped by time wheel",
			"skipped_task_ids", taskIDsSkipped,
		)
	}
}

// RemoveLoadedTask 从已加载任务集合中移除任务
// 当任务执行完成后调用，允许该任务在下次调度时重新加载
func (tl *TaskLoader) RemoveLoadedTask(taskID string) {
	tl.mu.Lock()
	delete(tl.loadedTasks, taskID)
	tl.mu.Unlock()
}

// GetMetrics 获取加载器指标
func (tl *TaskLoader) GetMetrics() TaskLoaderMetrics {
	defer tl.mu.Unlock()

	return TaskLoaderMetrics{
		LastLoadTime: tl.lastLoadTime,
		LoadWindow:   tl.loadWindow,
		LoadInterval: tl.loadInterval,
		BatchSize:    tl.batchSize,
	}
}

// TaskLoaderMetrics 任务加载器指标
type TaskLoaderMetrics struct {
	LastLoadTime time.Time
	LoadWindow   time.Duration
	LoadInterval time.Duration
	BatchSize    int
}
