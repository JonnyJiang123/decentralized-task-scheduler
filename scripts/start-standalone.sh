#!/usr/bin/env bash
# 单机模式启动示例

echo "🚀 启动单机模式任务调度系统"
echo ""

bun run start.ts \
  --mode standalone \
  --port 3000 \
  --log-level info
