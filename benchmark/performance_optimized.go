package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"time"

	"github.com/jonnyjiang/decentralized-task-scheduler/internal/model"
)

const (
	baseURL = "http://localhost:3000/api"
)

// PerformanceMetrics 性能指标
type PerformanceMetrics struct {
	TotalTasks   int64
	SuccessCount int64
	FailureCount int64
	StartTime    time.Time
	EndTime      time.Time
	Latencies    []time.Duration
	mu           sync.Mutex
}

func (m *PerformanceMetrics) RecordLatency(latency time.Duration) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.Latencies = append(m.Latencies, latency)
}

func (m *PerformanceMetrics) PrintResults() {
	duration := m.EndTime.Sub(m.StartTime)
	throughput := float64(m.TotalTasks) / duration.Seconds()

	fmt.Println("\n=== 性能测试结果 ===")
	fmt.Printf("总任务数: %d\n", m.TotalTasks)
	fmt.Printf("成功数: %d\n", m.SuccessCount)
	fmt.Printf("失败数: %d\n", m.FailureCount)
	fmt.Printf("总耗时: %.2fs\n", duration.Seconds())
	fmt.Printf("吞吐量: %.2f 任务/秒\n", throughput)

	if len(m.Latencies) > 0 {
		m.calculateLatencyStats()
	}
}

func (m *PerformanceMetrics) calculateLatencyStats() {
	m.mu.Lock()
	defer m.mu.Unlock()

	latencies := make([]time.Duration, len(m.Latencies))
	copy(latencies, m.Latencies)

	// 简单冒泡排序
	for i := 0; i < len(latencies)-1; i++ {
		for j := 0; j < len(latencies)-i-1; j++ {
			if latencies[j] > latencies[j+1] {
				latencies[j], latencies[j+1] = latencies[j+1], latencies[j]
			}
		}
	}

	var sum time.Duration
	for _, l := range latencies {
		sum += l
	}

	fmt.Printf("\n调度延迟统计 (%d个样本):\n", len(latencies))
	fmt.Printf("  最小值: %.2fms\n", latencies[0].Seconds()*1000)
	fmt.Printf("  最大值: %.2fms\n", latencies[len(latencies)-1].Seconds()*1000)
	fmt.Printf("  平均值: %.2fms\n", (sum.Seconds()/float64(len(latencies)))*1000)
	fmt.Printf("  P50: %.2fms\n", latencies[len(latencies)/2].Seconds()*1000)
	fmt.Printf("  P95: %.2fms\n", latencies[len(latencies)*95/100].Seconds()*1000)
	fmt.Printf("  P99: %.2fms\n", latencies[len(latencies)*99/100].Seconds()*1000)
}

// createTaskBatch 批量创建任务
func createTaskBatch(tasks []model.CreateTaskRequest) (int, error) {
	body, err := json.Marshal(tasks)
	if err != nil {
		return 0, err
	}

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Post(baseURL+"/tasks/batch/create", "application/json", bytes.NewBuffer(body))
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("failed to create tasks: status %d", resp.StatusCode)
	}

	var result struct {
		Total   int `json:"total"`
		Success int `json:"success"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, err
	}

	return result.Success, nil
}

// TestOptimizedOnceTypeTasks 测试优化后的一次性任务（使用批量API）
func TestOptimizedOnceTypeTasks(count int, batchSize int, concurrent int) {
	fmt.Printf("\n========== 【优化版】测试一次性任务 (once) ==========\n")
	fmt.Printf("任务数量: %d, 批次大小: %d, 并发数: %d\n", count, batchSize, concurrent)

	metrics := &PerformanceMetrics{
		TotalTasks: int64(count),
		Latencies:  make([]time.Duration, 0, count/100),
	}

	metrics.StartTime = time.Now()

	var wg sync.WaitGroup
	semaphore := make(chan struct{}, concurrent)

	// 计算需要多少批次
	numBatches := (count + batchSize - 1) / batchSize

	for batch := 0; batch < numBatches; batch++ {
		wg.Add(1)
		go func(batchIndex int) {
			defer wg.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			startTime := time.Now()

			// 构建批次任务
			start := batchIndex * batchSize
			end := start + batchSize
			if end > count {
				end = count
			}

			tasks := make([]model.CreateTaskRequest, end-start)
			for i := range tasks {
				tasks[i] = model.CreateTaskRequest{
					Name:    fmt.Sprintf("optimized-once-task-%d", start+i),
					URL:     "http://localhost:3000/test",
					Type:    model.TaskTypeOnce,
					Timeout: 30000,
				}
			}

			successCount, err := createTaskBatch(tasks)
			if err != nil {
				atomic.AddInt64(&metrics.FailureCount, int64(len(tasks)))
				return
			}

			atomic.AddInt64(&metrics.SuccessCount, int64(successCount))
			if successCount < len(tasks) {
				atomic.AddInt64(&metrics.FailureCount, int64(len(tasks)-successCount))
			}

			// 采样延迟
			if batchIndex%10 == 0 {
				latency := time.Since(startTime)
				metrics.RecordLatency(latency)
			}
		}(batch)

		// 每创建1000个任务打印进度
		if ((batch+1)*batchSize)%10000 == 0 {
			fmt.Printf("已创建 %d 个任务\n", (batch+1)*batchSize)
		}
	}

	wg.Wait()
	metrics.EndTime = time.Now()
	metrics.PrintResults()
}

func main() {
	fmt.Println("========================================")
	fmt.Println("  优化版性能基准测试")
	fmt.Println("========================================")
	fmt.Println("服务器地址:", baseURL)
	fmt.Println()

	// 检查服务器是否可用
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(baseURL + "/health")
	if err != nil {
		fmt.Printf("错误: 无法连接到服务器 %s: %v\n", baseURL, err)
		return
	}
	resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("错误: 服务器健康检查失败，状态码: %d\n", resp.StatusCode)
		return
	}

	fmt.Println("✓ 服务器连接成功")
	fmt.Println()

	// 优化测试配置
	batchSize := 100   // 每批100个任务
	concurrent := 50   // 并发50个批次

	// 测试1: 10万个一次性任务（使用批量API）
	TestOptimizedOnceTypeTasks(100000, batchSize, concurrent)

	fmt.Println("\n========================================")
	fmt.Println("  测试完成")
	fmt.Println("========================================")
}
