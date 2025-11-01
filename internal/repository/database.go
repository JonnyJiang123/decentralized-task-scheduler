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
}

// 连接数据库
db, err := gorm.Open(sqlite.Open(cfg.DSN), gormConfig)
if err != nil {
return nil, fmt.Errorf("failed to connect to database: %w", err)
}

// 配置连接池
sqlDB, err := db.DB()
if err != nil {
return nil, fmt.Errorf("failed to get database instance: %w", err)
}

sqlDB.SetMaxOpenConns(cfg.MaxOpenConns)
sqlDB.SetMaxIdleConns(cfg.MaxIdleConns)
sqlDB.SetConnMaxLifetime(time.Duration(cfg.MaxLifetime) * time.Second)

logger.Sugar.Infow("Database connected successfully",
"dsn", cfg.DSN,
"max_open_conns", cfg.MaxOpenConns,
"max_idle_conns", cfg.MaxIdleConns,
)

return &Database{db: db}, nil
}

// AutoMigrate 自动迁移数据库表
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
