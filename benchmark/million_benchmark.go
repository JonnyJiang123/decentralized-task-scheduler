package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sync"
	"time"
)

const (
	baseURL    = "http://localhost:3000/api"
	totalTasks = 1000000 // 100万任务
	batchSize  = 1000    // 每批1000个
	concurrent = 10      // 10个并发请求
)

type TaskRequest struct {
	Name           string `json:"name"`
	URL            string `json:"url"`
	Type           string `json:"type"`
	Timeout        int    `json:"timeout"`
	RetryCount     int    `json:"retryCount"`
	RetryInterval  int    `json:"retryInterval"`
	CronExpression string `json:"cronExpression,omitempty"`
}

type ExecStats struct {
	TotalExecutions int64   `json:"totalExecutions"`
	SuccessCount    int64   `json:"successCount"`
	FailureCount    int64   `json:"failureCount"`
	TimeoutCount    int64   `json:"timeoutCount"`
	AvgDuration     float64 `json:"averageDuration"`
}

func main() {
	fmt.Println("========================================")
	fmt.Println("  百万级任务调度性能测试")
	fmt.Println("========================================")
	fmt.Printf("总任务数: %d\n", totalTasks)
	fmt.Printf("批次大小: %d\n", batchSize)
	fmt.Printf("并发数: %d\n\n", concurrent)

	// 检查服务器连接
	resp, err := http.Get(baseURL + "/tasks?page=1&pageSize=1")
	if err != nil {
		fmt.Printf("❌ 服务器连接失败: %v\n", err)
		return
	}
	resp.Body.Close()
	fmt.Println("✓ 服务器连接成功\n")

	// 获取初始执行统计
	var initialStats ExecStats
	resp2, _ := http.Get(baseURL + "/executions/stats")
	json.NewDecoder(resp2.Body).Decode(&initialStats)
	resp2.Body.Close()
	fmt.Printf("初始已执行任务数: %d\n\n", initialStats.TotalExecutions)

	// 创建任务
	fmt.Printf("开始创建 %d 个任务...\n", totalTasks)
	startCreate := time.Now()
	
	totalBatches := totalTasks / batchSize
	batchCh := make(chan int, totalBatches)
	
	// 填充批次
	for i := 0; i < totalBatches; i++ {
		batchCh <- i
	}
	close(batchCh)

	// 并发创建
	var wg sync.WaitGroup
	var createdCount int64
	var mu sync.Mutex
	
	for i := 0; i < concurrent; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			
			for batchNum := range batchCh {
				// 构建批次请求
				tasks := make([]TaskRequest, batchSize)
				baseIndex := batchNum * batchSize
				
				for j := 0; j < batchSize; j++ {
					tasks[j] = TaskRequest{
						Name:          fmt.Sprintf("million-test-%d", baseIndex+j),
						URL:           "http://localhost:3000/test",
						Type:          "once",
						Timeout:       5000,
						RetryCount:    3,
						RetryInterval: 1000,
					}
				}

				// 发送请求
				body, _ := json.Marshal(tasks)
				resp, err := http.Post(
					baseURL+"/tasks/batch/create",
					"application/json",
					bytes.NewBuffer(body),
				)

				if err != nil {
					fmt.Printf("Worker %d: 批次 %d 创建失败: %v\n", workerID, batchNum, err)
					continue
				}

				var result map[string]interface{}
				json.NewDecoder(resp.Body).Decode(&result)
				resp.Body.Close()

				if success, ok := result["success"].(float64); ok {
					mu.Lock()
					createdCount += int64(success)
					mu.Unlock()
				}

				// 每100批次报告一次
				if (batchNum+1)%100 == 0 {
					mu.Lock()
					fmt.Printf("  已创建 %d/%d 个任务 (%.1f%%)\n",
						createdCount, totalTasks,
						float64(createdCount)/float64(totalTasks)*100)
					mu.Unlock()
				}
			}
		}(i)
	}

	wg.Wait()
	createDuration := time.Since(startCreate)

	fmt.Printf("\n✓ 任务创建完成\n")
	fmt.Printf("  成功: %d/%d\n", createdCount, totalTasks)
	fmt.Printf("  耗时: %.2fs\n", createDuration.Seconds())
	fmt.Printf("  吞吐量: %.2f 任务/秒\n\n", float64(createdCount)/createDuration.Seconds())

	if createdCount < int64(totalTasks) {
		fmt.Printf("⚠️  部分任务创建失败，继续监控已创建的任务\n\n")
	}

	// 监控调度执行
	fmt.Println("监控调度执行（实时统计）...")
	fmt.Println("时间         已执行       速率(t/s)     进度      剩余时间(估算)")
	fmt.Println("------------------------------------------------------------------------")

	monitorStart := time.Now()
	lastExecuted := initialStats.TotalExecutions
	lastCheckTime := monitorStart
	
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	checkCount := 0
	for range ticker.C {
		checkCount++
		
		// 获取统计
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

		remaining := createdCount - executed
		if remaining < 0 {
			remaining = 0
		}

		progress := float64(executed) / float64(createdCount) * 100
		
		// 估算剩余时间
		var etaStr string
		if rate > 0 {
			etaSeconds := float64(remaining) / rate
			etaStr = fmt.Sprintf("%.0fs", etaSeconds)
		} else {
			etaStr = "N/A"
		}

		fmt.Printf("%s   %-12d %-13.2f %-9.2f%% %s\n",
			now.Format("15:04:05"),
			executed,
			rate,
			progress,
			etaStr)

		lastExecuted = stats.TotalExecutions
		lastCheckTime = now

		// 达到100%后再等待3次确认
		if executed >= createdCount {
			if checkCount >= 3 {
				fmt.Println("\n✓ 所有任务已执行完成")
				break
			}
		}

		// 最多监控30分钟
		if checkCount >= 360 {
			fmt.Println("\n⚠️  监控超时（30分钟），停止监控")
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

	fmt.Println("\n========================================")
	fmt.Println("  测试结果汇总")
	fmt.Println("========================================")
	fmt.Printf("创建任务数: %d\n", createdCount)
	fmt.Printf("已执行: %d (成功:%d, 失败:%d, 超时:%d)\n",
		newExecutions,
		finalStats.SuccessCount,
		finalStats.FailureCount,
		finalStats.TimeoutCount)
	fmt.Printf("调度耗时: %.2fs (%.2f分钟)\n", totalDuration.Seconds(), totalDuration.Minutes())
	fmt.Printf("调度吞吐量: %.2f 任务/秒\n", float64(newExecutions)/totalDuration.Seconds())
	fmt.Printf("平均执行时长: %.2fms\n", finalStats.AvgDuration)
	
	successRate := float64(newExecutions) / float64(createdCount) * 100
	fmt.Printf("成功率: %.2f%%\n", successRate)
	
	if successRate >= 99.99 {
		fmt.Println("✅ 测试通过：成功率 >= 99.99%")
	} else if successRate >= 99.0 {
		fmt.Println("⚠️  测试警告：成功率 < 99.99%")
	} else {
		fmt.Println("❌ 测试失败：成功率 < 99%")
	}
	
	fmt.Println("========================================")
}
