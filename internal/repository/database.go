package repository

import (
	"fmt"
	"time"

	"github.com/glebarez/sqlite"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/config"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/model"
	"github.com/jonnyjiang/decentralized-task-scheduler/pkg/logger"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// Database 数据库管理器
type Database struct {
db *gorm.DB
}

// NewDatabase 创建数据库实例
func NewDatabase(cfg *config.DatabaseConfig) (*Database, error) {
	// 配置 GORM 日志
	gormConfig := &gorm.Config{
		Logger: gormlogger.Default.LogMode(gormlogger.Silent),
		NowFunc: func() time.Time {
			return time.Now()
		},
		// 启用预编译语句缓存
		PrepareStmt: true,
		// 跳过默认事务（提升性能）
		SkipDefaultTransaction: true,
	}

	// 连接数据库
	// 优化SQLite参数：
	// - journal_mode=WAL: Write-Ahead Log模式，支持并发读写
	// - busy_timeout=30000: 等待锁释放30秒（大幅增加）
	// - synchronous=NORMAL: 平衡性能和安全性
	// - cache_size=-20000: 20MB缓存（负数表示KB）
	// - temp_store=MEMORY: 临时表在内存中
	// - mmap_size=30000000000: 30GB内存映射
	dsn := cfg.DSN + "?_journal_mode=WAL&_busy_timeout=30000&_synchronous=NORMAL&_cache_size=-20000&_temp_store=MEMORY&_mmap_size=30000000000"
	db, err := gorm.Open(sqlite.Open(dsn), gormConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	// 配置连接池（大幅增加以支持高并发）
	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("failed to get database instance: %w", err)
	}

	// 连接池配置：支持高并发写入
	maxOpenConns := cfg.MaxOpenConns
	if maxOpenConns < 200 {
		maxOpenConns = 200 // 至少200个连接
	}
	maxIdleConns := cfg.MaxIdleConns
	if maxIdleConns < 100 {
		maxIdleConns = 100 // 至少100个空闲连接
	}

	sqlDB.SetMaxOpenConns(maxOpenConns)
	sqlDB.SetMaxIdleConns(maxIdleConns)
	sqlDB.SetConnMaxLifetime(30 * time.Minute)
	sqlDB.SetConnMaxIdleTime(10 * time.Minute) // 空闲连接超时

	logger.Sugar.Infow("Database connected successfully",
		"dsn", cfg.DSN,
		"max_open_conns", maxOpenConns,
		"max_idle_conns", maxIdleConns,
		"wal_mode", true,
	)

	return &Database{db: db}, nil
}// AutoMigrate 自动迁移数据库表
func (d *Database) AutoMigrate() error {
logger.Sugar.Info("Running database migrations...")

// 迁移所有模型
if err := d.db.AutoMigrate(
&model.Task{},
&model.Execution{},
); err != nil {
return fmt.Errorf("failed to migrate database: %w", err)
}

// 创建索引
if err := d.createIndexes(); err != nil {
return fmt.Errorf("failed to create indexes: %w", err)
}

logger.Sugar.Info("Database migrations completed successfully")
return nil
}

// createIndexes 创建索引
func (d *Database) createIndexes() error {
// Task 索引
if err := d.db.Exec(`CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks(status)`).Error; err != nil {
return err
}
if err := d.db.Exec(`CREATE INDEX IF NOT EXISTS idx_tasks_next_run_at ON tasks(next_run_at)`).Error; err != nil {
return err
}
if err := d.db.Exec(`CREATE INDEX IF NOT EXISTS idx_tasks_type ON tasks(type)`).Error; err != nil {
return err
}

// Execution 索引
if err := d.db.Exec(`CREATE INDEX IF NOT EXISTS idx_executions_task_id ON executions(task_id)`).Error; err != nil {
return err
}
if err := d.db.Exec(`CREATE INDEX IF NOT EXISTS idx_executions_success ON executions(success)`).Error; err != nil {
return err
}
if err := d.db.Exec(`CREATE INDEX IF NOT EXISTS idx_executions_start_time ON executions(start_time)`).Error; err != nil {
return err
}

return nil
}

// DB 获取原始数据库连接
func (d *Database) DB() *gorm.DB {
return d.db
}

// Close 关闭数据库连接
func (d *Database) Close() error {
sqlDB, err := d.db.DB()
if err != nil {
return err
}
return sqlDB.Close()
}

// Transaction 执行事务
func (d *Database) Transaction(fn func(*gorm.DB) error) error {
return d.db.Transaction(fn)
}

// Ping 检查数据库连接
func (d *Database) Ping() error {
sqlDB, err := d.db.DB()
if err != nil {
return err
}
return sqlDB.Ping()
}
