package api_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/api"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/config"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/model"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/repository"
	"github.com/jonnyjiang/decentralized-task-scheduler/pkg/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

)

func init() {
	// 初始化 logger 用于测试
	logger.Init(logger.Config{
		Level:      "info",
		Format:     "console",
		OutputPath: "stdout",
	})
	gin.SetMode(gin.TestMode)
}

func setupTestAPI(t *testing.T) (*gin.Engine, *repository.Database) {
	// 创建测试数据库
	cfg := &config.DatabaseConfig{
		DSN:          ":memory:",
		MaxOpenConns: 10,
		MaxIdleConns: 5,
		MaxLifetime:  3600,
	}

	db, err := repository.NewDatabase(cfg)
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate())

	// 创建 repositories
	taskRepo := repository.NewSQLiteTaskRepository(db.DB())
	execRepo := repository.NewSQLiteExecutionRepository(db.DB())

	// 创建 Gin 引擎
	engine := gin.New()
	router := api.NewRouter(taskRepo, execRepo)
	router.Setup(engine)

	return engine, db
}

func TestHealthCheck(t *testing.T) {
	engine, db := setupTestAPI(t)
	defer db.Close()

	req, _ := http.NewRequest("GET", "/api/health", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)
	assert.Equal(t, "ok", response["status"])
}

func TestCreateTask(t *testing.T) {
	engine, db := setupTestAPI(t)
	defer db.Close()

	taskReq := model.CreateTaskRequest{
		Name:        "Test Task",
		URL:         "https://httpbin.org/post",
		Type:        model.TaskTypeOnce,
		Timeout:     30000,
		RetryCount:  3,
		Description: "Test task description",
	}

	body, _ := json.Marshal(taskReq)
	req, _ := http.NewRequest("POST", "/api/tasks", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var task model.Task
	err := json.Unmarshal(w.Body.Bytes(), &task)
	require.NoError(t, err)
	assert.Equal(t, "Test Task", task.Name)
	assert.Equal(t, "https://httpbin.org/post", task.URL)
	assert.Equal(t, model.TaskTypeOnce, task.Type)
	assert.NotEmpty(t, task.ID)
}

func TestGetTask(t *testing.T) {
	engine, db := setupTestAPI(t)
	defer db.Close()

	// 先创建一个任务
	taskReq := model.CreateTaskRequest{
		Name: "Get Test Task",
		URL:  "https://httpbin.org/get",
		Type: model.TaskTypeOnce,
	}

	body, _ := json.Marshal(taskReq)
	req, _ := http.NewRequest("POST", "/api/tasks", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	var createdTask model.Task
	json.Unmarshal(w.Body.Bytes(), &createdTask)

	// 获取任务
	req, _ = http.NewRequest("GET", "/api/tasks/"+createdTask.ID, nil)
	w = httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var task model.Task
	err := json.Unmarshal(w.Body.Bytes(), &task)
	require.NoError(t, err)
	assert.Equal(t, createdTask.ID, task.ID)
	assert.Equal(t, "Get Test Task", task.Name)
}

func TestListTasks(t *testing.T) {
	engine, db := setupTestAPI(t)
	defer db.Close()

	// 创建多个任务
	for i := 1; i <= 3; i++ {
		taskReq := model.CreateTaskRequest{
			Name: "List Test Task",
			URL:  "https://httpbin.org/get",
			Type: model.TaskTypeOnce,
		}

		body, _ := json.Marshal(taskReq)
		req, _ := http.NewRequest("POST", "/api/tasks", bytes.NewBuffer(body))
		req.Header.Set("Content-Type", "application/json")

		w := httptest.NewRecorder()
		engine.ServeHTTP(w, req)
	}

	// 获取任务列表
	req, _ := http.NewRequest("GET", "/api/tasks", nil)
	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var response map[string]interface{}
	err := json.Unmarshal(w.Body.Bytes(), &response)
	require.NoError(t, err)

	tasks := response["tasks"].([]interface{})
	assert.GreaterOrEqual(t, len(tasks), 3)
}

func TestUpdateTask(t *testing.T) {
	engine, db := setupTestAPI(t)
	defer db.Close()

	// 创建任务
	taskReq := model.CreateTaskRequest{
		Name: "Original Name",
		URL:  "https://httpbin.org/post",
		Type: model.TaskTypeOnce,
	}

	body, _ := json.Marshal(taskReq)
	req, _ := http.NewRequest("POST", "/api/tasks", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	var createdTask model.Task
	json.Unmarshal(w.Body.Bytes(), &createdTask)

	// 更新任务
	newName := "Updated Name"
	updateReq := model.UpdateTaskRequest{
		Name: &newName,
	}

	body, _ = json.Marshal(updateReq)
	req, _ = http.NewRequest("PUT", "/api/tasks/"+createdTask.ID, bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w = httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var updatedTask model.Task
	err := json.Unmarshal(w.Body.Bytes(), &updatedTask)
	require.NoError(t, err)
	assert.Equal(t, "Updated Name", updatedTask.Name)
}

func TestDeleteTask(t *testing.T) {
	engine, db := setupTestAPI(t)
	defer db.Close()

	// 创建任务
	taskReq := model.CreateTaskRequest{
		Name: "Task to Delete",
		URL:  "https://httpbin.org/delete",
		Type: model.TaskTypeOnce,
	}

	body, _ := json.Marshal(taskReq)
	req, _ := http.NewRequest("POST", "/api/tasks", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	var createdTask model.Task
	json.Unmarshal(w.Body.Bytes(), &createdTask)

	// 删除任务
	req, _ = http.NewRequest("DELETE", "/api/tasks/"+createdTask.ID, nil)
	w = httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	// 验证任务已删除
	req, _ = http.NewRequest("GET", "/api/tasks/"+createdTask.ID, nil)
	w = httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestPauseAndResumeTask(t *testing.T) {
	engine, db := setupTestAPI(t)
	defer db.Close()

	// 创建任务
	taskReq := model.CreateTaskRequest{
		Name: "Task to Pause",
		URL:  "https://httpbin.org/post",
		Type: model.TaskTypePeriodic,
	}

	body, _ := json.Marshal(taskReq)
	req, _ := http.NewRequest("POST", "/api/tasks", bytes.NewBuffer(body))
	req.Header.Set("Content-Type", "application/json")

	w := httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	var createdTask model.Task
	json.Unmarshal(w.Body.Bytes(), &createdTask)

	// 暂停任务
	req, _ = http.NewRequest("POST", "/api/tasks/"+createdTask.ID+"/pause", nil)
	w = httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	// 验证状态
	req, _ = http.NewRequest("GET", "/api/tasks/"+createdTask.ID, nil)
	w = httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	var pausedTask model.Task
	json.Unmarshal(w.Body.Bytes(), &pausedTask)
	assert.Equal(t, model.TaskStatusPaused, pausedTask.Status)

	// 恢复任务
	req, _ = http.NewRequest("POST", "/api/tasks/"+createdTask.ID+"/resume", nil)
	w = httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	// 验证状态
	req, _ = http.NewRequest("GET", "/api/tasks/"+createdTask.ID, nil)
	w = httptest.NewRecorder()
	engine.ServeHTTP(w, req)

	var resumedTask model.Task
	json.Unmarshal(w.Body.Bytes(), &resumedTask)
	assert.Equal(t, model.TaskStatusActive, resumedTask.Status)
}
