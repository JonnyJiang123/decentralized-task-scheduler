package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"sync/atomic"
	"time"
)

type TaskRequest struct {
	Name          string `json:"name"`
	URL           string `json:"url"`
	Type          string `json:"type"`
	Timeout       int    `json:"timeout"`
	RetryCount    int    `json:"retryCount"`
	RetryInterval int    `json:"retryInterval"`
}

func runScaleTest(taskCount int, batchSize int, testName string) bool {
	baseURL := "http://localhost:3000/api"
	
	fmt.Printf("\n========================================\n")
	fmt.Printf("  %s (%d 任务)\n", testName, taskCount)
	fmt.Printf("========================================\n\n")

	// 清理：删除所有任务
	fmt.Println("清理旧数据...")
	// 这里简化处理，实际应该调用删除API

	// 创建任务
	fmt.Printf("创建 %d 个任务（批次: %d）...\n", taskCount, batchSize)
	startCreate := time.Now()
	
	var successCount int32 = 0
	totalBatches := taskCount / batchSize

	for i := 0; i < taskCount; i += batchSize {
		tasks := make([]TaskRequest, batchSize)
		for j := 0; j < batchSize; j++ {
			tasks[j] = TaskRequest{
				Name:          fmt.Sprintf("%s-%d", testName, i+j),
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
			fmt.Printf("❌ 批次 %d/%d 失败: %v\n", i/batchSize+1, totalBatches, err)
			return false
		}

		var result map[string]interface{}
		json.NewDecoder(resp.Body).Decode(&result)
		resp.Body.Close()

		if success, ok := result["success"].(float64); ok {
			atomic.AddInt32(&successCount, int32(success))
		}

		// 每10批报告一次
		if ((i/batchSize)+1)%10 == 0 {
			fmt.Printf("  进度: %d/%d 批次\n", (i/batchSize)+1, totalBatches)
		}

		// 小延迟，避免压垮服务器
		time.Sleep(10 * time.Millisecond)
	}

	createDuration := time.Since(startCreate)
	createdCount := int(atomic.LoadInt32(&successCount))
	
	fmt.Printf("\n✓ 创建完成: %d/%d\n", createdCount, taskCount)
	fmt.Printf("  耗时: %.2fs, 吞吐量: %.0f tasks/s\n\n", 
		createDuration.Seconds(),
		float64(createdCount)/createDuration.Seconds())

	if createdCount < taskCount {
		fmt.Printf("⚠️  创建失败: %d 个任务\n", taskCount-createdCount)
	}

	// 等待所有任务调度完成
	fmt.Println("等待调度完成...")
	fmt.Println("时间      活跃任务    说明")
	fmt.Println("----------------------------------")

	maxWait := 180 * time.Second
	if taskCount > 50000 {
		maxWait = 600 * time.Second
	}

	startWait := time.Now()
	for {
		time.Sleep(5 * time.Second)

		// 查询活跃任务数
		resp, err := http.Get(fmt.Sprintf("%s/tasks?status=active&page=1&pageSize=1", baseURL))
		if err != nil {
			continue
		}

		var taskResp struct {
			Pagination struct {
				Total int `json:"total"`
			} `json:"pagination"`
		}
		json.NewDecoder(resp.Body).Decode(&taskResp)
		resp.Body.Close()

		activeTasks := taskResp.Pagination.Total
		
		status := "调度中"
		if activeTasks == 0 {
			status = "✓ 完成"
		}

		fmt.Printf("%s  %-12d %s\n",
			time.Now().Format("15:04:05"),
			activeTasks,
			status)

		if activeTasks == 0 {
			fmt.Println("\n✓ 所有任务已调度完成")
			break
		}

		if time.Since(startWait) > maxWait {
			fmt.Printf("\n⚠️  超时: 仍有 %d 个活跃任务\n", activeTasks)
			return false
		}
	}

	totalDuration := time.Since(startCreate)
	
	fmt.Println("\n========================================")
	fmt.Printf("总耗时: %.2fs (%.2f分钟)\n", 
		totalDuration.Seconds(),
		totalDuration.Minutes())
	fmt.Printf("平均吞吐量: %.1f tasks/s\n", 
		float64(createdCount)/totalDuration.Seconds())
	fmt.Println("✅ 测试通过")
	fmt.Println("========================================")

	return true
}

func main() {
	fmt.Println("========================================")
	fmt.Println("  渐进式大规模调度测试")
	fmt.Println("========================================")

	tests := []struct {
		count     int
		batchSize int
		name      string
	}{
		{5000, 100, "5K测试"},
		{10000, 100, "10K测试"},
		{20000, 200, "20K测试"},
		{50000, 500, "50K测试"},
		{100000, 1000, "100K测试"},
	}

	for _, test := range tests {
		success := runScaleTest(test.count, test.batchSize, test.name)
		if !success {
			fmt.Printf("\n❌ %s 失败，停止后续测试\n", test.name)
			break
		}
		
		// 测试间隔
		fmt.Println("\n等待10秒后进行下一轮测试...")
		time.Sleep(10 * time.Second)
	}

	fmt.Println("\n========================================")
	fmt.Println("  测试完成")
	fmt.Println("========================================")
}
