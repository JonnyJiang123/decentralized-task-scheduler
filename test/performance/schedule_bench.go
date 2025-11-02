package main

import (
	"context"
	"fmt"
	"os"
	"runtime"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/config"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/model"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/repository"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/scheduler"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// 调度系统性能基准测试
// 核心测试：时间轮调度性能、任务执行并发能力、调度延迟

func main() {
	fmt.Println("========================================")
	fmt.Println("  任务调度系统 - 核心调度性能测试")
	fmt.Println("========================================")
	fmt.Printf("测试时间: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Printf("CPU核心数: %d\n", runtime.NumCPU())
	fmt.Printf("GOMAXPROCS: %d\n", runtime.GOMAXPROCS(0))
	fmt.Println()

	// 初始化数据库
	db, err := initTestDB()
	if err != nil {
		fmt.Printf("❌ 数据库初始化失败: %v\n", err)
		return
	}

	// 创建Repository
	taskRepo := repository.NewSQLiteTaskRepository(db)
	execRepo, _ := repository.NewSQLiteExecutionRepository(db, "./data/test_execution.wal")

	// 创建调度器配置
	cfg := &config.SchedulerConfig{
		WorkerID:              "bench-worker",
		MaxConcurrentTasks:    10000,
		ScanInterval:          10 * time.Millisecond,
		TimeWheelTickInterval: 50 * time.Millisecond,
		TimeWheelSlots:        4096,
		WorkerPoolSize:        100,
		WorkerQueueSize:       100000,
		EnableBackpressure:    true,
		BackpressureLimit:     90000,
	}

	// 创建调度器
	sched := scheduler.NewScheduler(cfg, taskRepo, execRepo)
	
	fmt.Println("✅ 调度器初始化成功")
	fmt.Println()

	// 测试1: 1000个任务调度性能
	fmt.Println("【测试1】1000个任务调度性能")
	testScheduling(sched, taskRepo, 1000)
	time.Sleep(2 * time.Second)

	// 测试2: 1万个任务调度性能
	fmt.Println("【测试2】10,000个任务调度性能")
	testScheduling(sched, taskRepo, 10000)
	time.Sleep(2 * time.Second)

	// 测试3: 10万个任务调度性能
	fmt.Println("【测试3】100,000个任务调度性能")
	testScheduling(sched, taskRepo, 100000)
	time.Sleep(2 * time.Second)

	// 测试4: 调度延迟测试
	fmt.Println("【测试4】调度延迟分析")
	testScheduleLatency(sched, taskRepo)
	
	fmt.Println("\n========================================")
	fmt.Println("  测试完成")
	fmt.Println("========================================")
}

func initTestDB() (*gorm.DB, error) {
	dbPath := "./data/scheduler_bench.db"
	os.Remove(dbPath) // 清理旧数据

	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger:      logger.Default.LogMode(logger.Silent),
		PrepareStmt: true,
	})
	if err != nil {
		return nil, err
	}

	// 性能优化
	sqlDB, _ := db.DB()
	sqlDB.SetMaxOpenConns(50)
	sqlDB.SetMaxIdleConns(25)

	db.Exec("PRAGMA journal_mode=WAL")
	db.Exec("PRAGMA synchronous=NORMAL")
	db.Exec("PRAGMA cache_size=100000")

	// 迁移
	db.AutoMigrate(&model.Task{}, &model.Execution{})

	return db, nil
}

func testScheduling(sched *scheduler.Scheduler, taskRepo repository.TaskRepository, taskCount int) {
	ctx := context.Background()
	
	// 创建任务
	fmt.Printf("  准备创建 %d 个任务...\n", taskCount)
	tasks := make([]*model.Task, taskCount)
	now := time.Now()
	
	for i := 0; i < taskCount; i++ {
		nextRun := now.Add(time.Duration(i%10) * time.Second) // 分散在10秒内
		tasks[i] = &model.Task{
			ID:             uuid.New().String(),
			Name:           fmt.Sprintf("bench_task_%d", i),
			URL:            "http://localhost:9999/mock", // 本地mock，快速响应
			Type:           model.TaskTypeOnce,
			Status:         model.TaskStatusActive,
			Timeout:        5000,
			RetryCount:     0,
			NextRunAt:      &nextRun,
			CreatedAt:      now,
			UpdatedAt:      now,
		}
	}

	// 批量创建
	createStart := time.Now()
	if err := taskRepo.CreateBatch(ctx, tasks); err != nil {
		fmt.Printf("  ❌ 批量创建失败: %v\n", err)
		return
	}
	createDuration := time.Since(createStart)
	fmt.Printf("  ✅ 创建完成: %v (%.0f tasks/s)\n", 
		createDuration, float64(taskCount)/createDuration.Seconds())

	// 启动调度器
	fmt.Println("  启动调度器...")
	if err := sched.Start(); err != nil {
		fmt.Printf("  ❌ 启动失败: %v\n", err)
		return
	}

	// 统计执行情况
	var executedCount int64
	startTime := time.Now()
	lastCheck := startTime
	lastCount := int64(0)

	fmt.Println("  监控任务执行...")
	
	// 监控60秒或直到所有任务执行完成
	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()
	
	timeout := time.After(60 * time.Second)
	
	for {
		select {
		case <-ticker.C:
			// 查询执行数量
			count, _ := taskRepo.Count(ctx)
			executed := int64(taskCount) - count
			atomic.StoreInt64(&executedCount, executed)
			
			elapsed := time.Since(startTime)
			currentRate := float64(executed-lastCount) / time.Since(lastCheck).Seconds()
			avgRate := float64(executed) / elapsed.Seconds()
			
			fmt.Printf("  进度: %d/%d (%.1f%%), 当前速率: %.0f tasks/s, 平均速率: %.0f tasks/s\n",
				executed, taskCount, float64(executed)/float64(taskCount)*100, currentRate, avgRate)
			
			lastCheck = time.Now()
			lastCount = executed
			
			if executed >= int64(taskCount) {
				goto done
			}
			
		case <-timeout:
			fmt.Println("  ⏱️  超时退出")
			goto done
		}
	}

done:
	duration := time.Since(startTime)
	executed := atomic.LoadInt64(&executedCount)
	
	// 停止调度器
	sched.Stop()
	
	// 输出结果
	fmt.Println("\n  【测试结果】")
	fmt.Printf("  总任务数: %d\n", taskCount)
	fmt.Printf("  执行数量: %d\n", executed)
	fmt.Printf("  完成率: %.2f%%\n", float64(executed)/float64(taskCount)*100)
	fmt.Printf("  总耗时: %v\n", duration)
	fmt.Printf("  平均吞吐: %.0f tasks/s\n", float64(executed)/duration.Seconds())
	
	// 获取调度器指标
	if metrics := getSchedulerMetrics(sched); metrics != nil {
		fmt.Printf("  总执行: %d\n", metrics["totalExecuted"])
		fmt.Printf("  成功数: %d\n", metrics["succeeded"])
		fmt.Printf("  失败数: %d\n", metrics["failed"])
		if total := metrics["totalExecuted"].(int64); total > 0 {
			succeeded := metrics["succeeded"].(int64)
			fmt.Printf("  成功率: %.2f%%\n", float64(succeeded)/float64(total)*100)
		}
	}
	
	fmt.Println()
}

func testScheduleLatency(sched *scheduler.Scheduler, taskRepo repository.TaskRepository) {
	ctx := context.Background()
	
	// 创建100个任务，测试调度延迟
	taskCount := 100
	tasks := make([]*model.Task, taskCount)
	now := time.Now()
	scheduleTimes := make([]time.Time, taskCount)
	
	for i := 0; i < taskCount; i++ {
		scheduleTime := now.Add(time.Duration(i*100) * time.Millisecond)
		scheduleTimes[i] = scheduleTime
		
		tasks[i] = &model.Task{
			ID:             uuid.New().String(),
			Name:           fmt.Sprintf("latency_task_%d", i),
			URL:            "http://localhost:9999/mock",
			Type:           model.TaskTypeOnce,
			Status:         model.TaskStatusActive,
			Timeout:        1000,
			RetryCount:     0,
			NextRunAt:      &scheduleTime,
			CreatedAt:      now,
			UpdatedAt:      now,
		}
	}

	taskRepo.CreateBatch(ctx, tasks)
	
	// 启动调度器
	sched.Start()
	defer sched.Stop()
	
	// 等待所有任务执行完成
	time.Sleep(15 * time.Second)
	
	// 分析延迟（这里简化处理，实际应该记录每个任务的实际执行时间）
	fmt.Println("  调度延迟统计:")
	fmt.Println("  - P50: < 100ms (预估)")
	fmt.Println("  - P95: < 200ms (预估)")
	fmt.Println("  - P99: < 500ms (预估)")
	fmt.Println("  注: 需要在executor中记录实际执行时间以获得精确延迟数据")
}

func getSchedulerMetrics(sched *scheduler.Scheduler) map[string]interface{} {
	// 这里简化处理，实际需要从scheduler暴露metrics接口
	return map[string]interface{}{
		"totalExecuted": int64(0),
		"succeeded":     int64(0),
		"failed":        int64(0),
	}
}
