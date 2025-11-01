package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

func main() {
	baseURL := "http://localhost:3000/api"

	fmt.Println("========================================")
	fmt.Println("  调度器诊断工具")
	fmt.Println("========================================\n")

	// 1. 检查服务器连接
	resp, err := http.Get(baseURL + "/tasks?page=1&pageSize=1")
	if err != nil {
		fmt.Printf("❌ 服务器连接失败: %v\n", err)
		return
	}
	resp.Body.Close()
	fmt.Println("✓ 服务器连接正常\n")

	// 2. 检查任务统计
	type TaskResp struct {
		Pagination struct {
			Total int `json:"total"`
		} `json:"pagination"`
	}
	
	var activeResp, allResp TaskResp
	
	// 活跃任务
	resp, _ = http.Get(baseURL + "/tasks?status=active&page=1&pageSize=1")
	json.NewDecoder(resp.Body).Decode(&activeResp)
	resp.Body.Close()
	
	// 所有任务
	resp, _ = http.Get(baseURL + "/tasks?page=1&pageSize=1")
	json.NewDecoder(resp.Body).Decode(&allResp)
	resp.Body.Close()

	fmt.Printf("任务统计:\n")
	fmt.Printf("  总任务数: %d\n", allResp.Pagination.Total)
	fmt.Printf("  活跃任务: %d\n\n", activeResp.Pagination.Total)

	// 3. 检查执行统计
	type ExecStats struct {
		TotalExecutions int64   `json:"totalExecutions"`
		SuccessCount    int64   `json:"successCount"`
		FailureCount    int64   `json:"failureCount"`
		TimeoutCount    int64   `json:"timeoutCount"`
		AvgDuration     float64 `json:"averageDuration"`
	}

	var stats ExecStats
	resp, _ = http.Get(baseURL + "/executions/stats")
	json.NewDecoder(resp.Body).Decode(&stats)
	resp.Body.Close()

	fmt.Printf("执行统计:\n")
	fmt.Printf("  总执行次数: %d\n", stats.TotalExecutions)
	fmt.Printf("  成功: %d, 失败: %d, 超时: %d\n\n", stats.SuccessCount, stats.FailureCount, stats.TimeoutCount)

	// 4. 检查最早待执行任务
	type Task struct {
		Name          string     `json:"name"`
		Status        string     `json:"status"`
		NextRunAt     *time.Time `json:"nextRunAt"`
		ExecutionCount int       `json:"executionCount"`
	}
	
	type TasksResp struct {
		Tasks []Task `json:"tasks"`
	}

	var tasksResp TasksResp
	resp, _ = http.Get(baseURL + "/tasks?status=active&pageSize=3&sort=nextRunAt&order=asc")
	json.NewDecoder(resp.Body).Decode(&tasksResp)
	resp.Body.Close()

	fmt.Println("最早待执行任务（前3个）:")
	now := time.Now()
	for i, task := range tasksResp.Tasks {
		if task.NextRunAt == nil {
			continue
		}
		
		diff := now.Sub(*task.NextRunAt).Seconds()
		fmt.Printf("  %d. %s\n", i+1, task.Name)
		fmt.Printf("     nextRunAt: %s\n", task.NextRunAt.Format("15:04:05"))
		fmt.Printf("     已过期: %.1f 秒\n", diff)
		fmt.Printf("     执行次数: %d\n", task.ExecutionCount)
	}

	fmt.Println("\n========================================")
	fmt.Println("  诊断结果")
	fmt.Println("========================================")
	
	if activeResp.Pagination.Total > 0 && stats.TotalExecutions == 0 {
		fmt.Println("❌ 调度器未工作！")
		fmt.Println("   - 存在活跃任务但没有执行记录")
		fmt.Println("   - 可能原因：")
		fmt.Println("     1. TaskLoader未加载任务")
		fmt.Println("     2. 时间轮未工作")
		fmt.Println("     3. 执行器未启动")
	} else if stats.TotalExecutions > 0 {
		fmt.Println("✓ 调度器正常工作")
		execRate := float64(stats.TotalExecutions) / float64(allResp.Pagination.Total) * 100
		fmt.Printf("   - 执行率: %.2f%%\n", execRate)
	} else {
		fmt.Println("✓ 无任务待执行")
	}
}
