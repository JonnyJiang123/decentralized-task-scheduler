package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/model"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/repository"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/scheduler"
	"github.com/jonnyjiang/decentralized-task-scheduler/pkg/logger"

)

// TaskHandler 任务处理器
type TaskHandler struct {
	taskRepo  repository.TaskRepository
	scheduler *scheduler.Scheduler
}

// NewTaskHandler 创建任务处理器
func NewTaskHandler(taskRepo repository.TaskRepository, sched *scheduler.Scheduler) *TaskHandler {
	return &TaskHandler{
		taskRepo:  taskRepo,
		scheduler: sched,
	}
}

// CreateTask 创建任务
// @Summary 创建任务
// @Tags 任务管理
// @Accept json
// @Produce json
// @Param task body model.CreateTaskRequest true "任务信息"
// @Success 200 {object} model.Task
// @Router /api/tasks [post]
func (h *TaskHandler) CreateTask(c *gin.Context) {
	var req model.CreateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	// 规范化URL（自动补全http/https协议）
	normalizedURL, err := NormalizeURL(req.URL)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid URL format: " + err.Error()})
		return
	}

	// 创建任务
	task := &model.Task{
		ID:             uuid.New().String(), // 使用 UUID 生成唯一 ID
		Name:           req.Name,
		URL:            normalizedURL, // 使用规范化后的URL
		Type:           req.Type,
		CronExpression: req.CronExpression,
		Interval:       req.Interval,
		Delay:          req.Delay,
		Params:         req.Params,
		Timeout:        req.Timeout,
		RetryCount:     req.RetryCount,
		RetryInterval:  req.RetryInterval,
		Status:         model.TaskStatusActive,
		Description:    req.Description,
	}

	// 设置默认值
	if task.Timeout == 0 {
		task.Timeout = 30000 // 30秒
	}
	if task.RetryCount == 0 {
		task.RetryCount = 3
	}
	if task.RetryInterval == 0 {
		task.RetryInterval = 1000 // 1秒
	}

	// 设置首次执行时间
	now := time.Now()
	task.NextRunAt = &now

	if err := h.taskRepo.Create(c.Request.Context(), task); err != nil {
		logger.Sugar.Errorw("Failed to create task", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create task"})
		return
	}

	// 【调试】暂时禁用NotifyNewTask，只依赖TaskLoader扫描
	// 避免任务被添加两次（NotifyNewTask + TaskLoader）
	// if h.scheduler != nil {
	// 	h.scheduler.NotifyNewTask(task.ID)
	// }

	c.JSON(http.StatusOK, task)
}

// GetTask 获取任务详情
// @Summary 获取任务详情
// @Tags 任务管理
// @Produce json
// @Param id path string true "任务ID"
// @Success 200 {object} model.Task
// @Router /api/tasks/{id} [get]
func (h *TaskHandler) GetTask(c *gin.Context) {
	id := c.Param("id")

	task, err := h.taskRepo.GetByID(c.Request.Context(), id)
	if err != nil {
		logger.Sugar.Errorw("Failed to get task", "id", id, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get task"})
		return
	}

	if task == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}

	c.JSON(http.StatusOK, task)
}

// ListTasks 获取任务列表
// @Summary 获取任务列表
// @Tags 任务管理
// @Produce json
// @Param page query int false "页码" default(1)
// @Param pageSize query int false "每页数量" default(10)
// @Param status query string false "任务状态"
// @Param type query string false "任务类型"
// @Success 200 {object} map[string]interface{}
// @Router /api/tasks [get]
func (h *TaskHandler) ListTasks(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "10"))
	status := c.Query("status")
	taskType := c.Query("type")

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 10
	}

	offset := (page - 1) * pageSize
	var tasks []*model.Task
	var total int64
	var err error

	ctx := c.Request.Context()

	// 根据条件查询
	if status != "" {
		tasks, err = h.taskRepo.GetByStatus(ctx, model.TaskStatus(status))
		if err == nil {
			total = int64(len(tasks))
			// 手动分页
			if offset < len(tasks) {
				end := offset + pageSize
				if end > len(tasks) {
					end = len(tasks)
				}
				tasks = tasks[offset:end]
			} else {
				tasks = []*model.Task{}
			}
		}
	} else if taskType != "" {
		tasks, err = h.taskRepo.GetByType(ctx, model.TaskType(taskType))
		if err == nil {
			total = int64(len(tasks))
			// 手动分页
			if offset < len(tasks) {
				end := offset + pageSize
				if end > len(tasks) {
					end = len(tasks)
				}
				tasks = tasks[offset:end]
			} else {
				tasks = []*model.Task{}
			}
		}
	} else {
		tasks, err = h.taskRepo.List(ctx, offset, pageSize)
		if err == nil {
			total, _ = h.taskRepo.Count(ctx)
		}
	}

	if err != nil {
		logger.Sugar.Errorw("Failed to list tasks", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list tasks"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"tasks": tasks,
		"pagination": gin.H{
			"page":      page,
			"pageSize":  pageSize,
			"total":     total,
			"totalPage": (total + int64(pageSize) - 1) / int64(pageSize),
		},
	})
}

// UpdateTask 更新任务
// @Summary 更新任务
// @Tags 任务管理
// @Accept json
// @Produce json
// @Param id path string true "任务ID"
// @Param task body model.UpdateTaskRequest true "任务信息"
// @Success 200 {object} model.Task
// @Router /api/tasks/{id} [put]
func (h *TaskHandler) UpdateTask(c *gin.Context) {
	id := c.Param("id")

	var req model.UpdateTaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	ctx := c.Request.Context()
	task, err := h.taskRepo.GetByID(ctx, id)
	if err != nil {
		logger.Sugar.Errorw("Failed to get task", "id", id, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get task"})
		return
	}

	if task == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}

	// 更新字段
	if req.Name != nil {
		task.Name = *req.Name
	}
	if req.URL != nil {
		// 规范化URL（自动补全http/https协议）
		normalizedURL, err := NormalizeURL(*req.URL)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid URL format: " + err.Error()})
			return
		}
		task.URL = normalizedURL
	}
	if req.Type != nil {
		task.Type = *req.Type
	}
	if req.CronExpression != nil {
		task.CronExpression = *req.CronExpression
	}
	if req.Interval != nil {
		task.Interval = *req.Interval
	}
	if req.Delay != nil {
		task.Delay = *req.Delay
	}
	if req.Params != nil {
		task.Params = *req.Params
	}
	if req.Timeout != nil {
		task.Timeout = *req.Timeout
	}
	if req.RetryCount != nil {
		task.RetryCount = *req.RetryCount
	}
	if req.RetryInterval != nil {
		task.RetryInterval = *req.RetryInterval
	}
	if req.Description != nil {
		task.Description = *req.Description
	}
	if req.Status != nil {
		task.Status = *req.Status
	}

	if err := h.taskRepo.Update(ctx, task); err != nil {
		logger.Sugar.Errorw("Failed to update task", "id", id, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to update task"})
		return
	}

	c.JSON(http.StatusOK, task)
}

// DeleteTask 删除任务
// @Summary 删除任务
// @Tags 任务管理
// @Produce json
// @Param id path string true "任务ID"
// @Success 200 {object} map[string]interface{}
// @Router /api/tasks/{id} [delete]
func (h *TaskHandler) DeleteTask(c *gin.Context) {
	id := c.Param("id")

	if err := h.taskRepo.Delete(c.Request.Context(), id); err != nil {
		logger.Sugar.Errorw("Failed to delete task", "id", id, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete task"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Task deleted successfully"})
}

// PauseTask 暂停任务
// @Summary 暂停任务
// @Tags 任务管理
// @Produce json
// @Param id path string true "任务ID"
// @Success 200 {object} map[string]interface{}
// @Router /api/tasks/{id}/pause [post]
func (h *TaskHandler) PauseTask(c *gin.Context) {
	id := c.Param("id")

	if err := h.taskRepo.UpdateStatus(c.Request.Context(), id, model.TaskStatusPaused); err != nil {
		logger.Sugar.Errorw("Failed to pause task", "id", id, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to pause task"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Task paused successfully"})
}

// ResumeTask 恢复任务
// @Summary 恢复任务
// @Tags 任务管理
// @Produce json
// @Param id path string true "任务ID"
// @Success 200 {object} map[string]interface{}
// @Router /api/tasks/{id}/resume [post]
func (h *TaskHandler) ResumeTask(c *gin.Context) {
	id := c.Param("id")

	if err := h.taskRepo.UpdateStatus(c.Request.Context(), id, model.TaskStatusActive); err != nil {
		logger.Sugar.Errorw("Failed to resume task", "id", id, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to resume task"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Task resumed successfully"})
}

// CreateTasksBatch 批量创建任务
// @Summary 批量创建任务
// @Tags 任务管理
// @Accept json
// @Produce json
// @Param tasks body []model.CreateTaskRequest true "任务列表"
// @Success 200 {object} map[string]interface{}
// @Router /api/tasks/batch/create [post]
func (h *TaskHandler) CreateTasksBatch(c *gin.Context) {
	var requests []model.CreateTaskRequest
	if err := c.ShouldBindJSON(&requests); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid request: " + err.Error()})
		return
	}

	if len(requests) == 0 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Empty task list"})
		return
	}

	if len(requests) > 1000 {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Too many tasks, max 1000 per batch"})
		return
	}

	// 构建任务列表
	tasks := make([]*model.Task, len(requests))
	now := time.Now()

	for i, req := range requests {
		task := &model.Task{
			ID:             uuid.New().String(),
			Name:           req.Name,
			URL:            req.URL,
			Type:           req.Type,
			CronExpression: req.CronExpression,
			Interval:       req.Interval,
			Delay:          req.Delay,
			Params:         req.Params,
			Timeout:        req.Timeout,
			RetryCount:     req.RetryCount,
			RetryInterval:  req.RetryInterval,
			Status:         model.TaskStatusActive,
			Description:    req.Description,
			NextRunAt:      &now,
		}

		// 设置默认值
		if task.Timeout == 0 {
			task.Timeout = 30000
		}
		if task.RetryCount == 0 {
			task.RetryCount = 3
		}
		if task.RetryInterval == 0 {
			task.RetryInterval = 1000
		}

		tasks[i] = task
	}

	// 批量创建
	if err := h.taskRepo.CreateBatch(c.Request.Context(), tasks); err != nil {
		logger.Sugar.Errorw("Failed to create tasks in batch", "error", err, "count", len(tasks))
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to create tasks"})
		return
	}
	
	logger.Sugar.Infow("Batch create tasks succeeded", "count", len(tasks))

	// 【调试】暂时禁用NotifyNewTask，只依赖TaskLoader扫描
	// 避免任务被添加两次
	// if h.scheduler != nil && len(tasks) > 0 {
	// 	// 异步批量通知
	// 	go func(taskIDs []string) {
	// 		for _, taskID := range taskIDs {
	// 			h.scheduler.NotifyNewTask(taskID)
	// 		}
	// 	}(func() []string {
	// 		ids := make([]string, len(tasks))
	// 		for i, task := range tasks {
	// 			ids[i] = task.ID
	// 		}
	// 		return ids
	// 	}())
	// }

	c.JSON(http.StatusOK, gin.H{
		"total":   len(tasks),
		"success": len(tasks),
		"message": "Tasks created successfully",
	})
}
