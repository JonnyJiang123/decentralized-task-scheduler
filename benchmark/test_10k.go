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
	taskCount = 10000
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
	TotalExecutions int64   `json:"totalExecutions"`
	SuccessCount    int64   `json:"successCount"`
	FailureCount    int64   `json:"failureCount"`
	TimeoutCount    int64   `json:"timeoutCount"`
	AvgDuration     float64 `json:"averageDuration"`
}

func main() {
	fmt.Printf("========================================\n")
	fmt.Printf("  10K任务调度性能测试（优化版）\n")
	fmt.Printf("========================================\n\n")

	// 连接检查
	_, err := http.Get(baseURL + "/tasks?page=1&pageSize=1")
	if err != nil {
		fmt.Printf("❌ 无法连接服务器: %v\n", err)
		return
	}
	fmt.Println("✓ 服务器连接正常\n")

	// 初始统计
	var initialStats ExecStats
	resp, _ := http.Get(baseURL + "/executions/stats")
	json.NewDecoder(resp.Body).Decode(&initialStats)
	resp.Body.Close()
	fmt.Printf("初始执行数: %d\n\n", initialStats.TotalExecutions)

	// 创建任务
	fmt.Printf("创建 %d 个任务（批量: %d）...\n", taskCount, batchSize)
	startCreate := time.Now()
	successCount := 0

	for i := 0; i < taskCount; i += batchSize {
		tasks := make([]TaskRequest, batchSize)
		for j := 0; j < batchSize; j++ {
			tasks[j] = TaskRequest{
				Name:          fmt.Sprintf("test-10k-%d", i+j),
				URL:           "http://localhost:3000/test",
				Type:          "once",
				Timeout:       5000,
				RetryCount:    3,
				RetryInterval: 1000,
			}
		}

		body, _ := json.Marshal(tasks)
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

		if (i+batchSize)%1000 == 0 {
			fmt.Printf("  已创建 %d/%d\n", i+batchSize, taskCount)
		}
	}

	createDuration := time.Since(startCreate)
	fmt.Printf("\n✓ 创建完成: %d/%d\n", successCount, taskCount)
	fmt.Printf("  耗时: %.2fs\n", createDuration.Seconds())
	fmt.Printf("  吞吐量: %.0f tasks/s\n\n", float64(successCount)/createDuration.Seconds())

	// 监控调度
	fmt.Println("监控调度执行...")
	fmt.Println("时间      已执行    速率(t/s)   进度")
	fmt.Println("------------------------------------------")

	monitorStart := time.Now()
	lastExecuted := initialStats.TotalExecutions
	lastCheckTime := monitorStart

	for {
		time.Sleep(3 * time.Second)

		resp, err := http.Get(baseURL + "/executions/stats")
		if err != nil {
			continue
		}

		var stats ExecStats
		json.NewDecoder(resp.Body).Decode(&stats)
		resp.Body.Close()

		now := time.Now()
		elapsed := now.Sub(lastCheckTime).Seconds()
		executed := stats.TotalExecutions - initialStats.TotalExecutions
		rate := float64(stats.TotalExecutions-lastExecuted) / elapsed
		progress := float64(executed) / float64(successCount) * 100

		fmt.Printf("%s  %-10d %-11.1f %.1f%%\n",
			now.Format("15:04:05"),
			executed,
			rate,
			progress)

		lastExecuted = stats.TotalExecutions
		lastCheckTime = now

		if executed >= int64(successCount) {
			break
		}

		if time.Since(monitorStart) > 180*time.Second {
			fmt.Println("\n⚠️  监控超时")
			break
		}
	}

	// 最终结果
	resp2, _ := http.Get(baseURL + "/executions/stats")
	var finalStats ExecStats
	json.NewDecoder(resp2.Body).Decode(&finalStats)
	resp2.Body.Close()

	totalDuration := time.Since(monitorStart)
	newExecutions := finalStats.TotalExecutions - initialStats.TotalExecutions

	fmt.Println("\n========================================")
	fmt.Println("  测试结果")
	fmt.Println("========================================")
	fmt.Printf("创建: %d, 执行: %d\n", successCount, newExecutions)
	fmt.Printf("成功: %d, 失败: %d, 超时: %d\n",
		finalStats.SuccessCount,
		finalStats.FailureCount,
		finalStats.TimeoutCount)
	fmt.Printf("调度耗时: %.2fs\n", totalDuration.Seconds())
	fmt.Printf("吞吐量: %.1f tasks/s\n", float64(newExecutions)/totalDuration.Seconds())
	fmt.Printf("平均执行时长: %.1fms\n", finalStats.AvgDuration)

	successRate := float64(newExecutions) / float64(successCount) * 100
	fmt.Printf("成功率: %.2f%%\n", successRate)

	if successRate >= 99.9 {
		fmt.Println("✅ 测试通过")
	} else {
		fmt.Println("❌ 测试失败")
	}
	fmt.Println("========================================")
}
