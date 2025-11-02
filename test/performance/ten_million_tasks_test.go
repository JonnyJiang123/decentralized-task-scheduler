package performance

import (
	"context"
	"fmt"
	"runtime"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jonnyjiang/decentralized-task-scheduler/internal/config"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/model"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/scheduler"

)

// MockTaskRepository 模拟任务存储
type MockTaskRepository struct {
	tasks     map[string]*model.Task
	mu        sync.RWMutex
	execCount map[string]int
}

func NewMockTaskRepository() *MockTaskRepository {
	return &MockTaskRepository{
		tasks:     make(map[string]*model.Task),
		execCount: make(map[string]int),
	}
}

func (r *MockTaskRepository) GetActiveTasksDueForExecution(ctx context.Context, now time.Time) ([]*model.Task, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	
	tasks := make([]*model.Task, 0, len(r.tasks))
	for _, task := range r.tasks {
		if task.NextRunAt != nil && task.NextRunAt.Before(now) {
			tasks = append(tasks, task)
		}
	}
	return tasks, nil
}

func (r *MockTaskRepository) UpdateExecutionInfo(ctx context.Context, taskID string, lastRunAt, nextRunAt *time.Time) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	if task, exists := r.tasks[taskID]; exists {
		task.LastRunAt = lastRunAt
		task.NextRunAt = nextRunAt
	}
	return nil
}

func (r *MockTaskRepository) IncrementExecutionCount(ctx context.Context, taskID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	r.execCount[taskID]++
	return nil
}

func (r *MockTaskRepository) AddTask(task *model.Task) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.tasks[task.ID] = task
}

// MockExecutionRepository 模拟执行记录存储
type MockExecutionRepository struct {
	executions []model.Execution
	mu         sync.Mutex
	count      int64
}

func NewMockExecutionRepository() *MockExecutionRepository {
	return &MockExecutionRepository{
		executions: make([]model.Execution, 0, 1000),
	}
}

func (r *MockExecutionRepository) Create(ctx context.Context, execution *model.Execution) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	
	atomic.AddInt64(&r.count, 1)
	// 只保留最近的1000条记录
	if len(r.executions) < 1000 {
		r.executions = append(r.executions, *execution)
	}
	return nil
}

func (r *MockExecutionRepository) GetExecutionCount() int64 {
	return atomic.LoadInt64(&r.count)
}

// TestTenMillionTasksScheduling 千万级任务调度测试
func TestTenMillionTasksScheduling(t *testing.T) {
	// 测试配置
	const (
		totalTasks      = 10_000_000 // 一千万任务
		batchSize       = 100_000    // 每批10万
		reportInterval  = 1_000_000  // 每100万报告一次
	)

	t.Logf("=== 千万级任务调度性能测试 ===")
	t.Logf("总任务数: %d", totalTasks)
	t.Logf("CPU核心数: %d", runtime.NumCPU())
	
	// 初始化存储
	taskRepo := NewMockTaskRepository()
	execRepo := NewMockExecutionRepository()
	
	// 配置调度器
	cfg := &config.SchedulerConfig{
		MaxConcurrentTasks:    1000,
		ScanInterval:          10 * time.Millisecond,
		TimeWheelTickInterval: 50 * time.Millisecond,
		TimeWheelSlots:        2048,
		WorkerPoolSize:        runtime.NumCPU() * 2,
		WorkerQueueSize:       10000,
		EnableBackpressure:    true,
		BackpressureLimit:     900,
		EnableObjectPool:      true,
	}
	
	// 创建调度器
	sched := scheduler.NewScheduler(cfg, taskRepo, execRepo)
	
	// 启动调度器
	if err := sched.Start(); err != nil {
		t.Fatalf("Failed to start scheduler: %v", err)
	}
	defer sched.Stop()
	
	// ========== 阶段1: 批量创建任务 ==========
	t.Log("\n[阶段1] 批量创建任务...")
	startCreate := time.Now()
	var memBefore runtime.MemStats
	runtime.ReadMemStats(&memBefore)
	
	var createdCount int64
	var wg sync.WaitGroup
	
	// 并发创建任务
	workerCount := runtime.NumCPU()
	tasksPerWorker := totalTasks / workerCount
	
	for w := 0; w < workerCount; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			
			startID := workerID * tasksPerWorker
			endID := startID + tasksPerWorker
			if workerID == workerCount-1 {
				endID = totalTasks // 最后一个worker处理剩余任务
			}
			
			for i := startID; i < endID; i++ {
				nextRun := time.Now().Add(time.Duration(i%10) * time.Second)
				task := &model.Task{
					ID:        fmt.Sprintf("task_%d", i),
					Name:      fmt.Sprintf("Task %d", i),
					Type:      "once",
					URL:       "http://example.com/test",
					NextRunAt: &nextRun,
				}
				
				taskRepo.AddTask(task)
				
				// 通知调度器
				sched.NotifyNewTask(task.ID)
				
				count := atomic.AddInt64(&createdCount, 1)
				
				// 定期报告
				if count%reportInterval == 0 {
					t.Logf("已创建: %d 任务 (%.1f%%)", count, float64(count)/float64(totalTasks)*100)
				}
			}
		}(w)
	}
	
	wg.Wait()
	createDuration := time.Since(startCreate)
	
	var memAfterCreate runtime.MemStats
	runtime.ReadMemStats(&memAfterCreate)
	
	t.Logf("\n✅ 任务创建完成")
	t.Logf("  - 创建耗时: %v", createDuration)
	t.Logf("  - 创建速率: %.0f tasks/s", float64(totalTasks)/createDuration.Seconds())
	t.Logf("  - 内存使用: %.2f MB", float64(memAfterCreate.Alloc-memBefore.Alloc)/1024/1024)
	t.Logf("  - 总内存: %.2f MB", float64(memAfterCreate.Alloc)/1024/1024)
	
	// ========== 阶段2: 等待任务调度执行 ==========
	t.Log("\n[阶段2] 等待任务调度执行...")
	startExec := time.Now()
	
	// 监控执行进度
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()
	
	timeout := time.After(5 * time.Minute) // 5分钟超时
	
	for {
		select {
		case <-ticker.C:
			execCount := execRepo.GetExecutionCount()
			activeWorkers := sched.GetActiveWorkers()
			rejectedCount := sched.GetRejectedCount()
			
			var memCurrent runtime.MemStats
			runtime.ReadMemStats(&memCurrent)
			
			progress := float64(execCount) / float64(totalTasks) * 100
			elapsed := time.Since(startExec)
			rate := float64(execCount) / elapsed.Seconds()
			
			t.Logf("进度: %.2f%% | 已执行: %d | 速率: %.0f/s | 活跃Worker: %d | 拒绝: %d | 内存: %.2f MB",
				progress, execCount, rate, activeWorkers, rejectedCount,
				float64(memCurrent.Alloc)/1024/1024)
			
			// 检查是否完成
			if execCount >= totalTasks {
				t.Log("\n✅ 所有任务执行完成！")
				goto done
			}
			
		case <-timeout:
			t.Fatalf("❌ 测试超时！已执行: %d/%d", execRepo.GetExecutionCount(), totalTasks)
		}
	}
	
done:
	execDuration := time.Since(startExec)
	totalDuration := time.Since(startCreate)
	
	var memFinal runtime.MemStats
	runtime.ReadMemStats(&memFinal)
	
	// ========== 阶段3: 性能报告 ==========
	t.Log("\n========== 性能测试报告 ==========")
	t.Logf("总任务数: %d", totalTasks)
	t.Logf("创建耗时: %v", createDuration)
	t.Logf("执行耗时: %v", execDuration)
	t.Logf("总耗时: %v", totalDuration)
	t.Logf("平均执行速率: %.0f tasks/s", float64(totalTasks)/execDuration.Seconds())
	t.Logf("总内存使用: %.2f MB", float64(memFinal.Alloc)/1024/1024)
	t.Logf("GC次数: %d", memFinal.NumGC-memBefore.NumGC)
	t.Logf("拒绝次数: %d (背压)", sched.GetRejectedCount())
	
	// 性能指标验证
	t.Log("\n========== 性能指标验证 ==========")
	
	// 1. 内存限制: < 8GB
	memUsedGB := float64(memFinal.Alloc) / 1024 / 1024 / 1024
	if memUsedGB < 8 {
		t.Logf("✅ 内存使用: %.2f GB (目标: < 8GB)", memUsedGB)
	} else {
		t.Errorf("❌ 内存超标: %.2f GB (目标: < 8GB)", memUsedGB)
	}
	
	// 2. 执行速率: > 100,000 tasks/s
	execRate := float64(totalTasks) / execDuration.Seconds()
	if execRate > 100000 {
		t.Logf("✅ 执行速率: %.0f tasks/s (目标: > 100,000)", execRate)
	} else {
		t.Logf("⚠️  执行速率: %.0f tasks/s (目标: > 100,000)", execRate)
	}
	
	// 3. 完成度: 100%
	execCount := execRepo.GetExecutionCount()
	if execCount == totalTasks {
		t.Logf("✅ 任务完成度: 100%% (%d/%d)", execCount, totalTasks)
	} else {
		t.Errorf("❌ 任务未全部完成: %.2f%% (%d/%d)",
			float64(execCount)/float64(totalTasks)*100, execCount, totalTasks)
	}
	
	t.Log("\n========== 测试完成 ==========")
}

// BenchmarkTaskScheduling 基准测试
func BenchmarkTaskScheduling(b *testing.B) {
	taskRepo := NewMockTaskRepository()
	execRepo := NewMockExecutionRepository()
	
	cfg := &config.SchedulerConfig{
		MaxConcurrentTasks:    1000,
		TimeWheelTickInterval: 50 * time.Millisecond,
		TimeWheelSlots:        2048,
		WorkerPoolSize:        runtime.NumCPU() * 2,
		WorkerQueueSize:       10000,
		EnableBackpressure:    true,
		BackpressureLimit:     900,
	}
	
	sched := scheduler.NewScheduler(cfg, taskRepo, execRepo)
	if err := sched.Start(); err != nil {
		b.Fatalf("Failed to start scheduler: %v", err)
	}
	defer sched.Stop()
	
	b.ResetTimer()
	
	for i := 0; i < b.N; i++ {
		nextRun := time.Now().Add(1 * time.Second)
		task := &model.Task{
			ID:        fmt.Sprintf("bench_task_%d", i),
			Name:      fmt.Sprintf("Bench Task %d", i),
			Type:      "once",
			URL:       "http://example.com/bench",
			NextRunAt: &nextRun,
		}
		
		taskRepo.AddTask(task)
		sched.NotifyNewTask(task.ID)
	}
}
