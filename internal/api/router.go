package api

import (
	"github.com/gin-gonic/gin"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/api/handler"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/api/middleware"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/repository"
)

// Router 路由配置
type Router struct {
	taskHandler      *handler.TaskHandler
	executionHandler *handler.ExecutionHandler
}

// NewRouter 创建路由实例
func NewRouter(taskRepo repository.TaskRepository, execRepo repository.ExecutionRepository) *Router {
	return &Router{
		taskHandler:      handler.NewTaskHandler(taskRepo),
		executionHandler: handler.NewExecutionHandler(execRepo, taskRepo),
	}
}

// Setup 配置路由
func (r *Router) Setup(engine *gin.Engine) {
	// 全局中间件
	engine.Use(middleware.Recovery())
	engine.Use(middleware.Logger())
	engine.Use(middleware.CORS())

	// 静态文件服务（前端页面）
	engine.Static("/assets", "./web/dist/assets")
	engine.StaticFile("/", "./web/dist/index.html")
	engine.StaticFile("/favicon.ico", "./web/dist/favicon.ico")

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

		// 任务管理
		tasks := api.Group("/tasks")
		{
			tasks.POST("", r.taskHandler.CreateTask)            // 创建任务
			tasks.GET("", r.taskHandler.ListTasks)              // 获取任务列表
			tasks.GET("/:id", r.taskHandler.GetTask)            // 获取任务详情
			tasks.PUT("/:id", r.taskHandler.UpdateTask)         // 更新任务
			tasks.DELETE("/:id", r.taskHandler.DeleteTask)      // 删除任务
			tasks.POST("/:id/pause", r.taskHandler.PauseTask)   // 暂停任务
			tasks.POST("/:id/resume", r.taskHandler.ResumeTask) // 恢复任务
			tasks.GET("/:id/executions", r.executionHandler.GetTaskExecutions) // 获取任务执行记录
			tasks.GET("/:id/stats", r.executionHandler.GetTaskStats)           // 获取任务统计
		}

		// 执行记录管理
		executions := api.Group("/executions")
		{
			executions.GET("", r.executionHandler.ListExecutions)           // 获取执行记录列表
			executions.GET("/:id", r.executionHandler.GetExecution)         // 获取执行记录详情
			executions.GET("/stats", r.executionHandler.GetStats)           // 获取统计数据
			executions.POST("/cleanup", r.executionHandler.DeleteOldExecutions) // 清理旧记录
		}
	}
}
