package main

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/config"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/model"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/scheduler"
	"github.com/jonnyjiang/decentralized-task-scheduler/pkg/logger"
)

// 内存版任务调度性能测试
// 核心测试：时间轮性能、调度延迟、并发执行能力

type MemoryTaskRepo struct {
	tasks sync.Map
	count int64
}

func (r *MemoryTaskRepo) Create(ctx context.Context, task *model.Task) error {
	r.tasks.Store(task.ID, task)
	atomic.AddInt64(&r.count, 1)
	return nil
}

func (r *MemoryTaskRepo) CreateBatch(ctx context.Context, tasks []*model.Task) error {
	for _, task := range tasks {
		r.tasks.Store(task.ID, task)
		atomic.AddInt64(&r.count, 1)
	}
	return nil
}

func (r *MemoryTaskRepo) GetByID(ctx context.Context, id string) (*model.Task, error) {
	if task, ok := r.tasks.Load(id); ok {
		return task.(*model.Task), nil
	}
	return nil, nil
}

func (r *MemoryTaskRepo) Update(ctx context.Context, task *model.Task) error {
	r.tasks.Store(task.ID, task)
	return nil
}

func (r *MemoryTaskRepo) Delete(ctx context.Context, id string) error {
	r.tasks.Delete(id)
	atomic.AddInt64(&r.count, -1)
	return nil
}

func (r *MemoryTaskRepo) List(ctx context.Context, offset, limit int) ([]*model.Task, error) {
	var tasks []*model.Task
	r.tasks.Range(func(key, value interface{}) bool {
		tasks = append(tasks, value.(*model.Task))
		return true
	})
	return tasks, nil
}

func (r *MemoryTaskRepo) Count(ctx context.Context) (int64, error) {
	return atomic.LoadInt64(&r.count), nil
}

func (r *MemoryTaskRepo) GetActiveTasksDueForExecution(ctx context.Context, now time.Time) ([]*model.Task, error) {
	var tasks []*model.Task
	r.tasks.Range(func(key, value interface{}) bool {
		task := value.(*model.Task)
		// Return ALL active tasks with NextRunAt set (loader will filter by time window)
		// This ensures past-due tasks are not lost in subsequent loader cycles
		if task.Status == model.TaskStatusActive && task.NextRunAt != nil {
			tasks = append(tasks, task)
		}
		return true
	})
	return tasks, nil
}

func (r *MemoryTaskRepo) UpdateExecutionInfo(ctx context.Context, taskID string, lastRunAt, nextRunAt *time.Time) error {
	if task, ok := r.tasks.Load(taskID); ok {
		t := task.(*model.Task)
		t.LastRunAt = lastRunAt
		t.NextRunAt = nextRunAt
		r.tasks.Store(taskID, t)
	}
	return nil
}

func (r *MemoryTaskRepo) IncrementExecutionCount(ctx context.Context, taskID string) error {
	return nil
}

func (r *MemoryTaskRepo) UpdateStatus(ctx context.Context, taskID string, status model.TaskStatus) error {
	if task, ok := r.tasks.Load(taskID); ok {
		t := task.(*model.Task)
		t.Status = status
		r.tasks.Store(taskID, t)
	}
	return nil
}

func (r *MemoryTaskRepo) GetByType(ctx context.Context, taskType model.TaskType) ([]*model.Task, error) {
	return nil, nil
}

func (r *MemoryTaskRepo) GetByStatus(ctx context.Context, status model.TaskStatus) ([]*model.Task, error) {
	return nil, nil
}

func (r *MemoryTaskRepo) Close() error {
	return nil
}

type MemoryExecRepo struct {
	executions sync.Map
	count      int64
	succeeded  int64
	failed     int64
}

func (r *MemoryExecRepo) Create(ctx context.Context, exec *model.Execution) error {
	r.executions.Store(exec.TaskID, exec)
	atomic.AddInt64(&r.count, 1)
	if exec.Success {
		atomic.AddInt64(&r.succeeded, 1)
	} else {
		atomic.AddInt64(&r.failed, 1)
	}
	return nil
}

func main() {
	// 初始化logger
	logger.Init(logger.Config{
		Level:      "error", // 只记录错误，减少输出
		Format:     "console",
		OutputPath: "stdout",
	})
	
	fmt.Println("========================================")
	fmt.Println("  Task Scheduler - Performance Test")
	fmt.Println("========================================")
	fmt.Printf("Test Time: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Printf("CPU Cores: %d\n", runtime.NumCPU())
	fmt.Printf("GOMAXPROCS: %d\n", runtime.GOMAXPROCS(0))
	fmt.Println()

	// 创建内存Repository
	taskRepo := &MemoryTaskRepo{}
	execRepo := &MemoryExecRepo{}

	// 测试1: 1000个任务调度
	fmt.Println("[Test 1] 1,000 tasks scheduling")
	testScheduling(taskRepo, execRepo, 1000, 100)

	// 测试2: 1万个任务调度
	fmt.Println("[Test 2] 10,000 tasks scheduling")
	taskRepo = &MemoryTaskRepo{} // 重置
	execRepo = &MemoryExecRepo{}
	testScheduling(taskRepo, execRepo, 10000, 500)

	// 测试3: 10万个任务调度
	fmt.Println("[Test 3] 100,000 tasks scheduling")
	taskRepo = &MemoryTaskRepo{} // 重置
	execRepo = &MemoryExecRepo{}
	testScheduling(taskRepo, execRepo, 100000, 1000)

	// 测试4: 100万个任务调度
	fmt.Println("[Test 4] 1,000,000 tasks scheduling")
	taskRepo = &MemoryTaskRepo{} // 重置
	execRepo = &MemoryExecRepo{}
	testScheduling(taskRepo, execRepo, 1000000, 2000)

	fmt.Println("\n========================================")
	fmt.Println("  Test Completed")
	fmt.Println("========================================")
}

func testScheduling(taskRepo *MemoryTaskRepo, execRepo *MemoryExecRepo, taskCount, workerPoolSize int) {
	ctx := context.Background()
	
	// 创建调度器配置
	cfg := &config.SchedulerConfig{
		WorkerID:              "bench-worker",
		MaxConcurrentTasks:    100000,
		ScanInterval:          10 * time.Millisecond,
		TimeWheelTickInterval: 50 * time.Millisecond,
		TimeWheelSlots:        4096,
		WorkerPoolSize:        workerPoolSize,
		WorkerQueueSize:       taskCount * 2,
		EnableBackpressure:    true,
		BackpressureLimit:     int(float64(taskCount) * 1.8),
	}

	// 创建调度器
	sched := scheduler.NewScheduler(cfg, taskRepo, execRepo)
	
	// 创建任务
	fmt.Printf("  Creating %d tasks...\n", taskCount)
	createStart := time.Now()
	tasks := make([]*model.Task, taskCount)
	now := time.Now()
	
	for i := 0; i < taskCount; i++ {
		// 任务分散在60秒内执行，确保有足够时间加载
		nextRun := now.Add(time.Duration(i%60000) * time.Millisecond)
		tasks[i] = &model.Task{
			ID:             uuid.New().String(),
			Name:           fmt.Sprintf("bench_task_%d", i),
			Type:           model.TaskTypeOnce,
			Status:         model.TaskStatusActive,
			URL:            "", // 空URL，会被mock executor快速处理
			Timeout:        50, 
			RetryCount:     0,
			NextRunAt:      &nextRun,
			CreatedAt:      now,
			UpdatedAt:      now,
		}
	}

	taskRepo.CreateBatch(ctx, tasks)
	createDuration := time.Since(createStart)
	fmt.Printf("  ✓ Created in %v (%.0f tasks/s)\n\n", 
		createDuration, float64(taskCount)/createDuration.Seconds())

	// 启动调度器
	fmt.Println("  Starting scheduler...")
	if err := sched.Start(); err != nil {
		fmt.Printf("  ✗ Start failed: %v\n", err)
		return
	}

	// 监控执行
	fmt.Println("  Monitoring execution...")
	startTime := time.Now()
	lastCheck := startTime
	var lastCount int64

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	
	// 最多等待180秒
	timeout := time.After(180 * time.Second)
	
	for {
		select {
		case <-ticker.C:
			executed := atomic.LoadInt64(&execRepo.count)
			elapsed := time.Since(startTime)
			currentRate := float64(executed-lastCount) / time.Since(lastCheck).Seconds()
			avgRate := float64(executed) / elapsed.Seconds()
			
			fmt.Printf("  Progress: %d/%d (%.1f%%), Rate: %.0f tasks/s, Avg: %.0f tasks/s\n",
				executed, taskCount, float64(executed)/float64(taskCount)*100, currentRate, avgRate)
			
			lastCheck = time.Now()
			lastCount = executed
			
			// 检查是否完成（100%完成）
			if executed >= int64(taskCount) {
				time.Sleep(1 * time.Second) // 等待最后的任务完成写入
				break
			}
			
		case <-timeout:
			fmt.Println("  ⏱  Timeout, stopping test")
			
			// 打印剩余未执行任务的信息
			executed := atomic.LoadInt64(&execRepo.count)
			remaining := taskCount - int(executed)
			if remaining > 0 && remaining <= 100 {
				fmt.Printf("  📊 Remaining %d tasks - checking status...\n", remaining)
				allTasks, _ := taskRepo.GetActiveTasksDueForExecution(ctx, time.Now().Add(1*time.Hour))
				remainingCount := 0
				for _, t := range allTasks {
					if t.NextRunAt != nil {
						remainingCount++
						if remainingCount <= 10 { // 只打印前10个
							fmt.Printf("      Task %s: NextRunAt=%v (in %v)\n", 
								t.ID[:8], t.NextRunAt.Format("15:04:05.000"), t.NextRunAt.Sub(time.Now()))
						}
					}
				}
				fmt.Printf("  📊 Total tasks with NextRunAt != nil: %d\n", remainingCount)
			}
			goto done
		}
	}

done:
	// 停止调度器
	sched.Stop()
	
	duration := time.Since(startTime)
	executed := atomic.LoadInt64(&execRepo.count)
	succeeded := atomic.LoadInt64(&execRepo.succeeded)
	failed := atomic.LoadInt64(&execRepo.failed)
	
	// 输出结果
	fmt.Println("\n  [Test Results]")
	fmt.Printf("  Total Tasks: %d\n", taskCount)
	fmt.Printf("  Executed: %d\n", executed)
	fmt.Printf("  Completion: %.2f%%\n", float64(executed)/float64(taskCount)*100)
	fmt.Printf("  Succeeded: %d\n", succeeded)
	fmt.Printf("  Failed: %d\n", failed)
	if executed > 0 {
		fmt.Printf("  Success Rate: %.2f%%\n", float64(succeeded)/float64(executed)*100)
	}
	fmt.Printf("  Duration: %v\n", duration)
	fmt.Printf("  Throughput: %.0f tasks/s\n", float64(executed)/duration.Seconds())
	fmt.Printf("  Workers: %d\n", workerPoolSize)
	fmt.Println()
}
