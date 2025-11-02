package scheduler

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/jonnyjiang/decentralized-task-scheduler/internal/model"
	"github.com/jonnyjiang/decentralized-task-scheduler/pkg/logger"
)

// TaskExecutor 任务执行器
type TaskExecutor struct {
	client   *http.Client
	workerID string
}

// NewTaskExecutor 创建任务执行器（高性能HTTP客户端配置）
func NewTaskExecutor(workerID string, timeout time.Duration) *TaskExecutor {
	return &TaskExecutor{
		client: &http.Client{
			Timeout: timeout,
			Transport: &http.Transport{
				MaxIdleConns:        200,              // 最大空闲连接
				MaxIdleConnsPerHost: 100,              // 每个host最大空闲连接
				IdleConnTimeout:     90 * time.Second, // 空闲连接超时
				DisableKeepAlives:   false,            // 启用keep-alive
				MaxConnsPerHost:     0,                // 不限制每个host的总连接数
			},
		},
		workerID: workerID,
	}
}

// ExecuteResult 执行结果
type ExecuteResult struct {
	Execution *model.Execution
	Err       error
}

// Execute 执行任务
func (e *TaskExecutor) Execute(ctx context.Context, task *model.Task) *ExecuteResult {
	startTime := time.Now()
	// 【Phase 1.1优化】使用对象池减少GC压力
	execution := model.AcquireExecution()
	execution.TaskID = task.ID
	execution.TaskName = task.Name
	execution.WorkerID = e.workerID
	execution.StartTime = startTime.UnixMilli()
	execution.Success = false
	execution.IsTimeout = false

	// 带重试的执行
	var lastErr error
	for attempt := 0; attempt <= task.RetryCount; attempt++ {
		if attempt > 0 {
			logger.Sugar.Infow("Retrying task",
				"task_id", task.ID,
				"task_name", task.Name,
				"attempt", attempt,
				"max_retries", task.RetryCount,
			)
			// 重试间隔
			time.Sleep(time.Duration(task.RetryInterval) * time.Millisecond)
		}

		// 执行 HTTP 请求
		response, err := e.doRequest(ctx, task)
		if err == nil {
			// 成功
			execution.Success = true
			execution.Response = response
			execution.EndTime = time.Now().UnixMilli()
			execution.Duration = execution.EndTime - execution.StartTime
			
			logger.Sugar.Infow("Task executed successfully",
				"task_id", task.ID,
				"task_name", task.Name,
				"duration_ms", execution.Duration,
				"attempt", attempt+1,
			)
			
			return &ExecuteResult{
				Execution: execution,
				Err:       nil,
			}
		}

		// 检查是否是超时错误
		if ctx.Err() == context.DeadlineExceeded {
			execution.IsTimeout = true
		}

		lastErr = err
	}

	// 所有重试都失败
	execution.Success = false
	execution.Error = lastErr.Error()
	execution.EndTime = time.Now().UnixMilli()
	execution.Duration = execution.EndTime - execution.StartTime

	logger.Sugar.Errorw("Task execution failed after retries",
		"task_id", task.ID,
		"task_name", task.Name,
		"error", lastErr.Error(),
		"retries", task.RetryCount,
		"duration_ms", execution.Duration,
	)

	return &ExecuteResult{
		Execution: execution,
		Err:       lastErr,
	}
}

// doRequest 执行 HTTP 请求
func (e *TaskExecutor) doRequest(ctx context.Context, task *model.Task) (string, error) {
	// Mock mode: 空URL表示测试模式，直接返回成功
	if task.URL == "" {
		time.Sleep(1 * time.Millisecond) // 模拟少量处理时间
		return `{"status":"ok","mock":true}`, nil
	}
	
	// 构建请求
	var body io.Reader
	if len(task.Params) > 0 {
		jsonData, err := json.Marshal(task.Params)
		if err != nil {
			return "", fmt.Errorf("failed to marshal params: %w", err)
		}
		body = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, task.URL, body)
	if err != nil {
		return "", fmt.Errorf("failed to create request: %w", err)
	}

	// 设置请求头
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("X-Task-ID", task.ID)
	req.Header.Set("X-Task-Name", task.Name)
	req.Header.Set("X-Worker-ID", e.workerID)

	// 设置超时
	reqCtx, cancel := context.WithTimeout(ctx, time.Duration(task.Timeout)*time.Millisecond)
	defer cancel()
	req = req.WithContext(reqCtx)

	// 发送请求
	resp, err := e.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	// 读取响应
	responseBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", fmt.Errorf("failed to read response: %w", err)
	}

	// 检查状态码
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return string(responseBody), fmt.Errorf("HTTP %d: %s", resp.StatusCode, string(responseBody))
	}

	return string(responseBody), nil
}

// Close 关闭执行器
func (e *TaskExecutor) Close() {
	e.client.CloseIdleConnections()
}
