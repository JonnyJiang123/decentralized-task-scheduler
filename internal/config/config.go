package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

// Config 应用配置
type Config struct {
	Server    ServerConfig    `mapstructure:"server"`
	Database  DatabaseConfig  `mapstructure:"database"`
	Scheduler SchedulerConfig `mapstructure:"scheduler"`
	Log       LogConfig       `mapstructure:"log"`
}

// ServerConfig HTTP 服务器配置
type ServerConfig struct {
	Port            int           `mapstructure:"port"`
	Host            string        `mapstructure:"host"`
	ReadTimeout     time.Duration `mapstructure:"read_timeout"`
	WriteTimeout    time.Duration `mapstructure:"write_timeout"`
	ShutdownTimeout time.Duration `mapstructure:"shutdown_timeout"`
	EnableCORS      bool          `mapstructure:"enable_cors"`
}

// DatabaseConfig 数据库配置
type DatabaseConfig struct {
	Type         string `mapstructure:"type"` // sqlite, mysql
	DSN          string `mapstructure:"dsn"`
	MaxOpenConns int    `mapstructure:"max_open_conns"`
	MaxIdleConns int    `mapstructure:"max_idle_conns"`
	MaxLifetime  int    `mapstructure:"max_lifetime"` // 秒
}

// SchedulerConfig 调度器配置
type SchedulerConfig struct {
	WorkerID            string        `mapstructure:"worker_id"`
	MaxConcurrentTasks  int           `mapstructure:"max_concurrent_tasks"`
	ScanInterval        time.Duration `mapstructure:"scan_interval"`        // 扫描间隔
	HeartbeatInterval   time.Duration `mapstructure:"heartbeat_interval"`   // 心跳间隔
	ExecutionBufferSize int           `mapstructure:"execution_buffer_size"` // 执行结果缓冲区大小
	
	// 时间轮优化配置
	TimeWheelTickInterval time.Duration `mapstructure:"time_wheel_tick_interval"` // 时间轮tick间隔（默认50ms）
	TimeWheelSlots        int           `mapstructure:"time_wheel_slots"`         // 时间轮槽位数（默认2048）
	
	// Goroutine池配置
	WorkerPoolSize      int `mapstructure:"worker_pool_size"`       // Worker池大小（0=auto，默认CPU核心数*2）
	WorkerQueueSize     int `mapstructure:"worker_queue_size"`      // Worker任务队列大小（默认10000）
	
	// 背压机制配置
	EnableBackpressure  bool `mapstructure:"enable_backpressure"`   // 是否启用背压（默认true）
	BackpressureLimit   int  `mapstructure:"backpressure_limit"`    // 背压阈值（默认MaxConcurrentTasks*0.9）
	
	// 对象池配置
	EnableObjectPool    bool `mapstructure:"enable_object_pool"`     // 是否启用对象池（默认true）
}

// LogConfig 日志配置
type LogConfig struct {
	Level      string `mapstructure:"level"`       // debug, info, warn, error
	Format     string `mapstructure:"format"`      // json, console
	OutputPath string `mapstructure:"output_path"` // stdout, stderr, 或文件路径
}

// DefaultConfig 返回默认配置
func DefaultConfig() *Config {
	return &Config{
		Server: ServerConfig{
			Port:            3000,
			Host:            "0.0.0.0",
			ReadTimeout:     30 * time.Second,
			WriteTimeout:    30 * time.Second,
			ShutdownTimeout: 10 * time.Second,
			EnableCORS:      true,
		},
		Database: DatabaseConfig{
			Type:         "sqlite",
			DSN:          "./data/scheduler.db",
			MaxOpenConns: 10,
			MaxIdleConns: 5,
			MaxLifetime:  3600, // 1 hour
		},
		Scheduler: SchedulerConfig{
			WorkerID:            "",
			MaxConcurrentTasks:  1000,
			ScanInterval:        10 * time.Millisecond,
			HeartbeatInterval:   5 * time.Second,
			ExecutionBufferSize: 1000,
			
			// 时间轮优化配置（默认值）
			TimeWheelTickInterval: 50 * time.Millisecond, // 50ms tick精度
			TimeWheelSlots:        2048,                   // 2048槽位 = 102.4秒
			
			// Goroutine池配置（默认值）
			WorkerPoolSize:      0,     // 0表示自动（CPU核心数*2）
			WorkerQueueSize:     10000, // 1万任务队列
			
			// 背压机制（默认值）
			EnableBackpressure:  true,
			BackpressureLimit:   900,   // MaxConcurrentTasks的90%
			
			// 对象池（默认启用）
			EnableObjectPool:    true,
		},
		Log: LogConfig{
			Level:      "info",
			Format:     "json",
			OutputPath: "stdout",
		},
	}
}

// LoadConfig 加载配置
func LoadConfig(configPath string) (*Config, error) {
	// 设置默认值
	cfg := DefaultConfig()

	if configPath != "" {
		viper.SetConfigFile(configPath)
	} else {
		// 默认配置文件路径
		viper.SetConfigName("config")
		viper.SetConfigType("yaml")
		viper.AddConfigPath(".")
		viper.AddConfigPath("./config")
		viper.AddConfigPath("/etc/scheduler")
	}

	// 读取环境变量
	viper.AutomaticEnv()
	viper.SetEnvPrefix("SCHEDULER")

	// 尝试读取配置文件
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return nil, fmt.Errorf("failed to read config file: %w", err)
		}
		// 配置文件不存在，使用默认配置
	}

	// 解析配置
	if err := viper.Unmarshal(cfg); err != nil {
		return nil, fmt.Errorf("failed to unmarshal config: %w", err)
	}

	return cfg, nil
}

// Validate 验证配置
func (c *Config) Validate() error {
	if c.Server.Port <= 0 || c.Server.Port > 65535 {
		return fmt.Errorf("invalid server port: %d", c.Server.Port)
	}

	if c.Database.Type != "sqlite" && c.Database.Type != "mysql" {
		return fmt.Errorf("unsupported database type: %s", c.Database.Type)
	}

	if c.Database.DSN == "" {
		return fmt.Errorf("database DSN is required")
	}

	if c.Scheduler.MaxConcurrentTasks <= 0 {
		return fmt.Errorf("max_concurrent_tasks must be positive")
	}

	return nil
}
