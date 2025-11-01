package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	"github.com/jonnyjiang/decentralized-task-scheduler/internal/model"
)

const baseURL = "http://localhost:3000/api"

func main() {
	fmt.Println("========================================")
	fmt.Println("  调度性能快速测试 (1万任务)")
	fmt.Println("========================================\n")

	client := &http.Client{Timeout: 5 * time.Second}
	resp, err := client.Get(baseURL + "/health")
	if err != nil {
		fmt.Printf("错误: 无法连接到服务器: %v\n", err)
		return
	}
	resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		fmt.Printf("错误: 服务器健康检查失败\n")
		return
	}

	fmt.Println("✓ 服务器连接成功\n")

	// 获取初始执行统计
	var initialStats struct {
		TotalExecutions int64 `json:"totalExecutions"`
	}
	resp2, _ := http.Get(baseURL + "/executions/stats")
	json.NewDecoder(resp2.Body).Decode(&initialStats)
	resp2.Body.Close()

	fmt.Printf("初始已执行任务数: %d\n\n", initialStats.TotalExecutions)

	// 创建10000个任务（批量）
	taskCount := 10000
	batchSize := 100
	numBatches := taskCount / batchSize

	fmt.Printf("创建 %d 个任务（每批 %d 个）...\n", taskCount, batchSize)
	startCreate := time.Now()

	successCount := 0
	for i := 0; i < numBatches; i++ {
		tasks := make([]model.CreateTaskRequest, batchSize)
		for j := 0; j < batchSize; j++ {
			taskIdx := i*batchSize + j
			tasks[j] = model.CreateTaskRequest{
				Name:    fmt.Sprintf("quick-test-%d", taskIdx),
				URL:     "http://localhost:3000/test",
				Type:    model.TaskTypeOnce,
				Timeout: 5000,
			}
		}

		body, _ := json.Marshal(tasks)
		resp, err := http.Post(baseURL+"/tasks/batch/create", "application/json", bytes.NewBuffer(body))
		if err == nil && resp.StatusCode == http.StatusOK {
			var result struct {
				Success int `json:"success"`
			}
			json.NewDecoder(resp.Body).Decode(&result)
			successCount += result.Success
			resp.Body.Close()
		}

		if (i+1)%10 == 0 {
			fmt.Printf("  已提交 %d 个任务\n", (i+1)*batchSize)
		}
	}

	createDuration := time.Since(startCreate)
	fmt.Printf("\n✓ 任务创建完成\n")
	fmt.Printf("  成功: %d, 耗时: %.2fs, 吞吐量: %.2f 任务/秒\n\n",
		successCount, createDuration.Seconds(), float64(successCount)/createDuration.Seconds())

	// 等待调度器处理
	fmt.Println("监控调度执行（60秒）...\n")
	fmt.Println("时间         已执行       速率(t/s)     待执行")
	fmt.Println("------------------------------------------------")

	monitorStart := time.Now()
	lastExecuted := initialStats.TotalExecutions
	lastCheckTime := monitorStart

	for time.Since(monitorStart) < 60*time.Second {
		resp, err := http.Get(baseURL + "/executions/stats")
		if err != nil {
			time.Sleep(5 * time.Second)
			continue
		}

		var stats struct {
			TotalExecutions int64 `json:"totalExecutions"`
		}
		json.NewDecoder(resp.Body).Decode(&stats)
		resp.Body.Close()

		now := time.Now()
		elapsed := now.Sub(lastCheckTime).Seconds()
		executed := stats.TotalExecutions - initialStats.TotalExecutions
		rate := float64(stats.TotalExecutions-lastExecuted) / elapsed

		remaining := successCount - int(executed)
		if remaining < 0 {
			remaining = 0
		}

		fmt.Printf("%s   %-12d %-13.2f %-12d\n",
			now.Format("15:04:05"),
			executed,
			rate,
			remaining)

		lastExecuted = stats.TotalExecutions
		lastCheckTime = now

		// 如果全部执行完成，提前退出
		if remaining == 0 {
			fmt.Println("\n✓ 所有任务执行完成！")
			break
		}

		time.Sleep(5 * time.Second)
	}

	// 最终统计
	resp, _ = http.Get(baseURL + "/executions/stats")
	var finalStats struct {
		TotalExecutions int64   `json:"totalExecutions"`
		SuccessCount    int64   `json:"successCount"`
		FailureCount    int64   `json:"failureCount"`
		TimeoutCount    int64   `json:"timeoutCount"`
		AvgDuration     float64 `json:"averageDuration"`
	}
	json.NewDecoder(resp.Body).Decode(&finalStats)
	resp.Body.Close()

	totalDuration := time.Since(monitorStart)
	newExecutions := finalStats.TotalExecutions - initialStats.TotalExecutions

	fmt.Println("\n========================================")
	fmt.Println("  测试结果汇总")
	fmt.Println("========================================")
	fmt.Printf("总任务数: %d\n", taskCount)
	fmt.Printf("已执行: %d (成功:%d, 失败:%d, 超时:%d)\n",
		newExecutions,
		finalStats.SuccessCount,
		finalStats.FailureCount,
		finalStats.TimeoutCount)
	fmt.Printf("调度耗时: %.2fs\n", totalDuration.Seconds())
	fmt.Printf("调度吞吐量: %.2f 任务/秒\n", float64(newExecutions)/totalDuration.Seconds())
	fmt.Printf("平均执行时长: %.2fms\n", finalStats.AvgDuration)
	fmt.Println("========================================")
}
