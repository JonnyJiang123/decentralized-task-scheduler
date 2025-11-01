package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const baseURL = "http://localhost:3000/api"

type TaskRequest struct {
	Name           string `json:"name"`
	URL            string `json:"url"`
	Type           string `json:"type"`
	Timeout        int    `json:"timeout"`
	RetryCount     int    `json:"retryCount"`
	RetryInterval  int    `json:"retryInterval"`
}

type ExecStats struct {
	TotalExecutions int64   `json:"totalExecutions"`
	SuccessCount    int64   `json:"successCount"`
	FailureCount    int64   `json:"failureCount"`
	TimeoutCount    int64   `json:"timeoutCount"`
	AvgDuration     float64 `json:"averageDuration"`
}

func runTest(taskCount int, testName string) {
	fmt.Printf("\n========================================\n")
	fmt.Printf("  %s (%d 任务)\n", testName, taskCount)
	fmt.Printf("========================================\n\n")

	// 检查连接
	resp, err := http.Get(baseURL + "/tasks?page=1&pageSize=1")
	if err != nil {
		fmt.Printf("❌ 服务器连接失败: %v\n", err)
		return
	}
	resp.Body.Close()

	// 获取初始统计
	var initialStats ExecStats
	resp2, _ := http.Get(baseURL + "/executions/stats")
	json.NewDecoder(resp2.Body).Decode(&initialStats)
	resp2.Body.Close()
	fmt.Printf("初始已执行: %d\n\n", initialStats.TotalExecutions)

	// 创建任务
	fmt.Printf("创建 %d 个任务...\n", taskCount)
	startCreate := time.Now()
	
	batchSize := 100
	if taskCount < 100 {
		batchSize = taskCount
	}
	
	successCount := 0
	for i := 0; i < taskCount; i += batchSize {
		end := i + batchSize
		if end > taskCount {
			end = taskCount
		}
		
		// 构建批次
		tasks := make([]TaskRequest, end-i)
		for j := 0; j < end-i; j++ {
			tasks[j] = TaskRequest{
				Name:          fmt.Sprintf("test-%s-%d", testName, i+j),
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
			fmt.Printf("批次创建失败: %v\n", err)
			continue
		}

		var result map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&result)
		resp.Body.Close()

		if success, ok := result["success"].(float64); ok {
			successCount += int(success)
		}
		
		// 避免过快，给服务器喘息时间
		time.Sleep(50 * time.Millisecond)
	}

	createDuration := time.Since(startCreate)
	fmt.Printf("✓ 创建完成: %d/%d (%.2fs, %.0f tasks/s)\n\n",
		successCount, taskCount,
		createDuration.Seconds(),
		float64(successCount)/createDuration.Seconds())

	if successCount < taskCount {
		fmt.Printf("⚠️  部分任务创建失败\n\n")
	}

	// 监控执行
	fmt.Println("监控调度执行...")
	fmt.Println("时间      已执行    速率(t/s)  进度")
	fmt.Println("----------------------------------------")

	monitorStart := time.Now()
	lastExecuted := initialStats.TotalExecutions
	lastCheckTime := monitorStart
	
	maxWait := 120 * time.Second
	if taskCount > 10000 {
		maxWait = 300 * time.Second
	}

	for {
		time.Sleep(3 * time.Second)
		
		resp3, err := http.Get(baseURL + "/executions/stats")
		if err != nil {
			fmt.Printf("获取统计失败: %v\n", err)
			continue
		}

		var stats ExecStats
		json.NewDecoder(resp3.Body).Decode(&stats)
		resp3.Body.Close()

		now := time.Now()
		elapsed := now.Sub(lastCheckTime).Seconds()
		executed := stats.TotalExecutions - initialStats.TotalExecutions
		rate := float64(stats.TotalExecutions-lastExecuted) / elapsed
		progress := float64(executed) / float64(successCount) * 100

		fmt.Printf("%s  %-10d %-10.1f %.1f%%\n",
			now.Format("15:04:05"),
			executed,
			rate,
			progress)

		lastExecuted = stats.TotalExecutions
		lastCheckTime = now

		// 完成检测
		if executed >= int64(successCount) {
			fmt.Println("\n✓ 所有任务执行完成")
			break
		}

		// 超时检测
		if time.Since(monitorStart) > maxWait {
			fmt.Println("\n⚠️  监控超时")
			break
		}
	}

	// 最终统计
	resp4, _ := http.Get(baseURL + "/executions/stats")
	var finalStats ExecStats
	json.NewDecoder(resp4.Body).Decode(&finalStats)
	resp4.Body.Close()

	totalDuration := time.Since(monitorStart)
	newExecutions := finalStats.TotalExecutions - initialStats.TotalExecutions

	fmt.Println("\n----------------------------------------")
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
	
	if successRate >= 100.0 {
		fmt.Println("✅ 测试通过")
	} else if successRate >= 99.0 {
		fmt.Println("⚠️  接近通过")
	} else {
		fmt.Println("❌ 测试失败")
	}
}

func main() {
	fmt.Println("========================================")
	fmt.Println("  渐进式调度性能测试")
	fmt.Println("========================================")
	
	// 测试计划
	tests := []struct {
		count int
		name  string
	}{
		{1000, "1K"},
		{5000, "5K"},
		{10000, "10K"},
		{50000, "50K"},
		{100000, "100K"},
	}

	for _, test := range tests {
		runTest(test.count, test.name)
		
		// 测试间隔
		fmt.Println("\n等待5秒后进行下一轮测试...")
		time.Sleep(5 * time.Second)
	}

	fmt.Println("\n========================================")
	fmt.Println("  所有测试完成")
	fmt.Println("========================================")
}
