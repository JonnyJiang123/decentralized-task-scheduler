package middleware

import (
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jonnyjiang/decentralized-task-scheduler/pkg/logger"
	"go.uber.org/zap"
)

// Logger 日志中间件
func Logger() gin.HandlerFunc {
	return func(c *gin.Context) {
		startTime := time.Now()

		// 处理请求
		c.Next()

		path := c.Request.URL.Path
		
		// Skip logging for Raft internal heartbeat requests
		// These happen every ~50ms and create too much noise
		if path == "/raft/append" && c.Request.Method == "POST" {
			return
		}
		
		// Log vote requests only if they fail (election events are important)
		if path == "/raft/vote" && c.Request.Method == "POST" {
			if c.Writer.Status() == 200 {
				return // Skip successful vote requests (normal heartbeat)
			}
		}

		// 计算耗时
		latency := time.Since(startTime)
		
		// 记录日志
		logger.Logger.Info("HTTP Request",
			zap.String("method", c.Request.Method),
			zap.String("path", path),
			zap.String("query", c.Request.URL.RawQuery),
			zap.Int("status", c.Writer.Status()),
			zap.Duration("latency", latency),
			zap.String("client_ip", c.ClientIP()),
			zap.String("user_agent", c.Request.UserAgent()),
			zap.Int("body_size", c.Writer.Size()),
		)
	}
}
