package handler

import (
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/model"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/repository"
	"github.com/jonnyjiang/decentralized-task-scheduler/pkg/logger"
)

// ExecutionHandler 执行日志处理器
type ExecutionHandler struct {
	execRepo repository.ExecutionRepository
	taskRepo repository.TaskRepository
}

// NewExecutionHandler 创建执行日志处理器
func NewExecutionHandler(execRepo repository.ExecutionRepository, taskRepo repository.TaskRepository) *ExecutionHandler {
	return &ExecutionHandler{
		execRepo: execRepo,
		taskRepo: taskRepo,
	}
}

// GetExecution 获取执行记录详情
// @Summary 获取执行记录详情
// @Tags 执行日志
// @Produce json
// @Param id path string true "执行记录ID"
// @Success 200 {object} model.Execution
// @Router /api/executions/{id} [get]
func (h *ExecutionHandler) GetExecution(c *gin.Context) {
	id := c.Param("id")

	execution, err := h.execRepo.GetByID(c.Request.Context(), id)
	if err != nil {
		logger.Sugar.Errorw("Failed to get execution", "id", id, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get execution"})
		return
	}

	if execution == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Execution not found"})
		return
	}

	c.JSON(http.StatusOK, execution)
}

// ListExecutions 获取执行记录列表
// @Summary 获取执行记录列表
// @Tags 执行日志
// @Produce json
// @Param page query int false "页码" default(1)
// @Param pageSize query int false "每页数量" default(20)
// @Param taskId query string false "任务ID"
// @Param success query bool false "是否成功"
// @Success 200 {object} map[string]interface{}
// @Router /api/executions [get]
func (h *ExecutionHandler) ListExecutions(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))
	taskID := c.Query("taskId")

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize
	ctx := c.Request.Context()

	var executions []*model.Execution
	var total int64
	var err error

	if taskID != "" {
		executions, err = h.execRepo.GetByTaskID(ctx, taskID, offset, pageSize)
		if err == nil {
			total, _ = h.execRepo.CountByTaskID(ctx, taskID)
		}
	} else {
		executions, err = h.execRepo.List(ctx, offset, pageSize)
		if err == nil {
			total, _ = h.execRepo.Count(ctx)
		}
	}

	if err != nil {
		logger.Sugar.Errorw("Failed to list executions", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to list executions"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"executions": executions,
		"pagination": gin.H{
			"page":      page,
			"pageSize":  pageSize,
			"total":     total,
			"totalPage": (total + int64(pageSize) - 1) / int64(pageSize),
		},
	})
}

// GetTaskExecutions 获取任务的执行记录
// @Summary 获取任务的执行记录
// @Tags 执行日志
// @Produce json
// @Param id path string true "任务ID"
// @Param page query int false "页码" default(1)
// @Param pageSize query int false "每页数量" default(20)
// @Success 200 {object} map[string]interface{}
// @Router /api/tasks/{id}/executions [get]
func (h *ExecutionHandler) GetTaskExecutions(c *gin.Context) {
	taskID := c.Param("id")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	pageSize, _ := strconv.Atoi(c.DefaultQuery("pageSize", "20"))

	if page < 1 {
		page = 1
	}
	if pageSize < 1 || pageSize > 100 {
		pageSize = 20
	}

	offset := (page - 1) * pageSize
	ctx := c.Request.Context()

	executions, err := h.execRepo.GetByTaskID(ctx, taskID, offset, pageSize)
	if err != nil {
		logger.Sugar.Errorw("Failed to get task executions", "taskId", taskID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get executions"})
		return
	}

	total, _ := h.execRepo.CountByTaskID(ctx, taskID)

	c.JSON(http.StatusOK, gin.H{
		"executions": executions,
		"pagination": gin.H{
			"page":      page,
			"pageSize":  pageSize,
			"total":     total,
			"totalPage": (total + int64(pageSize) - 1) / int64(pageSize),
		},
	})
}

// GetStats 获取执行统计
// @Summary 获取执行统计
// @Tags 执行日志
// @Produce json
// @Param startTime query string false "开始时间"
// @Param endTime query string false "结束时间"
// @Success 200 {object} model.ExecutionStats
// @Router /api/executions/stats [get]
func (h *ExecutionHandler) GetStats(c *gin.Context) {
	startTimeStr := c.Query("startTime")
	endTimeStr := c.Query("endTime")

	// 默认时间范围：最近24小时
	endTime := time.Now()
	startTime := endTime.Add(-24 * time.Hour)

	if startTimeStr != "" {
		if t, err := time.Parse(time.RFC3339, startTimeStr); err == nil {
			startTime = t
		}
	}
	if endTimeStr != "" {
		if t, err := time.Parse(time.RFC3339, endTimeStr); err == nil {
			endTime = t
		}
	}

	stats, err := h.execRepo.GetStats(c.Request.Context(), startTime, endTime)
	if err != nil {
		logger.Sugar.Errorw("Failed to get stats", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get statistics"})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// GetTaskStats 获取任务统计
// @Summary 获取任务统计
// @Tags 执行日志
// @Produce json
// @Param id path string true "任务ID"
// @Success 200 {object} map[string]interface{}
// @Router /api/tasks/{id}/stats [get]
func (h *ExecutionHandler) GetTaskStats(c *gin.Context) {
	taskID := c.Param("id")
	ctx := c.Request.Context()

	// 获取任务信息
	task, err := h.taskRepo.GetByID(ctx, taskID)
	if err != nil {
		logger.Sugar.Errorw("Failed to get task", "taskId", taskID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get task"})
		return
	}

	if task == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}

	// 获取执行统计
	total, _ := h.execRepo.CountByTaskID(ctx, taskID)
	successRate, _ := h.execRepo.GetSuccessRate(ctx, taskID)
	latestExecutions, _ := h.execRepo.GetLatestByTaskID(ctx, taskID, 10)

	c.JSON(http.StatusOK, gin.H{
		"task": task,
		"stats": gin.H{
			"totalExecutions": total,
			"successRate":     successRate,
			"executionCount":  task.ExecutionCount,
			"lastRunAt":       task.LastRunAt,
		},
		"latestExecutions": latestExecutions,
	})
}

// DeleteOldExecutions 删除旧的执行记录
// @Summary 删除旧的执行记录
// @Tags 执行日志
// @Produce json
// @Param days query int false "保留天数" default(30)
// @Success 200 {object} map[string]interface{}
// @Router /api/executions/cleanup [post]
func (h *ExecutionHandler) DeleteOldExecutions(c *gin.Context) {
	days, _ := strconv.Atoi(c.DefaultQuery("days", "30"))
	if days < 1 {
		days = 30
	}

	before := time.Now().AddDate(0, 0, -days)
	deleted, err := h.execRepo.DeleteOldRecords(c.Request.Context(), before)
	if err != nil {
		logger.Sugar.Errorw("Failed to delete old executions", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to delete old records"})
		return
	}

	logger.Sugar.Infow("Deleted old executions", "count", deleted, "before", before)
	c.JSON(http.StatusOK, gin.H{
		"message": "Old executions deleted successfully",
		"deleted": deleted,
	})
}

// GetGlobalTrendStats 获取全局趋势统计（DOD/WOW）
// @Summary 获取全局趋势统计
// @Tags 执行日志
// @Produce json
// @Success 200 {object} model.TrendStats
// @Router /api/executions/trend [get]
func (h *ExecutionHandler) GetGlobalTrendStats(c *gin.Context) {
	stats, err := h.execRepo.GetTrendStats(c.Request.Context(), "")
	if err != nil {
		logger.Sugar.Errorw("Failed to get global trend stats", "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get trend statistics"})
		return
	}

	c.JSON(http.StatusOK, stats)
}

// GetTaskTrendStats 获取任务趋势统计（DOD/WOW）
// @Summary 获取任务趋势统计
// @Tags 执行日志
// @Produce json
// @Param id path string true "任务ID"
// @Success 200 {object} model.TrendStats
// @Router /api/tasks/{id}/trend [get]
func (h *ExecutionHandler) GetTaskTrendStats(c *gin.Context) {
	taskID := c.Param("id")

	// 验证任务是否存在
	task, err := h.taskRepo.GetByID(c.Request.Context(), taskID)
	if err != nil {
		logger.Sugar.Errorw("Failed to get task", "taskId", taskID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get task"})
		return
	}

	if task == nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Task not found"})
		return
	}

	stats, err := h.execRepo.GetTrendStats(c.Request.Context(), taskID)
	if err != nil {
		logger.Sugar.Errorw("Failed to get task trend stats", "taskId", taskID, "error", err)
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to get trend statistics"})
		return
	}

	c.JSON(http.StatusOK, stats)
}
