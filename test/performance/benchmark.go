package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"sync/atomic"
	"time"
)

type BenchmarkResult struct {
	TestName      string
	TotalTasks    int
	Duration      time.Duration
	TasksPerSec   float64
	AvgLatency    time.Duration
	SuccessCount  int64
	FailureCount  int64
	SuccessRate   float64
}

func main() {
	baseURL := "http://localhost:3000"
	
	fmt.Println("========================================")
	fmt.Println("  任务调度系统 - 性能基准测试")
	fmt.Println("========================================")
	fmt.Printf("测试时间: %s\n", time.Now().Format("2006-01-02 15:04:05"))
	fmt.Printf("服务地址: %s\n", baseURL)
	fmt.Println()

	// 等待服务就绪
	fmt.Println("⏳ 等待服务就绪...")
	if !waitForService(baseURL, 30) {
		fmt.Println("❌ 服务未就绪，退出测试")
		return
	}
	fmt.Println("✅ 服务已就绪")
	fmt.Println()

	results := []BenchmarkResult{}

	// 基准测试1: 100个任务
	fmt.Println("【基准测试1】100个任务创建")
	result := benchmarkCreateTasks(baseURL, 100, 1)
	results = append(results, result)
	printResult(result)
	time.Sleep(2 * time.Second)

	// 基准测试2: 1000个任务
	fmt.Println("【基准测试2】1000个任务创建")
	result = benchmarkCreateTasks(baseURL, 1000, 10)
	results = append(results, result)
	printResult(result)
	time.Sleep(2 * time.Second)

	// 基准测试3: 1万个任务
	fmt.Println("【基准测试3】10,000个任务创建")
	result = benchmarkCreateTasks(baseURL, 10000, 50)
	results = append(results, result)
	printResult(result)
	time.Sleep(2 * time.Second)

	// 基准测试4: 10万个任务
	fmt.Println("【基准测试4】100,000个任务创建")
	result = benchmarkCreateTasks(baseURL, 100000, 100)
	results = append(results, result)
	printResult(result)
	time.Sleep(2 * time.Second)

	// 输出汇总报告
	fmt.Println("\n========================================")
	fmt.Println("  性能测试汇总报告")
	fmt.Println("========================================")
	fmt.Printf("%-20s %12s %15s %15s %12s\n", "测试项", "任务数", "耗时", "吞吐量", "成功率")
	fmt.Println("------------------------------------------------------------------------")
	
	for _, r := range results {
		fmt.Printf("%-20s %12d %15s %11.0f/s %11.1f%%\n",
			r.TestName,
			r.TotalTasks,
			r.Duration.Round(time.Millisecond),
			r.TasksPerSec,
			r.SuccessRate,
		)
	}
	fmt.Println("========================================")

	// 保存结果到文件
	saveResults(results)
}

func waitForService(baseURL string, maxWait int) bool {
	for i := 0; i < maxWait; i++ {
		resp, err := http.Get(baseURL + "/health")
		if err == nil && resp.StatusCode == 200 {
			resp.Body.Close()
			return true
		}
		if resp != nil {
			resp.Body.Close()
		}
		time.Sleep(time.Second)
	}
	return false
}

func benchmarkCreateTasks(baseURL string, totalTasks, concurrency int) BenchmarkResult {
	var successCount int64
	var failureCount int64
	var totalLatency int64
	
	startTime := time.Now()
	
	taskChan := make(chan int, totalTasks)
	for i := 0; i < totalTasks; i++ {
		taskChan <- i
	}
	close(taskChan)

	var wg sync.WaitGroup
	for i := 0; i < concurrency; i++ {
		wg.Add(1)
		go func(workerID int) {
			defer wg.Done()
			
			for taskNum := range taskChan {
				reqStart := time.Now()
				success := createTask(baseURL, fmt.Sprintf("bench_task_%d", taskNum))
				latency := time.Since(reqStart)
				
				atomic.AddInt64(&totalLatency, int64(latency))
				
				if success {
					atomic.AddInt64(&successCount, 1)
				} else {
					atomic.AddInt64(&failureCount, 1)
				}

				// 进度显示
				completed := atomic.LoadInt64(&successCount) + atomic.LoadInt64(&failureCount)
				if completed%1000 == 0 {
					elapsed := time.Since(startTime)
					rate := float64(completed) / elapsed.Seconds()
					fmt.Printf("  进度: %d/%d (%.1f%%), 速率: %.0f tasks/s\r",
						completed, totalTasks, float64(completed)/float64(totalTasks)*100, rate)
				}
			}
		}(i)
	}

	wg.Wait()
	duration := time.Since(startTime)

	fmt.Println() // 换行

	return BenchmarkResult{
		TestName:     fmt.Sprintf("%d任务", totalTasks),
		TotalTasks:   totalTasks,
		Duration:     duration,
		TasksPerSec:  float64(totalTasks) / duration.Seconds(),
		AvgLatency:   time.Duration(totalLatency / int64(totalTasks)),
		SuccessCount: successCount,
		FailureCount: failureCount,
		SuccessRate:  float64(successCount) / float64(totalTasks) * 100,
	}
}

func createTask(baseURL, taskName string) bool {
	task := map[string]interface{}{
		"name":    taskName,
		"url":     "http://httpbin.org/post",
		"type":    "once",
		"timeout": 10000,
	}

	taskJSON, _ := json.Marshal(task)
	resp, err := http.Post(baseURL+"/api/tasks", "application/json", bytes.NewBuffer(taskJSON))
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	
	io.Copy(io.Discard, resp.Body) // 丢弃响应体

	return resp.StatusCode == 200 || resp.StatusCode == 201
}

func printResult(r BenchmarkResult) {
	fmt.Println("结果:")
	fmt.Printf("  总任务数: %d\n", r.TotalTasks)
	fmt.Printf("  总耗时: %v\n", r.Duration.Round(time.Millisecond))
	fmt.Printf("  吞吐量: %.0f tasks/s\n", r.TasksPerSec)
	fmt.Printf("  平均延迟: %v\n", r.AvgLatency.Round(time.Millisecond))
	fmt.Printf("  成功数: %d\n", r.SuccessCount)
	fmt.Printf("  失败数: %d\n", r.FailureCount)
	fmt.Printf("  成功率: %.2f%%\n", r.SuccessRate)
	fmt.Println()
}

func saveResults(results []BenchmarkResult) {
	filename := fmt.Sprintf("benchmark_results_%s.txt", time.Now().Format("20060102_150405"))
	file, err := os.Create(filename)
	if err != nil {
		fmt.Printf("无法保存结果: %v\n", err)
		return
	}
	defer file.Close()

	file.WriteString("========================================\n")
	file.WriteString("  任务调度系统 - 性能基准测试报告\n")
	file.WriteString("========================================\n")
	file.WriteString(fmt.Sprintf("测试时间: %s\n\n", time.Now().Format("2006-01-02 15:04:05")))

	file.WriteString(fmt.Sprintf("%-20s %12s %15s %15s %12s %12s\n",
		"测试项", "任务数", "耗时", "吞吐量", "平均延迟", "成功率"))
	file.WriteString("-------------------------------------------------------------------------------------\n")
	
	for _, r := range results {
		file.WriteString(fmt.Sprintf("%-20s %12d %15s %11.0f/s %12s %11.1f%%\n",
			r.TestName,
			r.TotalTasks,
			r.Duration.Round(time.Millisecond),
			r.TasksPerSec,
			r.AvgLatency.Round(time.Millisecond),
			r.SuccessRate,
		))
	}

	fmt.Printf("\n✅ 测试结果已保存到: %s\n", filename)
}
