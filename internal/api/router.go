package api

import (
	"github.com/gin-gonic/gin"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/api/handler"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/api/middleware"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/cluster"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/repository"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/scheduler"

)

// Router 路由配置
type Router struct {
	taskHandler      *handler.TaskHandler
	executionHandler *handler.ExecutionHandler
	metricsHandler   *handler.MetricsHandler
	clusterHandler   *handler.ClusterHandler
}

// NewRouter 创建路由实例
func NewRouter(taskRepo repository.TaskRepository, execRepo repository.ExecutionRepository, sched *scheduler.Scheduler, workerID string) *Router {
	return &Router{
		taskHandler:      handler.NewTaskHandler(taskRepo, sched),
		executionHandler: handler.NewExecutionHandler(execRepo, taskRepo),
		metricsHandler:   handler.NewMetricsHandler(sched, execRepo, workerID),
		clusterHandler:   nil, // 在 SetClusterManager 中设置
	}
}

// SetClusterManager 设置集群管理器（可选）
func (r *Router) SetClusterManager(cm *cluster.Manager, sched *scheduler.Scheduler) {
	if cm != nil {
		r.clusterHandler = handler.NewClusterHandler(cm, sched)
	}
}

// Setup 配置路由
func (r *Router) Setup(engine *gin.Engine) {
	// 加载HTML模板
	engine.LoadHTMLGlob("templates/*.html")
	
	// 静态文件服务
	engine.Static("/static", "./static")
	
	// 全局中间件
	engine.Use(middleware.Recovery())
	engine.Use(middleware.Logger())
	engine.Use(middleware.CORS())

	// 页面路由
	engine.GET("/", func(c *gin.Context) {
		c.Redirect(302, "/tasks")
	})
	engine.GET("/tasks", func(c *gin.Context) {
		c.HTML(200, "tasks.html", gin.H{})
	})
	engine.GET("/executions", func(c *gin.Context) {
		c.HTML(200, "executions.html", gin.H{})
	})
	engine.GET("/metrics", func(c *gin.Context) {
		c.HTML(200, "metrics.html", gin.H{})
	})
	engine.GET("/cluster", func(c *gin.Context) {
		c.HTML(200, "cluster.html", gin.H{})
	})

	// API 路由组
	api := engine.Group("/api")
	{
		// 健康检查
		api.GET("/health", func(c *gin.Context) {
			c.JSON(200, gin.H{
				"status": "ok",
				"time":   c.GetHeader("Date"),
			})
		})

		// 系统指标监控
		api.GET("/metrics", r.metricsHandler.GetMetrics)
		
		// 集群监控（如果启用）
		if r.clusterHandler != nil {
			api.GET("/cluster/metrics", r.clusterHandler.GetClusterMetrics)
		}

		// 任务管理
		tasks := api.Group("/tasks")
		{
			tasks.POST("", r.taskHandler.CreateTask)                       // 创建任务
			tasks.POST("/batch/create", r.taskHandler.CreateTasksBatch)    // 批量创建任务
			tasks.GET("", r.taskHandler.ListTasks)                         // 获取任务列表
			tasks.GET("/:id", r.taskHandler.GetTask)                       // 获取任务详情
			tasks.PUT("/:id", r.taskHandler.UpdateTask)                    // 更新任务
			tasks.DELETE("/:id", r.taskHandler.DeleteTask)                 // 删除任务
			tasks.POST("/:id/pause", r.taskHandler.PauseTask)              // 暂停任务
			tasks.POST("/:id/resume", r.taskHandler.ResumeTask)            // 恢复任务
			tasks.GET("/:id/executions", r.executionHandler.GetTaskExecutions) // 获取任务执行记录
			tasks.GET("/:id/stats", r.executionHandler.GetTaskStats)           // 获取任务统计
			tasks.GET("/:id/trend", r.executionHandler.GetTaskTrendStats)      // 获取任务趋势统计
		}

		// 执行记录管理
		executions := api.Group("/executions")
		{
			executions.GET("", r.executionHandler.ListExecutions)           // 获取执行记录列表
			executions.GET("/:id", r.executionHandler.GetExecution)         // 获取执行记录详情
			executions.GET("/stats", r.executionHandler.GetStats)           // 获取统计数据
			executions.GET("/trend", r.executionHandler.GetGlobalTrendStats) // 获取全局趋势统计
			executions.POST("/cleanup", r.executionHandler.DeleteOldExecutions) // 清理旧记录
		}
	}
}
