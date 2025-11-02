package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// 功能测试套件
func main() {
	baseURL := "http://localhost:3000"
	
	fmt.Println("========================================")
	fmt.Println("  任务调度系统 - 功能测试套件")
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

	passed := 0
	failed := 0

	// 测试1: 健康检查
	fmt.Println("【测试1】健康检查")
	if testHealthCheck(baseURL) {
		fmt.Println("✅ 通过")
		passed++
	} else {
		fmt.Println("❌ 失败")
		failed++
	}
	fmt.Println()

	// 测试2: 创建一次性任务
	fmt.Println("【测试2】创建一次性任务")
	taskID, success := testCreateOnceTask(baseURL)
	if success {
		fmt.Println("✅ 通过")
		passed++
	} else {
		fmt.Println("❌ 失败")
		failed++
	}
	fmt.Println()

	// 测试3: 查询任务详情
	if taskID != "" {
		fmt.Println("【测试3】查询任务详情")
		if testGetTask(baseURL, taskID) {
			fmt.Println("✅ 通过")
			passed++
		} else {
			fmt.Println("❌ 失败")
			failed++
		}
		fmt.Println()

		// 测试4: 暂停任务
		fmt.Println("【测试4】暂停任务")
		if testPauseTask(baseURL, taskID) {
			fmt.Println("✅ 通过")
			passed++
		} else {
			fmt.Println("❌ 失败")
			failed++
		}
		fmt.Println()

		// 测试5: 恢复任务
		fmt.Println("【测试5】恢复任务")
		if testResumeTask(baseURL, taskID) {
			fmt.Println("✅ 通过")
			passed++
		} else {
			fmt.Println("❌ 失败")
			failed++
		}
		fmt.Println()

		// 测试6: 删除任务
		fmt.Println("【测试6】删除任务")
		if testDeleteTask(baseURL, taskID) {
			fmt.Println("✅ 通过")
			passed++
		} else {
			fmt.Println("❌ 失败")
			failed++
		}
		fmt.Println()
	}

	// 测试7: 创建Cron任务
	fmt.Println("【测试7】创建Cron任务")
	cronTaskID, success := testCreateCronTask(baseURL)
	if success {
		fmt.Println("✅ 通过")
		passed++
	} else {
		fmt.Println("❌ 失败")
		failed++
	}
	fmt.Println()

	// 测试8: 任务列表查询
	fmt.Println("【测试8】任务列表查询")
	if testListTasks(baseURL) {
		fmt.Println("✅ 通过")
		passed++
	} else {
		fmt.Println("❌ 失败")
		failed++
	}
	fmt.Println()

	// 测试9: 系统监控指标
	fmt.Println("【测试9】系统监控指标")
	if testMetrics(baseURL) {
		fmt.Println("✅ 通过")
		passed++
	} else {
		fmt.Println("❌ 失败")
		failed++
	}
	fmt.Println()

	// 清理测试数据
	if cronTaskID != "" {
		testDeleteTask(baseURL, cronTaskID)
	}

	// 输出测试结果
	fmt.Println("========================================")
	fmt.Println("  测试结果汇总")
	fmt.Println("========================================")
	fmt.Printf("✅ 通过: %d\n", passed)
	fmt.Printf("❌ 失败: %d\n", failed)
	fmt.Printf("📊 成功率: %.1f%%\n", float64(passed)/float64(passed+failed)*100)
	fmt.Println("========================================")

	if failed > 0 {
		fmt.Println("\n⚠️  存在失败的测试用例，请检查！")
	} else {
		fmt.Println("\n🎉 所有测试用例通过！")
	}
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

func testHealthCheck(baseURL string) bool {
	resp, err := http.Get(baseURL + "/health")
	if err != nil {
		fmt.Printf("  请求失败: %v\n", err)
		return false
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		fmt.Printf("  状态码错误: %d\n", resp.StatusCode)
		return false
	}

	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("  响应: %s\n", string(body))
	return true
}

func testCreateOnceTask(baseURL string) (string, bool) {
	task := map[string]interface{}{
		"name":    "test_once_task",
		"url":     "http://httpbin.org/post",
		"type":    "once",
		"timeout": 10000,
	}

	taskJSON, _ := json.Marshal(task)
	resp, err := http.Post(baseURL+"/api/tasks", "application/json", bytes.NewBuffer(taskJSON))
	if err != nil {
		fmt.Printf("  请求失败: %v\n", err)
		return "", false
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	
	if resp.StatusCode != 200 && resp.StatusCode != 201 {
		fmt.Printf("  状态码错误: %d\n", resp.StatusCode)
		fmt.Printf("  响应: %s\n", string(body))
		return "", false
	}

	var taskResult map[string]interface{}
	json.Unmarshal(body, &taskResult)
	
	if id, ok := taskResult["id"].(string); ok {
		fmt.Printf("  任务ID: %s\n", id)
		fmt.Printf("  任务名称: %v\n", taskResult["name"])
		return id, true
	}

	fmt.Printf("  响应: %s\n", string(body))
	return "", false
}

func testGetTask(baseURL, taskID string) bool {
	resp, err := http.Get(baseURL + "/api/tasks/" + taskID)
	if err != nil {
		fmt.Printf("  请求失败: %v\n", err)
		return false
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		fmt.Printf("  状态码错误: %d\n", resp.StatusCode)
		return false
	}

	body, _ := io.ReadAll(resp.Body)
	var taskResult map[string]interface{}
	json.Unmarshal(body, &taskResult)

	if name, ok := taskResult["name"]; ok {
		fmt.Printf("  任务名称: %v\n", name)
		fmt.Printf("  任务状态: %v\n", taskResult["status"])
		return true
	}

	return false
}

func testPauseTask(baseURL, taskID string) bool {
	req, _ := http.NewRequest("POST", baseURL+"/api/tasks/"+taskID+"/pause", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Printf("  请求失败: %v\n", err)
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode == 200
}

func testResumeTask(baseURL, taskID string) bool {
	req, _ := http.NewRequest("POST", baseURL+"/api/tasks/"+taskID+"/resume", nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Printf("  请求失败: %v\n", err)
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode == 200
}

func testDeleteTask(baseURL, taskID string) bool {
	req, _ := http.NewRequest("DELETE", baseURL+"/api/tasks/"+taskID, nil)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Printf("  请求失败: %v\n", err)
		return false
	}
	defer resp.Body.Close()

	return resp.StatusCode == 200
}

func testCreateCronTask(baseURL string) (string, bool) {
	task := map[string]interface{}{
		"name":           "test_cron_task",
		"url":            "http://httpbin.org/post",
		"type":           "cron",
		"cronExpression": "*/5 * * * *",
		"timeout":        10000,
	}

	taskJSON, _ := json.Marshal(task)
	resp, err := http.Post(baseURL+"/api/tasks", "application/json", bytes.NewBuffer(taskJSON))
	if err != nil {
		fmt.Printf("  请求失败: %v\n", err)
		return "", false
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	
	if resp.StatusCode != 200 && resp.StatusCode != 201 {
		fmt.Printf("  状态码错误: %d\n", resp.StatusCode)
		return "", false
	}

	var taskResult map[string]interface{}
	json.Unmarshal(body, &taskResult)
	
	if id, ok := taskResult["id"].(string); ok {
		fmt.Printf("  Cron任务ID: %s\n", id)
		fmt.Printf("  Cron表达式: %v\n", taskResult["cronExpression"])
		return id, true
	}

	return "", false
}

func testListTasks(baseURL string) bool {
	resp, err := http.Get(baseURL + "/api/tasks?page=1&pageSize=10")
	if err != nil {
		fmt.Printf("  请求失败: %v\n", err)
		return false
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		fmt.Printf("  状态码错误: %d\n", resp.StatusCode)
		return false
	}

	body, _ := io.ReadAll(resp.Body)
	var result map[string]interface{}
	json.Unmarshal(body, &result)

	if items, ok := result["items"].([]interface{}); ok {
		fmt.Printf("  任务数量: %d\n", len(items))
		if total, ok := result["total"].(float64); ok {
			fmt.Printf("  总任务数: %.0f\n", total)
		}
		return true
	}

	return false
}

func testMetrics(baseURL string) bool {
	resp, err := http.Get(baseURL + "/metrics")
	if err != nil {
		fmt.Printf("  请求失败: %v\n", err)
		return false
	}
	defer resp.Body.Close()

	if resp.StatusCode != 200 {
		fmt.Printf("  状态码错误: %d\n", resp.StatusCode)
		return false
	}

	body, _ := io.ReadAll(resp.Body)
	var metrics map[string]interface{}
	json.Unmarshal(body, &metrics)

	fmt.Printf("  CPU使用率: %.2f%%\n", metrics["cpuUsage"])
	fmt.Printf("  内存使用率: %.2f%%\n", metrics["memoryUsage"])
	fmt.Printf("  运行中任务: %.0f\n", metrics["runningTasks"])
	
	return true
}
