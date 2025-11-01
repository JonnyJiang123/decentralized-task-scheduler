#!/usr/bin/env bash
# 快速演示双部署模式
# 展示单机和集群模式的启动和基本功能

set -e

echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "🚀 Bun 高性能任务调度系统 - 双部署模式演示"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

# 清理函数
cleanup() {
  echo ""
  echo "🧹 清理环境..."
  pkill -f "bun run start.ts" 2>/dev/null || true
  sleep 1
  echo "✅ 清理完成"
}

trap cleanup EXIT

# ===== Part 1: 单机模式演示 =====
echo "📦 第一部分：单机模式演示"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""
echo "✨ 特点："
echo "  - 零配置，开箱即用"
echo "  - 适合开发和小规模部署"
echo "  - 所有任务在单节点处理"
echo ""

echo "🔄 启动单机模式..."
bun run start.ts --port 4000 --log-level error &
STANDALONE_PID=$!
sleep 3

echo ""
echo "✅ 单机模式已启动 (PID: $STANDALONE_PID)"
echo ""
echo "🌐 访问地址："
echo "  - Web UI: http://localhost:4000/ui"
echo "  - API: http://localhost:4000/api/health"
echo ""

echo "📊 检查健康状态..."
HEALTH=$(curl -s http://localhost:4000/api/health)
echo "$HEALTH" | jq .
echo ""

echo "📋 创建测试任务..."
TASK=$(curl -s -X POST http://localhost:4000/api/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "type": "once",
    "payload": {"message": "单机模式测试任务"},
    "executeAt": "'$(date -u -d '+1 minute' +%Y-%m-%dT%H:%M:%SZ)'"
  }')
TASK_ID=$(echo "$TASK" | jq -r .id)
echo "✅ 任务已创建: $TASK_ID"
echo "$TASK" | jq .
echo ""

echo "⏸️  按 Enter 继续到集群模式演示..."
read

# 停止单机模式
echo "🛑 停止单机模式..."
kill $STANDALONE_PID 2>/dev/null || true
sleep 2

# ===== Part 2: 集群模式演示 =====
echo ""
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "🌐 第二部分：集群模式演示（3节点）"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""
echo "✨ 特点："
echo "  - Raft 协议保证一致性"
echo "  - 16384 哈希槽自动分片"
echo "  - Leader 自动选举"
echo "  - 分布式容错"
echo ""

echo "🔄 启动节点 1 (Leader 候选)..."
bun run start.ts \
  --mode cluster \
  --config ./cluster.config.json \
  --node-id node-1 \
  --port 5000 \
  --raft-port 5100 \
  --enable-raft \
  --log-level error &
NODE1_PID=$!
sleep 3

echo "🔄 启动节点 2..."
bun run start.ts \
  --mode cluster \
  --config ./cluster.config.json \
  --node-id node-2 \
  --port 5001 \
  --raft-port 5101 \
  --enable-raft \
  --log-level error &
NODE2_PID=$!
sleep 3

echo "🔄 启动节点 3..."
bun run start.ts \
  --mode cluster \
  --config ./cluster.config.json \
  --node-id node-3 \
  --port 5002 \
  --raft-port 5102 \
  --enable-raft \
  --log-level error &
NODE3_PID=$!
sleep 3

echo ""
echo "✅ 集群已启动"
echo "  - 节点 1 PID: $NODE1_PID (http://localhost:5000)"
echo "  - 节点 2 PID: $NODE2_PID (http://localhost:5001)"
echo "  - 节点 3 PID: $NODE3_PID (http://localhost:5002)"
echo ""

echo "📊 检查各节点健康状态..."
echo ""
for port in 5000 5001 5002; do
  echo "节点 localhost:$port:"
  curl -s http://localhost:$port/api/health | jq '{status, nodeId}'
  echo ""
done

echo "📊 检查哈希槽分配..."
echo ""
echo "节点 1 (localhost:5000):"
curl -s http://localhost:5000/api/scheduler/status | jq '.hashSlots | {nodeCount, localSlots, totalSlots}'
echo ""
echo "节点 2 (localhost:5001):"
curl -s http://localhost:5001/api/scheduler/status | jq '.hashSlots | {nodeCount, localSlots, totalSlots}'
echo ""
echo "节点 3 (localhost:5002):"
curl -s http://localhost:5002/api/scheduler/status | jq '.hashSlots | {nodeCount, localSlots, totalSlots}'
echo ""

echo "📋 通过节点 1 创建测试任务..."
TASK=$(curl -s -X POST http://localhost:5000/api/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "type": "once",
    "payload": {"message": "集群模式测试任务"},
    "executeAt": "'$(date -u -d '+1 minute' +%Y-%m-%dT%H:%M:%SZ)'"
  }')
CLUSTER_TASK_ID=$(echo "$TASK" | jq -r .id)
echo "✅ 任务已创建: $CLUSTER_TASK_ID"
echo "$TASK" | jq .
echo ""

echo "🔍 验证任务同步到其他节点..."
sleep 2
echo ""
echo "从节点 2 查询任务:"
curl -s http://localhost:5001/api/tasks/$CLUSTER_TASK_ID | jq '{id, type, status}'
echo ""
echo "从节点 3 查询任务:"
curl -s http://localhost:5002/api/tasks/$CLUSTER_TASK_ID | jq '{id, type, status}'
echo ""

echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "🎉 演示完成！"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""
echo "📝 总结："
echo "  ✅ 单机模式：简单快速，适合开发"
echo "  ✅ 集群模式：高可用，适合生产"
echo "  ✅ 任务自动同步到所有节点"
echo "  ✅ 哈希槽均衡分配"
echo ""
echo "🌐 集群访问地址："
echo "  - 节点 1: http://localhost:5000/ui"
echo "  - 节点 2: http://localhost:5001/ui"
echo "  - 节点 3: http://localhost:5002/ui"
echo ""
echo "⏸️  按 Ctrl+C 停止所有节点..."

# 等待用户中断
wait
