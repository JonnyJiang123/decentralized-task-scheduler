package repository_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/jonnyjiang/decentralized-task-scheduler/internal/config"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/model"
	"github.com/jonnyjiang/decentralized-task-scheduler/internal/repository"
	"github.com/jonnyjiang/decentralized-task-scheduler/pkg/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func init() {
	// 初始化 logger 用于测试
	logger.Init(logger.Config{
		Level:      "info",
		Format:     "console",
		OutputPath: "stdout",
	})
}

func setupTestDB(t *testing.T) *repository.Database {
	cfg := &config.DatabaseConfig{
		DSN:          ":memory:",
		MaxOpenConns: 10,
		MaxIdleConns: 5,
		MaxLifetime:  3600,
	}
	db, err := repository.NewDatabase(cfg)
	require.NoError(t, err)
	err = db.AutoMigrate()
	require.NoError(t, err)
	return db
}

func TestDatabaseConnection(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()
	
	assert.NotNil(t, db)
	err := db.Ping()
	assert.NoError(t, err)
}

func TestTaskRepository_CreateAndGet(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := repository.NewSQLiteTaskRepository(db.DB())
	ctx := context.Background()

	now := time.Now()
	task := &model.Task{
		ID:         "test-task-1",
		Name:       "Test Task",
		URL:        "http://example.com/api",
		Type:       model.TaskTypeOnce,
		Timeout:    30000,
		RetryCount: 3,
		Status:     model.TaskStatusActive,
		NextRunAt:  &now,
	}

	err := repo.Create(ctx, task)
	require.NoError(t, err)

	fetched, err := repo.GetByID(ctx, "test-task-1")
	require.NoError(t, err)
	require.NotNil(t, fetched)
	assert.Equal(t, "Test Task", fetched.Name)
	assert.Equal(t, "http://example.com/api", fetched.URL)
}

func TestTaskRepository_List(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := repository.NewSQLiteTaskRepository(db.DB())
	ctx := context.Background()

	for i := 1; i <= 3; i++ {
		task := &model.Task{
			ID:     fmt.Sprintf("task-%d", i),
			Name:   fmt.Sprintf("Task %d", i),
			URL:    "http://example.com",
			Type:   model.TaskTypeOnce,
			Status: model.TaskStatusActive,
		}
		require.NoError(t, repo.Create(ctx, task))
	}

	tasks, err := repo.List(ctx, 0, 10)
	require.NoError(t, err)
	assert.Len(t, tasks, 3)

	count, err := repo.Count(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(3), count)
}

func TestExecutionRepository_CreateAndGet(t *testing.T) {
	db := setupTestDB(t)
	defer db.Close()

	repo := repository.NewSQLiteExecutionRepository(db.DB())
	ctx := context.Background()

	exec := &model.Execution{
		TaskID:    "test-task-1",
		TaskName:  "Test Task",
		Success:   true,
		StartTime: time.Now().Unix() * 1000,
		EndTime:   time.Now().Unix() * 1000,
		Duration:  100,
		WorkerID:  "worker-1",
	}

	err := repo.Create(ctx, exec)
	require.NoError(t, err)

	count, err := repo.Count(ctx)
	require.NoError(t, err)
	assert.Equal(t, int64(1), count)
}
