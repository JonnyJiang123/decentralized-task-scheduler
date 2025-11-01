#!/usr/bin/env bash
# 集群模式启动示例 - 3节点集群

# 终止所有后台进程
cleanup() {
  echo ""
  echo "🛑 停止所有节点..."
  kill $(jobs -p) 2>/dev/null
  wait
  echo "✅ 已停止"
  exit 0
}

trap cleanup SIGINT SIGTERM

echo "🌐 启动3节点集群模式"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

# 启动节点 1
echo "📡 启动 node-1 (Leader候选) ..."
bun run start.ts \
  --mode cluster \
  --config ./cluster.config.json \
  --node-id node-1 \
  --port 3000 \
  --raft-port 3100 \
  --enable-raft \
  --log-level info &

sleep 2

# 启动节点 2
echo "📡 启动 node-2 ..."
bun run start.ts \
  --mode cluster \
  --config ./cluster.config.json \
  --node-id node-2 \
  --port 3001 \
  --raft-port 3101 \
  --enable-raft \
  --log-level info &

sleep 2

# 启动节点 3
echo "📡 启动 node-3 ..."
bun run start.ts \
  --mode cluster \
  --config ./cluster.config.json \
  --node-id node-3 \
  --port 3002 \
  --raft-port 3102 \
  --enable-raft \
  --log-level info &

echo ""
echo "✅ 所有节点已启动"
echo ""
echo "访问地址:"
echo "  Node 1: http://localhost:3000/ui"
echo "  Node 2: http://localhost:3001/ui"
echo "  Node 3: http://localhost:3002/ui"
echo ""
echo "按 Ctrl+C 停止所有节点"
echo ""

# 等待所有后台进程
wait
