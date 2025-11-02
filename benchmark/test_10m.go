package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"runtime"
	"sync"
	"sync/atomic"
	"time"
)

const (
	baseURL     = "http://localhost:3000/api"
	testTimeout = 30 * time.Minute
)

type CreateTaskRequest struct {
	Name    string `json:"name"`
	URL     string `json:"url"`
	Type    string `json:"type"`
	Delay   int64  `json:"delay"`
	Timeout int64  `json:"timeout"`
}

type ExecutionStats struct {
	Total     int64
	Succeeded int64
	Failed    int64
}

func main() {
	fmt.Println("========================================")
	fmt.Println("  Task Scheduler - 10M Performance Test")
	fmt.Println("========================================")
	fmt.Printf("Test Time: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Printf("CPU Cores: %d\n", runtime.NumCPU())
	fmt.Printf("GOMAXPROCS: %d\n", runtime.GOMAXPROCS(0))
	fmt.Println()

	// 检查服务器
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(baseURL + "/health")
	if err != nil {
		fmt.Printf("ERROR: Cannot connect to server: %v\n", err)
		return
	}
	resp.Body.Close()
	fmt.Println("✓ Server connected")
	fmt.Println()

	// 千万级任务测试
	testScale(10000000, 10000)
}

func testScale(taskCount, workerCount int) {
	fmt.Printf("[Test] %d tasks scheduling\n", taskCount)

	// 创建任务
	fmt.Printf("  Creating %d tasks...\n", taskCount)
	createStart := time.Now()
	createTasks(taskCount, workerCount, 10000)
	createDuration := time.Since(createStart)
	fmt.Printf("  ✓ Created in %v (%.0f tasks/s)\n\n", createDuration, float64(taskCount)/createDuration.Seconds())

	// 等待任务加载
	fmt.Println("  Waiting for tasks to be loaded into time wheel...")
	time.Sleep(10 * time.Second)

	// 监控执行
	fmt.Println("  Starting scheduler...")
	fmt.Println("  Monitoring execution...")
	monitorExecution(taskCount, testTimeout)
}

func createTasks(count, workers, batchSize int) {
	var wg sync.WaitGroup
	var created int64
	client := &http.Client{Timeout: 30 * time.Second}

	// 计算每个 worker 处理的任务数
	tasksPerWorker := count / workers

	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()

			start := workerID * tasksPerWorker
			end := start + tasksPerWorker
			if workerID == workers-1 {
				end = count // 最后一个 worker 处理剩余所有任务
			}

			// 批量创建
			for batch := start; batch < end; batch += batchSize {
				batchEnd := batch + batchSize
				if batchEnd > end {
					batchEnd = end
				}

				tasks := make([]CreateTaskRequest, batchEnd-batch)
				for j := 0; j < len(tasks); j++ {
					// 随机分布在 0-999ms
					delay := int64(j % 1000)
					tasks[j] = CreateTaskRequest{
						Name:    fmt.Sprintf("Task-%d", batch+j),
						URL:     "http://example.com/test",
						Type:    "once",
						Delay:   delay,
						Timeout: 30000,
					}
				}

				// 批量发送
				for _, task := range tasks {
					data, _ := json.Marshal(task)
					req, _ := http.NewRequest("POST", baseURL+"/tasks", bytes.NewBuffer(data))
					req.Header.Set("Content-Type", "application/json")

					resp, err := client.Do(req)
					if err == nil {
						resp.Body.Close()
						if resp.StatusCode == 200 || resp.StatusCode == 201 {
							atomic.AddInt64(&created, 1)
						}
					}
				}
			}
		}(i)
	}

	wg.Wait()
}

func monitorExecution(totalTasks int, timeout time.Duration) {
	client := &http.Client{Timeout: 5 * time.Second}
	startTime := time.Now()
	lastCount := int64(0)
	lastCheckTime := startTime

	ticker := time.NewTicker(2 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			resp, err := client.Get(baseURL + "/executions/stats")
			if err != nil {
				continue
			}

			var stats struct {
				Data struct {
					Total     int64 `json:"total"`
					Succeeded int64 `json:"succeeded"`
					Failed    int64 `json:"failed"`
				} `json:"data"`
			}

			json.NewDecoder(resp.Body).Decode(&stats)
			resp.Body.Close()

			currentCount := stats.Data.Total
			elapsed := time.Since(startTime)
			now := time.Now()
			interval := now.Sub(lastCheckTime).Seconds()

			// 计算速率
			rate := float64(currentCount-lastCount) / interval
			avgRate := float64(currentCount) / elapsed.Seconds()

			completion := float64(currentCount) / float64(totalTasks) * 100
			fmt.Printf("  Progress: %d/%d (%.1f%%), Rate: %.0f tasks/s, Avg: %.0f tasks/s\n",
				currentCount, totalTasks, completion, rate, avgRate)

			lastCount = currentCount
			lastCheckTime = now

			// 检查是否完成
			if currentCount >= int64(totalTasks) {
				fmt.Println()
				printFinalStats(totalTasks, stats.Data.Total, stats.Data.Succeeded, stats.Data.Failed, elapsed)
				return
			}

			// 检查超时
			if elapsed > timeout {
				fmt.Println("\n  ⏱ Timeout, stopping test")
				fmt.Println()
				printFinalStats(totalTasks, stats.Data.Total, stats.Data.Succeeded, stats.Data.Failed, elapsed)
				return
			}

		case <-time.After(timeout):
			fmt.Println("\n  ⏱ Test timeout")
			return
		}
	}
}

func printFinalStats(total int, executed, succeeded, failed int64, duration time.Duration) {
	completion := float64(executed) / float64(total) * 100
	successRate := float64(succeeded) / float64(executed) * 100
	throughput := float64(executed) / duration.Seconds()

	fmt.Println("  [Test Results]")
	fmt.Printf("  Total Tasks: %d\n", total)
	fmt.Printf("  Executed: %d\n", executed)
	fmt.Printf("  Completion: %.2f%%\n", completion)
	fmt.Printf("  Succeeded: %d\n", succeeded)
	fmt.Printf("  Failed: %d\n", failed)
	fmt.Printf("  Success Rate: %.2f%%\n", successRate)
	fmt.Printf("  Duration: %v\n", duration)
	fmt.Printf("  Throughput: %.0f tasks/s\n", throughput)
	fmt.Println()
}
