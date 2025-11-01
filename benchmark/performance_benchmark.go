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
	TotalTasks     int64
	SuccessCount   int64
	FailureCount   int64
	StartTime      time.Time
	EndTime        time.Time
	Latencies      []time.Duration
	mu             sync.Mutex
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

	// 排序延迟数组
	latencies := make([]time.Duration, len(m.Latencies))
	copy(latencies, m.Latencies)
	
	// 简单冒泡排序（对于大数据集应使用更高效的排序算法）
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

// createTask 创建任务
func createTask(taskReq model.CreateTaskRequest) (string, error) {
	body, err := json.Marshal(taskReq)
	if err != nil {
		return "", err
	}

	client := &http.Client{
		Timeout: 30 * time.Second,
	}

	resp, err := client.Post(baseURL+"/tasks", "application/json", bytes.NewBuffer(body))
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("failed to create task: status %d", resp.StatusCode)
	}

	var task model.Task
	if err := json.NewDecoder(resp.Body).Decode(&task); err != nil {
		return "", err
	}

	return task.ID, nil
}

// deleteTask 删除任务
func deleteTask(taskID string) error {
	client := &http.Client{Timeout: 30 * time.Second}
	req, err := http.NewRequest("DELETE", baseURL+"/tasks/"+taskID, nil)
	if err != nil {
		return err
	}

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	return nil
}

// TestOnceTypeTasks 测试一次性任务
func TestOnceTypeTasks(count int, concurrent int) {
	fmt.Printf("\n========== 测试一次性任务 (once) ==========\n")
	fmt.Printf("任务数量: %d, 并发数: %d\n", count, concurrent)

	metrics := &PerformanceMetrics{
		TotalTasks: int64(count),
		Latencies:  make([]time.Duration, 0, count/100), // 采样1%
	}

	metrics.StartTime = time.Now()

	var wg sync.WaitGroup
	semaphore := make(chan struct{}, concurrent)
	taskIDs := make([]string, count)
	var taskIDsMu sync.Mutex

	for i := 0; i < count; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			startTime := time.Now()
			
			taskReq := model.CreateTaskRequest{
				Name:    fmt.Sprintf("once-task-%d", index),
				URL:     "http://localhost:3000/test",
				Type:    model.TaskTypeOnce,
				Timeout: 30000,
			}

			taskID, err := createTask(taskReq)
			if err != nil {
				atomic.AddInt64(&metrics.FailureCount, 1)
				return
			}

			atomic.AddInt64(&metrics.SuccessCount, 1)

			// 保存taskID用于后续清理
			taskIDsMu.Lock()
			taskIDs[index] = taskID
			taskIDsMu.Unlock()

			// 采样延迟（每100个采样1个）
			if index%100 == 0 {
				latency := time.Since(startTime)
				metrics.RecordLatency(latency)
			}
		}(i)

		// 每创建1万个任务打印一次进度
		if (i+1)%10000 == 0 {
			fmt.Printf("已创建 %d 个任务\n", i+1)
		}
	}

	wg.Wait()
	metrics.EndTime = time.Now()
	metrics.PrintResults()

	// 清理任务
	fmt.Println("\n清理测试任务...")
	cleanupTasks(taskIDs, concurrent)
}

// TestDelayedTypeTasks 测试延迟任务
func TestDelayedTypeTasks(count int, concurrent int) {
	fmt.Printf("\n========== 测试延迟任务 (delayed) ==========\n")
	fmt.Printf("任务数量: %d, 并发数: %d\n", count, concurrent)

	metrics := &PerformanceMetrics{
		TotalTasks: int64(count),
		Latencies:  make([]time.Duration, 0, count/100),
	}

	metrics.StartTime = time.Now()

	var wg sync.WaitGroup
	semaphore := make(chan struct{}, concurrent)
	taskIDs := make([]string, count)
	var taskIDsMu sync.Mutex

	for i := 0; i < count; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			startTime := time.Now()
			
			taskReq := model.CreateTaskRequest{
				Name:    fmt.Sprintf("delayed-task-%d", index),
				URL:     "http://localhost:3000/test",
				Type:    model.TaskTypeDelayed,
				Delay:   int64(1000 + (index % 5000)), // 1-6秒的延迟
				Timeout: 30000,
			}

			taskID, err := createTask(taskReq)
			if err != nil {
				atomic.AddInt64(&metrics.FailureCount, 1)
				return
			}

			atomic.AddInt64(&metrics.SuccessCount, 1)

			taskIDsMu.Lock()
			taskIDs[index] = taskID
			taskIDsMu.Unlock()

			if index%100 == 0 {
				latency := time.Since(startTime)
				metrics.RecordLatency(latency)
			}
		}(i)

		if (i+1)%10000 == 0 {
			fmt.Printf("已创建 %d 个任务\n", i+1)
		}
	}

	wg.Wait()
	metrics.EndTime = time.Now()
	metrics.PrintResults()

	fmt.Println("\n清理测试任务...")
	cleanupTasks(taskIDs, concurrent)
}

// TestPeriodicTypeTasks 测试周期任务
func TestPeriodicTypeTasks(count int, concurrent int) {
	fmt.Printf("\n========== 测试周期任务 (periodic) ==========\n")
	fmt.Printf("任务数量: %d, 并发数: %d\n", count, concurrent)

	metrics := &PerformanceMetrics{
		TotalTasks: int64(count),
		Latencies:  make([]time.Duration, 0, count/100),
	}

	metrics.StartTime = time.Now()

	var wg sync.WaitGroup
	semaphore := make(chan struct{}, concurrent)
	taskIDs := make([]string, count)
	var taskIDsMu sync.Mutex

	for i := 0; i < count; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			startTime := time.Now()
			
			taskReq := model.CreateTaskRequest{
				Name:     fmt.Sprintf("periodic-task-%d", index),
				URL:      "http://localhost:3000/test",
				Type:     model.TaskTypePeriodic,
				Interval: int64(60000 + (index % 300000)), // 1-6分钟间隔
				Timeout:  30000,
			}

			taskID, err := createTask(taskReq)
			if err != nil {
				atomic.AddInt64(&metrics.FailureCount, 1)
				return
			}

			atomic.AddInt64(&metrics.SuccessCount, 1)

			taskIDsMu.Lock()
			taskIDs[index] = taskID
			taskIDsMu.Unlock()

			if index%100 == 0 {
				latency := time.Since(startTime)
				metrics.RecordLatency(latency)
			}
		}(i)

		if (i+1)%10000 == 0 {
			fmt.Printf("已创建 %d 个任务\n", i+1)
		}
	}

	wg.Wait()
	metrics.EndTime = time.Now()
	metrics.PrintResults()

	fmt.Println("\n清理测试任务...")
	cleanupTasks(taskIDs, concurrent)
}

// TestCronTypeTasks 测试Cron任务
func TestCronTypeTasks(count int, concurrent int) {
	fmt.Printf("\n========== 测试Cron任务 (cron) ==========\n")
	fmt.Printf("任务数量: %d, 并发数: %d\n", count, concurrent)

	metrics := &PerformanceMetrics{
		TotalTasks: int64(count),
		Latencies:  make([]time.Duration, 0, count/100),
	}

	// 预定义的cron表达式列表
	cronExpressions := []string{
		"*/5 * * * *",  // 每5分钟
		"*/10 * * * *", // 每10分钟
		"*/15 * * * *", // 每15分钟
		"0 * * * *",    // 每小时
		"0 */2 * * *",  // 每2小时
		"0 0 * * *",    // 每天0点
	}

	metrics.StartTime = time.Now()

	var wg sync.WaitGroup
	semaphore := make(chan struct{}, concurrent)
	taskIDs := make([]string, count)
	var taskIDsMu sync.Mutex

	for i := 0; i < count; i++ {
		wg.Add(1)
		go func(index int) {
			defer wg.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			startTime := time.Now()
			
			taskReq := model.CreateTaskRequest{
				Name:           fmt.Sprintf("cron-task-%d", index),
				URL:            "http://localhost:3000/test",
				Type:           model.TaskTypeCron,
				CronExpression: cronExpressions[index%len(cronExpressions)],
				Timeout:        30000,
			}

			taskID, err := createTask(taskReq)
			if err != nil {
				atomic.AddInt64(&metrics.FailureCount, 1)
				return
			}

			atomic.AddInt64(&metrics.SuccessCount, 1)

			taskIDsMu.Lock()
			taskIDs[index] = taskID
			taskIDsMu.Unlock()

			if index%100 == 0 {
				latency := time.Since(startTime)
				metrics.RecordLatency(latency)
			}
		}(i)

		if (i+1)%10000 == 0 {
			fmt.Printf("已创建 %d 个任务\n", i+1)
		}
	}

	wg.Wait()
	metrics.EndTime = time.Now()
	metrics.PrintResults()

	fmt.Println("\n清理测试任务...")
	cleanupTasks(taskIDs, concurrent)
}

// TestMixedTypeTasks 测试混合类型任务
func TestMixedTypeTasks(totalCount int, concurrent int) {
	fmt.Printf("\n========== 测试混合类型任务 ==========\n")
	fmt.Printf("总任务数: %d, 并发数: %d\n", totalCount, concurrent)

	// 任务类型分布
	taskDistribution := map[string]int{
		"once":     totalCount * 50 / 100, // 50%
		"delayed":  totalCount * 30 / 100, // 30%
		"periodic": totalCount * 15 / 100, // 15%
		"cron":     totalCount * 5 / 100,  // 5%
	}

	fmt.Printf("任务分布: once=%d, delayed=%d, periodic=%d, cron=%d\n",
		taskDistribution["once"],
		taskDistribution["delayed"],
		taskDistribution["periodic"],
		taskDistribution["cron"])

	metrics := &PerformanceMetrics{
		TotalTasks: int64(totalCount),
		Latencies:  make([]time.Duration, 0, totalCount/100),
	}

	metrics.StartTime = time.Now()

	var wg sync.WaitGroup
	semaphore := make(chan struct{}, concurrent)
	taskIDs := make([]string, totalCount)
	var taskIDsMu sync.Mutex

	index := 0

	// 创建once任务
	for i := 0; i < taskDistribution["once"]; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			startTime := time.Now()
			taskReq := model.CreateTaskRequest{
				Name:    fmt.Sprintf("mixed-once-%d", idx),
				URL:     "http://localhost:3000/test",
				Type:    model.TaskTypeOnce,
				Timeout: 30000,
			}

			taskID, err := createTask(taskReq)
			if err != nil {
				atomic.AddInt64(&metrics.FailureCount, 1)
				return
			}

			atomic.AddInt64(&metrics.SuccessCount, 1)
			taskIDsMu.Lock()
			taskIDs[idx] = taskID
			taskIDsMu.Unlock()

			if idx%100 == 0 {
				metrics.RecordLatency(time.Since(startTime))
			}
		}(index)
		index++
	}

	// 创建delayed任务
	for i := 0; i < taskDistribution["delayed"]; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			startTime := time.Now()
			taskReq := model.CreateTaskRequest{
				Name:    fmt.Sprintf("mixed-delayed-%d", idx),
				URL:     "http://localhost:3000/test",
				Type:    model.TaskTypeDelayed,
				Delay:   int64(1000 + (idx % 5000)),
				Timeout: 30000,
			}

			taskID, err := createTask(taskReq)
			if err != nil {
				atomic.AddInt64(&metrics.FailureCount, 1)
				return
			}

			atomic.AddInt64(&metrics.SuccessCount, 1)
			taskIDsMu.Lock()
			taskIDs[idx] = taskID
			taskIDsMu.Unlock()

			if idx%100 == 0 {
				metrics.RecordLatency(time.Since(startTime))
			}
		}(index)
		index++
	}

	// 创建periodic任务
	for i := 0; i < taskDistribution["periodic"]; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			startTime := time.Now()
			taskReq := model.CreateTaskRequest{
				Name:     fmt.Sprintf("mixed-periodic-%d", idx),
				URL:      "http://localhost:3000/test",
				Type:     model.TaskTypePeriodic,
				Interval: int64(60000 + (idx % 300000)),
				Timeout:  30000,
			}

			taskID, err := createTask(taskReq)
			if err != nil {
				atomic.AddInt64(&metrics.FailureCount, 1)
				return
			}

			atomic.AddInt64(&metrics.SuccessCount, 1)
			taskIDsMu.Lock()
			taskIDs[idx] = taskID
			taskIDsMu.Unlock()

			if idx%100 == 0 {
				metrics.RecordLatency(time.Since(startTime))
			}
		}(index)
		index++
	}

	// 创建cron任务
	cronExpressions := []string{"*/5 * * * *", "*/10 * * * *", "*/15 * * * *", "0 * * * *"}
	for i := 0; i < taskDistribution["cron"]; i++ {
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			startTime := time.Now()
			taskReq := model.CreateTaskRequest{
				Name:           fmt.Sprintf("mixed-cron-%d", idx),
				URL:            "http://localhost:3000/test",
				Type:           model.TaskTypeCron,
				CronExpression: cronExpressions[idx%len(cronExpressions)],
				Timeout:        30000,
			}

			taskID, err := createTask(taskReq)
			if err != nil {
				atomic.AddInt64(&metrics.FailureCount, 1)
				return
			}

			atomic.AddInt64(&metrics.SuccessCount, 1)
			taskIDsMu.Lock()
			taskIDs[idx] = taskID
			taskIDsMu.Unlock()

			if idx%100 == 0 {
				metrics.RecordLatency(time.Since(startTime))
			}
		}(index)
		index++
	}

	wg.Wait()
	metrics.EndTime = time.Now()
	metrics.PrintResults()

	fmt.Println("\n清理测试任务...")
	cleanupTasks(taskIDs, concurrent)
}

// cleanupTasks 清理任务
func cleanupTasks(taskIDs []string, concurrent int) {
	var wg sync.WaitGroup
	semaphore := make(chan struct{}, concurrent)
	successCount := 0
	var mu sync.Mutex

	for _, taskID := range taskIDs {
		if taskID == "" {
			continue
		}

		wg.Add(1)
		go func(id string) {
			defer wg.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			if err := deleteTask(id); err == nil {
				mu.Lock()
				successCount++
				mu.Unlock()
			}
		}(taskID)
	}

	wg.Wait()
	fmt.Printf("清理完成，删除了 %d 个任务\n", successCount)
}

func main() {
	fmt.Println("========================================")
	fmt.Println("  千万级任务调度性能基准测试")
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

	// 并发数设置（降低并发避免数据库锁竞争）
	concurrent := 100

	// 测试1: 1万个一次性任务（快速测试）
	TestOnceTypeTasks(10000, concurrent)

	// 测试2: 5千个延迟任务
	TestDelayedTypeTasks(5000, concurrent)

	// 测试3: 3千个周期任务
	TestPeriodicTypeTasks(3000, concurrent)

	// 测试4: 1千个Cron任务
	TestCronTypeTasks(1000, concurrent)

	// 测试5: 1万个混合类型任务
	TestMixedTypeTasks(10000, concurrent)

	fmt.Println("\n========================================")
	fmt.Println("  所有测试完成")
	fmt.Println("========================================")
}
