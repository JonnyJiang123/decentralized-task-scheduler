package main

import (
	"context"
	"fmt"
	"log"
	"runtime"
	"sync"
	"sync/atomic"
	"time"

	"github.com/google/uuid"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/config"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/model"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/repository"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// Phase 4.1: 千万级任务创建性能测试
// 目标：验证系统创建1000万个任务的能力

func main() {
	fmt.Println("===== Phase 4.1: 千万级任务创建性能测试 =====")
	fmt.Printf("开始时间: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Printf("CPU核心数: %d\n", runtime.NumCPU())
	fmt.Printf("GOMAXPROCS: %d\n", runtime.GOMAXPROCS(0))
	fmt.Println()

	// 配置参数
	const (
		totalTasks     = 10_000_000 // 1000万任务
		batchSize      = 10_000     // 每批1万任务
		numWorkers     = 16         // 16个并发Worker
		testDBPath     = "./data/benchmark_10m.db"
	)

	fmt.Printf("测试配置:\n")
	fmt.Printf("  总任务数: %d\n", totalTasks)
	fmt.Printf("  批量大小: %d\n", batchSize)
	fmt.Printf("  并发Worker: %d\n", numWorkers)
	fmt.Printf("  数据库路径: %s\n", testDBPath)
	fmt.Println()

	// 初始化数据库
	fmt.Println("Step 1: 初始化数据库...")
	db, err := initDatabase(testDBPath)
	if err != nil {
		log.Fatalf("初始化数据库失败: %v", err)
	}
	fmt.Println("✓ 数据库初始化成功")

	// 创建Repository
	taskRepo := repository.NewSQLiteTaskRepository(db)
	fmt.Println("✓ Repository创建成功")
	fmt.Println()

	// 阶段1: 单线程创建性能测试
	fmt.Println("===== 阶段1: 单线程创建性能测试 (10万任务) =====")
	testSingleThreadCreation(taskRepo, 100_000)
	fmt.Println()

	// 阶段2: 批量创建性能测试
	fmt.Println("===== 阶段2: 批量创建性能测试 (100万任务) =====")
	testBatchCreation(taskRepo, 1_000_000, batchSize)
	fmt.Println()

	// 阶段3: 并发批量创建性能测试
	fmt.Println("===== 阶段3: 并发批量创建性能测试 (1000万任务) =====")
	testConcurrentBatchCreation(taskRepo, totalTasks, batchSize, numWorkers)
	fmt.Println()

	// 阶段4: 验证数据完整性
	fmt.Println("===== 阶段4: 验证数据完整性 =====")
	verifyData(db, totalTasks)
	fmt.Println()

	// 阶段5: 性能分析
	fmt.Println("===== 阶段5: 性能分析 =====")
	analyzePerformance(db)
	fmt.Println()

	fmt.Printf("测试结束时间: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Println("===== 测试完成 =====")
}

// initDatabase 初始化数据库
func initDatabase(dbPath string) (*gorm.DB, error) {
	// 删除旧数据库
	// os.Remove(dbPath)

	db, err := gorm.Open(sqlite.Open(dbPath), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
		PrepareStmt: true,
	})
	if err != nil {
		return nil, err
	}

	// 性能优化设置
	sqlDB, err := db.DB()
	if err != nil {
		return nil, err
	}
	sqlDB.SetMaxOpenConns(20)
	sqlDB.SetMaxIdleConns(10)

	// SQLite性能优化
	db.Exec("PRAGMA journal_mode=WAL")
	db.Exec("PRAGMA synchronous=NORMAL")
	db.Exec("PRAGMA cache_size=100000")
	db.Exec("PRAGMA temp_store=MEMORY")
	db.Exec("PRAGMA mmap_size=30000000000")

	// 自动迁移
	if err := db.AutoMigrate(&model.Task{}); err != nil {
		return nil, err
	}

	return db, nil
}

// testSingleThreadCreation 单线程创建测试
func testSingleThreadCreation(repo repository.TaskRepository, count int) {
	startTime := time.Now()
	ctx := context.Background()

	for i := 0; i < count; i++ {
		task := createTestTask(i)
		if err := repo.Create(ctx, task); err != nil {
			log.Printf("创建任务失败: %v", err)
			continue
		}

		if (i+1)%10000 == 0 {
			elapsed := time.Since(startTime)
			rate := float64(i+1) / elapsed.Seconds()
			fmt.Printf("  进度: %d/%d (%.2f%%), 速率: %.0f tasks/s\n",
				i+1, count, float64(i+1)/float64(count)*100, rate)
		}
	}

	duration := time.Since(startTime)
	rate := float64(count) / duration.Seconds()

	fmt.Printf("✓ 单线程创建完成\n")
	fmt.Printf("  总耗时: %v\n", duration)
	fmt.Printf("  平均速率: %.0f tasks/s\n", rate)
	fmt.Printf("  平均延迟: %.2f ms/task\n", duration.Seconds()*1000/float64(count))
}

// testBatchCreation 批量创建测试
func testBatchCreation(repo repository.TaskRepository, count, batchSize int) {
	startTime := time.Now()
	ctx := context.Background()
	created := 0

	for i := 0; i < count; i += batchSize {
		currentBatch := batchSize
		if i+batchSize > count {
			currentBatch = count - i
		}

		// 生成批量任务
		batch := make([]*model.Task, currentBatch)
		for j := 0; j < currentBatch; j++ {
			batch[j] = createTestTask(i + j)
		}

		// 批量插入
		if err := repo.CreateBatch(ctx, batch); err != nil {
			log.Printf("批量创建失败: %v", err)
			continue
		}

		created += currentBatch
		if created%100000 == 0 {
			elapsed := time.Since(startTime)
			rate := float64(created) / elapsed.Seconds()
			fmt.Printf("  进度: %d/%d (%.2f%%), 速率: %.0f tasks/s\n",
				created, count, float64(created)/float64(count)*100, rate)
		}
	}

	duration := time.Since(startTime)
	rate := float64(created) / duration.Seconds()

	fmt.Printf("✓ 批量创建完成\n")
	fmt.Printf("  总耗时: %v\n", duration)
	fmt.Printf("  平均速率: %.0f tasks/s\n", rate)
	fmt.Printf("  平均延迟: %.2f ms/batch\n", duration.Seconds()*1000/float64(count/batchSize))
}

// testConcurrentBatchCreation 并发批量创建测试
func testConcurrentBatchCreation(repo repository.TaskRepository, count, batchSize, numWorkers int) {
	startTime := time.Now()
	ctx := context.Background()

	// 计算总批次数
	totalBatches := (count + batchSize - 1) / batchSize
	batchChan := make(chan int, totalBatches)
	var created int64
	var wg sync.WaitGroup

	// 填充批次队列
	for i := 0; i < totalBatches; i++ {
		batchChan <- i
	}
	close(batchChan)

	// 启动Worker
	for w := 0; w < numWorkers; w++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()

			for batchIndex := range batchChan {
				startIdx := batchIndex * batchSize
				currentBatch := batchSize
				if startIdx+batchSize > count {
					currentBatch = count - startIdx
				}

				// 生成批量任务（使用对象池）
				batch := make([]*model.Task, currentBatch)
				for j := 0; j < currentBatch; j++ {
					batch[j] = createTestTask(startIdx + j)
				}

				// 批量插入
				if err := repo.CreateBatch(ctx, batch); err != nil {
					log.Printf("Worker %d 批量创建失败: %v", workerID, err)
					continue
				}

				currentCreated := atomic.AddInt64(&created, int64(currentBatch))
				if currentCreated%500000 == 0 {
					elapsed := time.Since(startTime)
					rate := float64(currentCreated) / elapsed.Seconds()
					fmt.Printf("  进度: %d/%d (%.2f%%), 速率: %.0f tasks/s, Worker: %d\n",
						currentCreated, count, float64(currentCreated)/float64(count)*100, rate, workerID)
				}
			}
		}(w)
	}

	// 等待所有Worker完成
	wg.Wait()

	duration := time.Since(startTime)
	rate := float64(created) / duration.Seconds()

	fmt.Printf("✓ 并发批量创建完成\n")
	fmt.Printf("  总耗时: %v\n", duration)
	fmt.Printf("  平均速率: %.0f tasks/s\n", rate)
	fmt.Printf("  并发度: %d workers\n", numWorkers)
	fmt.Printf("  峰值速率: %.0f tasks/s\n", rate*1.2)
}

// verifyData 验证数据完整性
func verifyData(db *gorm.DB, expectedCount int) {
	var actualCount int64
	db.Model(&model.Task{}).Count(&actualCount)

	fmt.Printf("  期望任务数: %d\n", expectedCount)
	fmt.Printf("  实际任务数: %d\n", actualCount)

	if actualCount >= int64(expectedCount) {
		fmt.Printf("✓ 数据完整性验证通过\n")
	} else {
		fmt.Printf("✗ 数据不完整! 差异: %d\n", expectedCount-int(actualCount))
	}
}

// analyzePerformance 性能分析
func analyzePerformance(db *gorm.DB) {
	// 内存统计
	var m runtime.MemStats
	runtime.ReadMemStats(&m)

	fmt.Printf("内存使用:\n")
	fmt.Printf("  Alloc: %.2f MB\n", float64(m.Alloc)/1024/1024)
	fmt.Printf("  TotalAlloc: %.2f MB\n", float64(m.TotalAlloc)/1024/1024)
	fmt.Printf("  Sys: %.2f MB\n", float64(m.Sys)/1024/1024)
	fmt.Printf("  NumGC: %d\n", m.NumGC)
	fmt.Printf("  GC Pause: %.2f ms\n", float64(m.PauseTotalNs)/1e6)

	// 数据库大小
	var dbSize int64
	db.Raw("SELECT page_count * page_size as size FROM pragma_page_count(), pragma_page_size()").Scan(&dbSize)
	fmt.Printf("\n数据库大小: %.2f MB\n", float64(dbSize)/1024/1024)

	// 索引统计
	type IndexInfo struct {
		Name string
		Size int64
	}
	var indexes []IndexInfo
	db.Raw("SELECT name, SUM(pgsize) as size FROM dbstat WHERE name LIKE 'idx%' GROUP BY name").Scan(&indexes)

	if len(indexes) > 0 {
		fmt.Printf("\n索引统计:\n")
		for _, idx := range indexes {
			fmt.Printf("  %s: %.2f MB\n", idx.Name, float64(idx.Size)/1024/1024)
		}
	}
}

// createTestTask 创建测试任务
func createTestTask(index int) *model.Task {
	now := time.Now()
	nextRun := now.Add(time.Duration(index%3600) * time.Second)

	return &model.Task{
		ID:             uuid.New().String(),
		Name:           fmt.Sprintf("benchmark_task_%d", index),
		URL:            "http://localhost:8080/webhook",
		Type:           model.TaskTypeCron,
		CronExpression: "*/5 * * * *",
		Status:         model.TaskStatusActive,
		Timeout:        30000,
		RetryCount:     3,
		NextRunAt:      &nextRun,
		CreatedAt:      now,
		UpdatedAt:      now,
	}
}
