package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
)

const baseURL = "http://localhost:3000"

func main() {
	fmt.Println("创建10个测试任务...")
	
	for i := 0; i < 10; i++ {
		task := map[string]interface{}{
			"name":   fmt.Sprintf("简单测试-%d", i),
			"type":   "once",
			"url":    "http://localhost:3000/test",
			"method": "POST",
			"headers": map[string]string{
				"Content-Type": "application/json",
			},
			"body": map[string]interface{}{
				"num": i,
			},
			"timeout": 5,
			"retryPolicy": map[string]interface{}{
				"maxRetries":  0,
				"retryDelay":  1000,
				"backoffRate": 2,
			},
			"executeAt": time.Now(),
		}

		data, _ := json.Marshal(task)
		resp, err := http.Post(baseURL+"/api/tasks", "application/json", bytes.NewReader(data))
		if err != nil {
			fmt.Printf("❌ 任务%d创建失败: %v\n", i, err)
			continue
		}
		
		if resp.StatusCode == 200 || resp.StatusCode == 201 {
			fmt.Printf("✓ 任务%d创建成功\n", i)
		} else {
			fmt.Printf("❌ 任务%d创建失败: %d\n", i, resp.StatusCode)
		}
		resp.Body.Close()
		
		time.Sleep(100 * time.Millisecond)
	}

	fmt.Println("\n等待10秒后检查执行情况...")
	time.Sleep(10 * time.Second)

	resp, err := http.Get(baseURL + "/api/executions/stats")
	if err != nil {
		fmt.Printf("❌ 获取统计失败: %v\n", err)
		return
	}
	defer resp.Body.Close()

	var stats map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&stats)
	
	fmt.Printf("\n执行统计: %v\n", stats)
}
