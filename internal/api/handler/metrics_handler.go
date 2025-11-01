package handler

import (
	"net/http"
	"runtime"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/model"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/repository"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/scheduler"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/mem"
)

// MetricsHandler 指标处理器
type MetricsHandler struct {
	scheduler  *scheduler.Scheduler
	execRepo   repository.ExecutionRepository
	startTime  time.Time
	workerID   string
}

// NewMetricsHandler 创建指标处理器
func NewMetricsHandler(sched *scheduler.Scheduler, execRepo repository.ExecutionRepository, workerID string) *MetricsHandler {
	return &MetricsHandler{
		scheduler: sched,
		execRepo:  execRepo,
		startTime: time.Now(),
		workerID:  workerID,
	}
}

// SystemMetrics 系统指标
type SystemMetrics struct {
	WorkerID         string  `json:"workerId"`
	WorkerName       string  `json:"workerName"`
	Uptime           int64   `json:"uptime"`           // 运行时长(秒)
	CPUUsage         float64 `json:"cpuUsage"`         // CPU使用率(%)
	MemoryUsage      float64 `json:"memoryUsage"`      // 内存使用率(%)
	MemoryUsedMB     uint64  `json:"memoryUsedMB"`     // 已用内存(MB)
	MemoryTotalMB    uint64  `json:"memoryTotalMB"`    // 总内存(MB)
	GoRoutines       int     `json:"goroutines"`       // Goroutine数量
	RunningTasks     int     `json:"runningTasks"`     // 正在运行的任务数
	TotalExecutions  int64   `json:"totalExecutions"`  // 总执行次数
	SuccessCount     int64   `json:"successCount"`     // 成功次数
	FailureCount     int64   `json:"failureCount"`     // 失败次数
	TimeoutCount     int64   `json:"timeoutCount"`     // 超时次数
	AvgDuration      float64 `json:"avgDuration"`      // 平均执行时长(ms)
	AvgScheduleDelay float64 `json:"avgScheduleDelay"` // 平均调度延迟(ms)
}

// GetMetrics 获取系统指标
// @Summary 获取系统指标
// @Tags 监控
// @Produce json
// @Success 200 {object} SystemMetrics
// @Router /api/metrics [get]
func (h *MetricsHandler) GetMetrics(c *gin.Context) {
	ctx := c.Request.Context()

	// 获取CPU使用率
	cpuPercent, _ := cpu.Percent(time.Second, false)
	cpuUsage := 0.0
	if len(cpuPercent) > 0 {
		cpuUsage = cpuPercent[0]
	}

	// 获取内存信息
	memInfo, _ := mem.VirtualMemory()
	memoryUsage := 0.0
	memoryUsedMB := uint64(0)
	memoryTotalMB := uint64(0)
	if memInfo != nil {
		memoryUsage = memInfo.UsedPercent
		memoryUsedMB = memInfo.Used / 1024 / 1024
		memoryTotalMB = memInfo.Total / 1024 / 1024
	}

	// 获取执行统计（最近24小时）
	endTime := time.Now()
	startTime := endTime.Add(-24 * time.Hour)
	stats, err := h.execRepo.GetStats(ctx, startTime, endTime)
	if err != nil || stats == nil {
		stats = &model.ExecutionStats{
			TotalExecutions:  0,
			SuccessCount:     0,
			FailureCount:     0,
			TimeoutCount:     0,
			AverageDuration:  0,
		}
	}

	// 获取调度延迟统计（暂时返回0，后续实现）
	avgScheduleDelay := 0.0

	// 构建响应
	workerName := "Scheduler"
	if len(h.workerID) >= 8 {
		workerName = "Scheduler-" + h.workerID[:8]
	} else if h.workerID != "" {
		workerName = "Scheduler-" + h.workerID
	}
	
	metrics := SystemMetrics{
		WorkerID:         h.workerID,
		WorkerName:       workerName,
		Uptime:           int64(time.Since(h.startTime).Seconds()),
		CPUUsage:         cpuUsage,
		MemoryUsage:      memoryUsage,
		MemoryUsedMB:     memoryUsedMB,
		MemoryTotalMB:    memoryTotalMB,
		GoRoutines:       runtime.NumGoroutine(),
		RunningTasks:     h.scheduler.GetRunningTasksCount(),
		TotalExecutions:  stats.TotalExecutions,
		SuccessCount:     stats.SuccessCount,
		FailureCount:     stats.FailureCount,
		TimeoutCount:     stats.TimeoutCount,
		AvgDuration:      stats.AverageDuration,
		AvgScheduleDelay: avgScheduleDelay,
	}

	c.JSON(http.StatusOK, metrics)
}
