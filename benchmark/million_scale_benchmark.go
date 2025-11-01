package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"sync/atomic"
	"time"
)

const (
	baseURL = "http://localhost:3000/api"
)

type CreateTaskRequest struct {
	Name    string `json:"name"`
	URL     string `json:"url"`
	Type    string `json:"type"`
	Delay   int64  `json:"delay"`
	Timeout int64  `json:"timeout"`
}

func main() {
	fmt.Println("========================================")
	fmt.Println("  千万级任务调度系统性能测试")
	fmt.Println("========================================")
	fmt.Println()

	// 检查服务器
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(baseURL + "/health")
	if err != nil {
		fmt.Printf("错误: 无法连接到服务器: %v\n", err)
		return
	}
	resp.Body.Close()

	fmt.Println("✓ 服务器连接成功")
	fmt.Println()

	// 阶段1: 批量创建100万任务
	fmt.Println("========== 阶段1: 创建100万任务 ==========")
	createStart := time.Now()
	createTasks(1000000, 100, 1000)
	createDuration := time.Since(createStart)
	fmt.Printf("\n任务创建完成，耗时: %.2fs\n", createDuration.Seconds())
	fmt.Printf("创建吞吐量: %.2f 任务/秒\n", 1000000/createDuration.Seconds())

	// 等待任务加载到时间轮
	fmt.Println("\n等待10秒，让任务加载到时间轮...")
	time.Sleep(10 * time.Second)

	// 阶段2: 监控调度性能
	fmt.Println("\n========== 阶段2: 监控调度性能 ==========")
	monitorScheduling(60 * time.Second)

	fmt.Println("\n========================================")
	fmt.Println("  测试完成")
	fmt.Println("========================================")
}

// createTasks 批量创建任务
func createTasks(totalTasks int, batchSize int, concurrent int) {
	var successCount int64
	var failureCount int64
	var wg sync.WaitGroup
	semaphore := make(chan struct{}, concurrent)

	numBatches := (totalTasks + batchSize - 1) / batchSize

	for batch := 0; batch < numBatches; batch++ {
		wg.Add(1)
		go func(batchIndex int) {
			defer wg.Done()
			semaphore <- struct{}{}
			defer func() { <-semaphore }()

			start := batchIndex * batchSize
			end := start + batchSize
			if end > totalTasks {
				end = totalTasks
			}

			tasks := make([]CreateTaskRequest, end-start)
			
			for i := range tasks {
				// 任务在未来1-3600秒内随机执行
				delay := time.Duration(1+i%3600) * time.Second
				tasks[i] = CreateTaskRequest{
					Name:    fmt.Sprintf("perf-test-%d", start+i),
					URL:     "http://localhost:3000/test",
					Type:    "once",
					Delay:   int64(delay.Milliseconds()),
					Timeout: 5000,
				}
			}

			success, err := createTaskBatch(tasks)
			if err != nil {
				atomic.AddInt64(&failureCount, int64(len(tasks)))
				return
			}

			atomic.AddInt64(&successCount, int64(success))
			if success < len(tasks) {
				atomic.AddInt64(&failureCount, int64(len(tasks)-success))
			}
		}(batch)

		if ((batch+1)*batchSize)%100000 == 0 {
			fmt.Printf("已提交 %d 个任务\n", (batch+1)*batchSize)
		}
	}

	wg.Wait()
	fmt.Printf("\n创建结果: 成功=%d, 失败=%d\n", successCount, failureCount)
}

// createTaskBatch 批量创建任务
func createTaskBatch(tasks []CreateTaskRequest) (int, error) {
	body, err := json.Marshal(tasks)
	if err != nil {
		return 0, err
	}

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Post(baseURL+"/tasks/batch/create", "application/json", bytes.NewBuffer(body))
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("failed: status %d", resp.StatusCode)
	}

	var result struct {
		Success int `json:"success"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return 0, err
	}

	return result.Success, nil
}

// monitorScheduling 监控调度性能
func monitorScheduling(duration time.Duration) {
	fmt.Printf("监控调度性能 %v...\n\n", duration)
	
	client := &http.Client{Timeout: 5 * time.Second}
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	var lastTotal int64

	fmt.Printf("%-10s %-15s %-15s %-15s %-15s\n", "时间", "已执行", "速率(t/s)", "总任务数", "待执行")
	fmt.Println("--------------------------------------------------------------------")

	for {
		select {
		case <-time.After(duration):
			return
		case <-ticker.C:
			// 获取统计数据
			resp, err := client.Get(baseURL + "/executions/stats")
			if err != nil {
				fmt.Printf("获取统计失败: %v\n", err)
				continue
			}

			var stats struct {
				TotalExecutions int64 `json:"totalExecutions"`
			}
			if err := json.NewDecoder(resp.Body).Decode(&stats); err != nil {
				resp.Body.Close()
				continue
			}
			resp.Body.Close()

			// 获取任务总数
			respTasks, err := client.Get(baseURL + "/tasks?page=1&pageSize=1")
			if err != nil {
				continue
			}

			var taskResp struct {
				Pagination struct {
					Total int64 `json:"total"`
				} `json:"pagination"`
			}
			json.NewDecoder(respTasks.Body).Decode(&taskResp)
			respTasks.Body.Close()

			// 计算速率
			rate := float64(stats.TotalExecutions-lastTotal) / 5.0
			lastTotal = stats.TotalExecutions

			fmt.Printf("%-10s %-15d %-15.2f %-15d %-15d\n",
				time.Now().Format("15:04:05"),
				stats.TotalExecutions,
				rate,
				taskResp.Pagination.Total,
				taskResp.Pagination.Total-stats.TotalExecutions,
			)
		}
	}
}
