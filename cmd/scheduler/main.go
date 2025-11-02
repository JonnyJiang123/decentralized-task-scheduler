package main

import (
	"context"
	"flag"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/api"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/cluster"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/cluster/raft"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/config"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/repository"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/scheduler"
	"github.com/jonnyjiang/decentralized-task-scheduler/pkg/logger"
	"go.uber.org/zap"
)

var (
	// Version 版本号（编译时注入）
	Version = "dev"
	// BuildTime 构建时间（编译时注入）
	BuildTime = "unknown"
)

func main() {
	// 捕获panic
	defer func() {
		if r := recover(); r != nil {
			fmt.Fprintf(os.Stderr, "PANIC: %v\n", r)
			os.Exit(1)
		}
	}()

	// 解析命令行参数
	var (
		configPath    = flag.String("config", "", "配置文件路径")
		port          = flag.Int("port", 0, "HTTP 服务端口")
		logLevel      = flag.String("log-level", "", "日志级别 (debug|info|warn|error)")
		version       = flag.Bool("version", false, "显示版本信息")
		clusterMode   = flag.Bool("cluster", false, "启用集群模式")
		nodeID        = flag.String("node-id", "", "节点 ID (集群模式必需)")
		clusterConfig = flag.String("cluster-config", "cluster.config.json", "集群配置文件路径")
	)
	flag.Parse()

	// 显示版本信息
	if *version {
		fmt.Printf("Version: %s\nBuild Time: %s\n", Version, BuildTime)
		os.Exit(0)
	}

	// 加载配置
	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// 命令行参数覆盖配置
	if *port > 0 {
		cfg.Server.Port = *port
	}
	if *logLevel != "" {
		cfg.Log.Level = *logLevel
	}

	// 环境变量覆盖（用于容器化部署）
	if envPort := os.Getenv("HTTP_PORT"); envPort != "" {
		var httpPort int
		if _, err := fmt.Sscanf(envPort, "%d", &httpPort); err == nil {
			cfg.Server.Port = httpPort
		}
	}
	if envNodeID := os.Getenv("NODE_ID"); envNodeID != "" {
		*nodeID = envNodeID
	}
	if envClusterMode := os.Getenv("CLUSTER_MODE"); envClusterMode == "true" {
		*clusterMode = true
	}
	if envClusterConfig := os.Getenv("CLUSTER_CONFIG"); envClusterConfig != "" {
		*clusterConfig = envClusterConfig
	}

	// 集群模式验证
	if *clusterMode && *nodeID == "" {
		fmt.Fprintf(os.Stderr, "Cluster mode requires --node-id or NODE_ID environment variable\n")
		os.Exit(1)
	}
	// 验证配置
	if err := cfg.Validate(); err != nil {
		fmt.Fprintf(os.Stderr, "Invalid config: %v\n", err)
		os.Exit(1)
	}

	// 初始化日志
	if err := logger.Init(logger.Config{
		Level:      cfg.Log.Level,
		Format:     cfg.Log.Format,
		OutputPath: cfg.Log.OutputPath,
	}); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to init logger: %v\n", err)
		os.Exit(1)
	}
	defer logger.Sync()

	logger.Info("Starting task scheduler",
		zap.String("version", Version),
		zap.String("build_time", BuildTime),
		zap.Int("port", cfg.Server.Port),
	)

	// 初始化数据库
	db, err := repository.NewDatabase(&cfg.Database)
	if err != nil {
		logger.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer db.Close()

	// 运行数据库迁移
	if err := db.AutoMigrate(); err != nil {
		logger.Fatal("Failed to migrate database", zap.Error(err))
	}

	// 创建 Repository 实例
	taskRepo := repository.NewSQLiteTaskRepository(db.DB())
	defer taskRepo.Close() // 确保缓存刷盘
	
	// 创建ExecutionRepository（带WAL路径）
	walPath := "./data/execution.wal"
	execRepo, err := repository.NewSQLiteExecutionRepository(db.DB(), walPath)
	if err != nil {
		logger.Fatal("Failed to create execution repository", zap.Error(err))
	}

	// 初始化调度器
	taskScheduler := scheduler.NewScheduler(
		&cfg.Scheduler,
		taskRepo,
		execRepo,
	)

	// 启动调度器
	if err := taskScheduler.Start(); err != nil {
		logger.Fatal("Failed to start scheduler", zap.Error(err))
	}
	defer taskScheduler.Stop()

	// 初始化集群管理器（如果启用）
	var clusterMgr *cluster.Manager
	if *clusterMode {
		logger.Info("Initializing cluster mode",
			zap.String("node_id", *nodeID),
			zap.String("cluster_config", *clusterConfig),
		)

		// 加载集群配置
		clusterCfg := cluster.ManagerConfig{
			NodeID:              *nodeID,
			ConfigPath:          *clusterConfig,
			ElectionTimeoutMin:  150 * time.Millisecond,
			ElectionTimeoutMax:  300 * time.Millisecond,
			HeartbeatInterval:   50 * time.Millisecond,
		}

		clusterMgr, err = cluster.NewManager(clusterCfg)
		if err != nil {
			logger.Fatal("Failed to create cluster manager", zap.Error(err))
		}

		// 启动集群管理器
		if err := clusterMgr.Start(); err != nil {
			logger.Fatal("Failed to start cluster manager", zap.Error(err))
		}
		defer clusterMgr.Stop()

		logger.Info("Cluster manager started", zap.String("node_id", *nodeID))
	}

	// 设置 Gin 模式
	if cfg.Log.Level == "debug" {
		gin.SetMode(gin.DebugMode)
	} else {
		gin.SetMode(gin.ReleaseMode)
	}

	// 创建 Gin 引擎
	engine := gin.New()

	// 配置路由（传入调度器实例和workerID）
	router := api.NewRouter(taskRepo, execRepo, taskScheduler, cfg.Scheduler.WorkerID)
	
	// 如果启用集群模式，设置集群管理器
	if *clusterMode && clusterMgr != nil {
		router.SetClusterManager(clusterMgr, taskScheduler)
	}
	
	router.Setup(engine)

	// 如果启用集群模式，注册 Raft 路由
	if *clusterMode && clusterMgr != nil {
		raftHandler := raft.NewHTTPHandler(clusterMgr.GetRaftNode())
		raftHandler.RegisterRoutes(engine)
		logger.Info("Raft HTTP routes registered")
	}

	// 创建 HTTP 服务器（高性能配置）
	server := &http.Server{
		Addr:              fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port),
		Handler:           engine,
		ReadTimeout:       cfg.Server.ReadTimeout,
		WriteTimeout:      cfg.Server.WriteTimeout,
		MaxHeaderBytes:    1 << 20, // 1MB
		ReadHeaderTimeout: 10 * time.Second,
		IdleTimeout:       120 * time.Second,
	}

	// 启动服务器
	go func() {
		logger.Info("HTTP server started", zap.String("addr", server.Addr))
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	// 等待中断信号
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("Shutting down server...")

	// 优雅关闭
	ctx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		logger.Error("Server forced to shutdown", zap.Error(err))
	}

	logger.Info("Server exited")
}
