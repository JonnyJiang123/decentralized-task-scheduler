package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const (
	baseURL   = "http://localhost:3000/api"
	taskCount = 1000
	batchSize = 100
)

type TaskRequest struct {
	Name          string `json:"name"`
	URL           string `json:"url"`
	Type          string `json:"type"`
	Timeout       int    `json:"timeout"`
	RetryCount    int    `json:"retryCount"`
	RetryInterval int    `json:"retryInterval"`
}

type ExecStats struct {
	TotalExecutions int64 `json:"totalExecutions"`
	SuccessCount    int64 `json:"successCount"`
	FailureCount    int64 `json:"failureCount"`
	TimeoutCount    int64 `json:"timeoutCount"`
}

func main() {
	fmt.Printf("========================================\n")
	fmt.Printf("  1K任务快速验证测试\n")
	fmt.Printf("========================================\n\n")

	// 初始统计
	resp, _ := http.Get(baseURL + "/executions/stats")
	var initialStats ExecStats
	json.NewDecoder(resp.Body).Decode(&initialStats)
	resp.Body.Close()
	fmt.Printf("初始执行数: %d\n\n", initialStats.TotalExecutions)

	// 创建1000个任务
	fmt.Printf("创建 %d 个任务...\n", taskCount)
	startCreate := time.Now()

	tasks := make([]TaskRequest, taskCount)
	for i := 0; i < taskCount; i++ {
		tasks[i] = TaskRequest{
			Name:          fmt.Sprintf("test-1k-%d", i),
			URL:           "http://localhost:3000/test",
			Type:          "once",
			Timeout:       5000,
			RetryCount:    3,
			RetryInterval: 1000,
		}
	}

	// 分10批创建
	successCount := 0
	for i := 0; i < taskCount; i += batchSize {
		end := i + batchSize
		batch := tasks[i:end]

		body, _ := json.Marshal(batch)
		resp, err := http.Post(
			baseURL+"/tasks/batch/create",
			"application/json",
			bytes.NewBuffer(body),
		)

		if err != nil {
			fmt.Printf("批次 %d 失败: %v\n", i/batchSize, err)
			continue
		}

		var result map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&result)
		resp.Body.Close()

		if success, ok := result["success"].(float64); ok {
			successCount += int(success)
		}
	}

	createDuration := time.Since(startCreate)
	fmt.Printf("✓ 创建完成: %d/%d (%.2fs, %.0f tasks/s)\n\n",
		successCount, taskCount,
		createDuration.Seconds(),
		float64(successCount)/createDuration.Seconds())

	// 监控30秒
	fmt.Println("监控调度执行（30秒）...")
	fmt.Println("时间      已执行    速率")
	fmt.Println("--------------------------------")

	monitorStart := time.Now()
	lastExecuted := initialStats.TotalExecutions
	lastCheckTime := monitorStart

	for i := 0; i < 10; i++ {
		time.Sleep(3 * time.Second)

		resp, err := http.Get(baseURL + "/executions/stats")
		if err != nil {
			continue
		}

		var stats ExecStats
		json.NewDecoder(resp.Body).Decode(&stats)
		resp.Body.Close()

		elapsed := time.Since(lastCheckTime).Seconds()
		executed := stats.TotalExecutions - initialStats.TotalExecutions
		rate := float64(stats.TotalExecutions-lastExecuted) / elapsed

		fmt.Printf("%s  %-10d %.1f/s\n",
			time.Now().Format("15:04:05"),
			executed,
			rate)

		lastExecuted = stats.TotalExecutions
		lastCheckTime = time.Now()

		if executed >= int64(successCount) {
			fmt.Println("\n✓ 所有任务执行完成")
			break
		}
	}

	// 最终统计
	resp2, _ := http.Get(baseURL + "/executions/stats")
	var finalStats ExecStats
	json.NewDecoder(resp2.Body).Decode(&finalStats)
	resp2.Body.Close()

	totalDuration := time.Since(monitorStart)
	newExecutions := finalStats.TotalExecutions - initialStats.TotalExecutions

	fmt.Println("\n========================================")
	fmt.Printf("创建: %d\n", successCount)
	fmt.Printf("执行: %d (成功:%d, 失败:%d, 超时:%d)\n",
		newExecutions,
		finalStats.SuccessCount,
		finalStats.FailureCount,
		finalStats.TimeoutCount)
	fmt.Printf("调度耗时: %.2fs\n", totalDuration.Seconds())
	fmt.Printf("吞吐量: %.1f tasks/s\n", float64(newExecutions)/totalDuration.Seconds())

	successRate := float64(newExecutions) / float64(successCount) * 100
	fmt.Printf("完成率: %.1f%%\n", successRate)

	if newExecutions >= int64(successCount) {
		fmt.Println("✅ 测试通过")
	} else {
		fmt.Printf("⚠️  未完成任务: %d\n", successCount-int(newExecutions))
	}
	fmt.Println("========================================")
}
