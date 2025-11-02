package handler

import (
	"net/http"
	"os"
	"runtime"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/cluster"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/cluster/raft"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/scheduler"
	"github.com/shirou/gopsutil/v3/cpu"
	"github.com/shirou/gopsutil/v3/mem"
	"github.com/shirou/gopsutil/v3/process"
)

// ClusterHandler 集群监控处理器
type ClusterHandler struct {
	clusterManager *cluster.Manager
	scheduler      *scheduler.Scheduler
}

// NewClusterHandler 创建集群监控处理器
func NewClusterHandler(cm *cluster.Manager, sched *scheduler.Scheduler) *ClusterHandler {
	return &ClusterHandler{
		clusterManager: cm,
		scheduler:      sched,
	}
}

// NodeMetrics 节点指标
type NodeMetrics struct {
	NodeID          string  `json:"node_id"`
	State           string  `json:"state"`           // leader, follower, candidate
	IsLeader        bool    `json:"is_leader"`
	Term            uint64  `json:"term"`
	VotedFor        string  `json:"voted_for"`
	LastHeartbeat   int64   `json:"last_heartbeat"`
	
	// 系统资源
	CPUPercent      float64 `json:"cpu_percent"`
	MemoryUsedMB    float64 `json:"memory_used_mb"`
	MemoryPercent   float64 `json:"memory_percent"`
	GoroutineCount  int     `json:"goroutine_count"`
	
	// 任务调度
	RunningTasks    int     `json:"running_tasks"`
	WaitingTasks    int     `json:"waiting_tasks"`
	TotalTasksInWheel int   `json:"total_tasks_in_wheel"`
	
	// 性能指标
	Uptime          int64   `json:"uptime"`           // 运行时间（秒）
	LastUpdateTime  int64   `json:"last_update_time"` // 最后更新时间
}

// ClusterMetrics 集群整体指标
type ClusterMetrics struct {
	ClusterHealthy  bool          `json:"cluster_healthy"`
	Leader          string        `json:"leader"`
	TotalNodes      int           `json:"total_nodes"`
	HealthyNodes    int           `json:"healthy_nodes"`
	Nodes           []NodeMetrics `json:"nodes"`
	
	// 集群汇总
	TotalRunningTasks int     `json:"total_running_tasks"`
	TotalWaitingTasks int     `json:"total_waiting_tasks"`
	TotalMemoryMB     float64 `json:"total_memory_mb"`
	AvgCPUPercent     float64 `json:"avg_cpu_percent"`
}

// GetClusterMetrics 获取集群监控指标
func (h *ClusterHandler) GetClusterMetrics(c *gin.Context) {
	// 获取当前节点的 Raft 状态
	raftStatus := h.clusterManager.GetRaftStatus()
	
	// 获取当前节点的系统指标
	currentMetrics, err := h.getCurrentNodeMetrics(raftStatus)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to get current node metrics: " + err.Error(),
		})
		return
	}
	
	// 构建集群指标（目前只有当前节点的数据）
	// TODO: 未来可以通过 Raft 同步获取其他节点的指标
	metrics := ClusterMetrics{
		ClusterHealthy:  raftStatus.State == raft.StateLeader || raftStatus.State == raft.StateFollower,
		Leader:          getLeaderID(raftStatus),
		TotalNodes:      3, // 从配置读取
		HealthyNodes:    1, // 当前只能确定本节点健康
		Nodes:           []NodeMetrics{currentMetrics},
		
		// 当前只有单节点数据
		TotalRunningTasks: currentMetrics.RunningTasks,
		TotalWaitingTasks: currentMetrics.WaitingTasks,
		TotalMemoryMB:     currentMetrics.MemoryUsedMB,
		AvgCPUPercent:     currentMetrics.CPUPercent,
	}
	
	c.JSON(http.StatusOK, metrics)
}

// getCurrentNodeMetrics 获取当前节点的详细指标
func (h *ClusterHandler) getCurrentNodeMetrics(raftStatus raft.RaftStatus) (NodeMetrics, error) {
	metrics := NodeMetrics{
		NodeID:         raftStatus.NodeID,
		State:          string(raftStatus.State),
		IsLeader:       raftStatus.State == raft.StateLeader,
		Term:           uint64(raftStatus.Term),
		VotedFor:       raftStatus.LeaderID,
		LastUpdateTime: time.Now().Unix(),
	}
	
	// 获取系统资源使用情况
	if err := h.collectSystemMetrics(&metrics); err != nil {
		return metrics, err
	}
	
	// 获取调度器任务统计
	h.collectSchedulerMetrics(&metrics)
	
	return metrics, nil
}

// collectSystemMetrics 收集系统指标
func (h *ClusterHandler) collectSystemMetrics(metrics *NodeMetrics) error {
	// CPU 使用率
	cpuPercents, err := cpu.Percent(100*time.Millisecond, false)
	if err == nil && len(cpuPercents) > 0 {
		metrics.CPUPercent = cpuPercents[0]
	}
	
	// 内存使用
	vmem, err := mem.VirtualMemory()
	if err == nil {
		// 获取当前进程的内存使用
		proc, err := process.NewProcess(int32(getCurrentPID()))
		if err == nil {
			memInfo, err := proc.MemoryInfo()
			if err == nil {
				metrics.MemoryUsedMB = float64(memInfo.RSS) / 1024 / 1024
				metrics.MemoryPercent = float64(memInfo.RSS) / float64(vmem.Total) * 100
			}
		}
	}
	
	// Goroutine 数量
	metrics.GoroutineCount = runtime.NumGoroutine()
	
	return nil
}

// collectSchedulerMetrics 收集调度器指标
func (h *ClusterHandler) collectSchedulerMetrics(metrics *NodeMetrics) {
	if h.scheduler == nil {
		return
	}
	
	// 获取正在运行的任务数
	metrics.RunningTasks = h.scheduler.GetRunningTasksCount()
	
	// 获取时间轮中的任务数（通过 time wheel 的统计）
	// TODO: 需要 scheduler 暴露时间轮中的任务数量
	metrics.TotalTasksInWheel = 0 // 暂时为0，等待实现
	
	// 等待任务 = 时间轮中的任务 - 正在运行的任务
	metrics.WaitingTasks = metrics.TotalTasksInWheel - metrics.RunningTasks
	if metrics.WaitingTasks < 0 {
		metrics.WaitingTasks = 0
	}
}

// 辅助函数
func getLeaderID(raftStatus raft.RaftStatus) string {
	if raftStatus.State == raft.StateLeader {
		return raftStatus.NodeID
	}
	return raftStatus.LeaderID
}

func getCurrentPID() int {
	return int(os.Getpid())
}
