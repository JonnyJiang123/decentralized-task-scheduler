package main

import (
	"context"
	"fmt"
	"log"
	"runtime"
	"time"

	"github.com/google/uuid"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/model"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/repository"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

func main() {
	fmt.Println("===== 快速性能测试 =====")
	fmt.Printf("CPU核心数: %d\n", runtime.NumCPU())
	
	// 测试1: 10万任务创建
	fmt.Println("\n[测试1] 创建10万任务...")
	testCreation(100_000)
	
	// 测试2: 对象池性能
	fmt.Println("\n[测试2] 对象池性能测试...")
	testObjectPool()
	
	fmt.Println("\n✅ 测试完成")
}

func testCreation(count int) {
	db, err := gorm.Open(sqlite.Open("./data/bench_quick.db"), &gorm.Config{
		Logger: logger.Default.LogMode(logger.Silent),
	})
	if err != nil {
		log.Fatal(err)
	}
	
	db.Exec("PRAGMA journal_mode=WAL")
	db.AutoMigrate(&model.Task{})
	
	repo := repository.NewSQLiteTaskRepository(db)
	ctx := context.Background()
	
	startTime := time.Now()
	
	// 批量创建
	batchSize := 10000
	for i := 0; i < count; i += batchSize {
		batch := make([]*model.Task, batchSize)
		for j := 0; j < batchSize; j++ {
			now := time.Now()
			nextRun := now.Add(time.Hour)
			batch[j] = &model.Task{
				ID:        uuid.New().String(),
				Name:      fmt.Sprintf("task_%d", i+j),
				URL:       "http://localhost/test",
				Type:      model.TaskTypeCron,
				Status:    model.TaskStatusActive,
				NextRunAt: &nextRun,
				CreatedAt: now,
				UpdatedAt: now,
			}
		}
		
		if err := repo.CreateBatch(ctx, batch); err != nil {
			log.Printf("批量创建失败: %v", err)
		}
		
		if (i+batchSize)%50000 == 0 {
			fmt.Printf("  进度: %d/%d\n", i+batchSize, count)
		}
	}
	
	duration := time.Since(startTime)
	rate := float64(count) / duration.Seconds()
	
	fmt.Printf("✓ 耗时: %v\n", duration)
	fmt.Printf("✓ 速率: %.0f tasks/s\n", rate)
}

func testObjectPool() {
	iterations := 1_000_000
	
	// 测试无对象池
	start := time.Now()
	for i := 0; i < iterations; i++ {
		task := &model.Task{
			ID:   uuid.New().String(),
			Name: "test",
		}
		_ = task
	}
	withoutPool := time.Since(start)
	
	// 测试有对象池
	start = time.Now()
	for i := 0; i < iterations; i++ {
		task := model.AcquireTask()
		task.ID = uuid.New().String()
		task.Name = "test"
		model.ReleaseTask(task)
	}
	withPool := time.Since(start)
	
	fmt.Printf("  无对象池: %v\n", withoutPool)
	fmt.Printf("  有对象池: %v\n", withPool)
	fmt.Printf("  性能提升: %.1f%%\n", (1-withPool.Seconds()/withoutPool.Seconds())*100)
}
