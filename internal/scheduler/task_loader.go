package scheduler

import (
	"context"
	"sync"
	"time"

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
	tl.mu.Lock()
	defer tl.mu.Unlock()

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
	if len(allTasks) > maxLoadSize {
		logger.Sugar.Warnw("Too many tasks due, loading in batches",
			"total_due", len(allTasks),
			"batch_size", maxLoadSize,
		)
		allTasks = allTasks[:maxLoadSize]
	}

	tasks := allTasks

	// 过滤出时间窗口内的任务
	runningFilteredCount := 0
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
		}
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
}

// GetMetrics 获取加载器指标
func (tl *TaskLoader) GetMetrics() TaskLoaderMetrics {
	tl.mu.Lock()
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
