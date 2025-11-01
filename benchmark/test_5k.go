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
	baseURL    = "http://localhost:3000"
	taskCount  = 5000
	batchSize  = 100
	numWorkers = 20
)

type TaskRequest struct {
	Name        string                 `json:"name"`
	Type        string                 `json:"type"`
	Schedule    string                 `json:"schedule,omitempty"`
	URL         string                 `json:"url"`
	Method      string                 `json:"method"`
	Headers     map[string]string      `json:"headers"`
	Body        map[string]interface{} `json:"body"`
	Timeout     int                    `json:"timeout"`
	RetryPolicy struct {
		MaxRetries  int `json:"maxRetries"`
		RetryDelay  int `json:"retryDelay"`
		BackoffRate int `json:"backoffRate"`
	} `json:"retryPolicy"`
	ExecuteAt *time.Time `json:"executeAt,omitempty"`
}

func main() {
	fmt.Println("========================================")
	fmt.Println("  5K任务测试")
	fmt.Println("========================================\n")

	// 获取初始执行数
	initialStats := getStats()
	fmt.Printf("初始执行数: %d\n\n", initialStats["totalExecutions"])

	// 创建任务
	fmt.Printf("创建 %d 个任务...\n", taskCount)
	startCreate := time.Now()
	successCount := createTasks()
	createDuration := time.Since(startCreate)
	
	createThroughput := float64(successCount) / createDuration.Seconds()
	fmt.Printf("✓ 创建完成: %d/%d (%.2fs, %.0f tasks/s)\n\n",
		successCount, taskCount, createDuration.Seconds(), createThroughput)

	if successCount < taskCount {
		fmt.Printf("⚠️  创建失败: %d 个任务\n\n", taskCount-successCount)
	}

	// 监控执行
	fmt.Println("监控调度执行（60秒）...")
	fmt.Println("时间      已执行    速率")
	fmt.Println("--------------------------------")

	startMonitor := time.Now()
	lastExecuted := 0
	lastTime := time.Now()

	for i := 0; i < 12; i++ { // 每5秒检查一次，共60秒
		time.Sleep(5 * time.Second)
		
		stats := getStats()
		currentExecuted := stats["totalExecutions"].(float64) - initialStats["totalExecutions"].(float64)
		elapsed := time.Since(lastTime).Seconds()
		rate := (currentExecuted - float64(lastExecuted)) / elapsed

		fmt.Printf("%s  %-10.0f %.1f/s\n",
			time.Now().Format("15:04:05"),
			currentExecuted,
			rate,
		)

		if currentExecuted >= float64(successCount) {
			fmt.Println("\n✓ 所有任务执行完成")
			break
		}

		lastExecuted = int(currentExecuted)
		lastTime = time.Now()
	}

	// 最终统计
	monitorDuration := time.Since(startMonitor)
	finalStats := getStats()
	totalExecuted := finalStats["totalExecutions"].(float64) - initialStats["totalExecutions"].(float64)
	throughput := totalExecuted / monitorDuration.Seconds()

	fmt.Println("\n========================================")
	fmt.Printf("创建: %d\n", successCount)
	fmt.Printf("执行: %.0f (成功:%.0f, 失败:%.0f)\n",
		totalExecuted,
		finalStats["successExecutions"],
		finalStats["failedExecutions"])
	fmt.Printf("调度耗时: %.2fs\n", monitorDuration.Seconds())
	fmt.Printf("吞吐量: %.1f tasks/s\n", throughput)
	fmt.Printf("完成率: %.1f%%\n", totalExecuted/float64(successCount)*100)
	
	if totalExecuted >= float64(successCount)*0.99 {
		fmt.Println("✅ 测试通过")
	} else {
		fmt.Println("⚠️  测试未完全通过")
	}
	fmt.Println("========================================")
}

func createTasks() int {
	var successCount int32
	
	// Worker pool
	taskChan := make(chan int, numWorkers*2)
	var wg sync.WaitGroup

	// 启动workers
	for i := 0; i < numWorkers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for taskNum := range taskChan {
				if createTask(taskNum) {
					atomic.AddInt32(&successCount, 1)
				}
			}
		}()
	}

	// 发送任务
	go func() {
		for i := 0; i < taskCount; i++ {
			taskChan <- i
		}
		close(taskChan)
	}()

	wg.Wait()
	return int(successCount)
}

func createTask(num int) bool {
	req := TaskRequest{
		Name:   fmt.Sprintf("5K测试-%d", num),
		Type:   "once",
		URL:    "http://localhost:3000/test",
		Method: "POST",
		Headers: map[string]string{
			"Content-Type": "application/json",
		},
		Body: map[string]interface{}{
			"message": fmt.Sprintf("Test task %d", num),
			"number":  num,
		},
		Timeout: 5,
	}

	req.RetryPolicy.MaxRetries = 0
	req.RetryPolicy.RetryDelay = 1000
	req.RetryPolicy.BackoffRate = 2

	// 立即执行
	executeAt := time.Now()
	req.ExecuteAt = &executeAt

	data, _ := json.Marshal(req)
	
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Post(baseURL+"/api/tasks", "application/json", bytes.NewReader(data))
	if err != nil {
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusOK || resp.StatusCode == http.StatusCreated
}

func getStats() map[string]interface{} {
	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(baseURL + "/api/executions/stats")
	if err != nil {
		return map[string]interface{}{
			"totalExecutions":   0.0,
			"successExecutions": 0.0,
			"failedExecutions":  0.0,
		}
	}
	defer resp.Body.Close()

	var stats map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&stats)
	return stats
}
