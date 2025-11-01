package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
)

type TaskRequest struct {
	Name    string `json:"name"`
	URL     string `json:"url"`
	Type    string `json:"type"`
	Timeout int    `json:"timeout"`
}

func main() {
	// 创建100个任务
	tasks := make([]TaskRequest, 100)
	for i := 0; i < 100; i++ {
		tasks[i] = TaskRequest{
			Name:    fmt.Sprintf("batch-test-%d", i),
			URL:     "http://localhost:3000/test",
			Type:    "once",
			Timeout: 5000,
		}
	}

	body, _ := json.Marshal(tasks)
	resp, err := http.Post(
		"http://localhost:3000/api/tasks/batch/create",
		"application/json",
		bytes.NewBuffer(body),
	)

	if err != nil {
		fmt.Printf("请求失败: %v\n", err)
		return
	}
	defer resp.Body.Close()

	var result map[string]interface{}
	json.NewDecoder(resp.Body).Decode(&result)
	
	fmt.Printf("响应: %+v\n", result)
	fmt.Printf("HTTP状态: %d\n", resp.StatusCode)
}
