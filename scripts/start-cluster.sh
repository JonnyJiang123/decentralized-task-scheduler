#!/usr/bin/env bash
# Start a 3-node Raft cluster in Go

# Cleanup function to stop all nodes
cleanup() {
  echo ""
  echo "🛑 Stopping all nodes..."
  kill $(jobs -p) 2>/dev/null
  wait
  echo "✅ Stopped"
  exit 0
}

trap cleanup SIGINT SIGTERM

echo "🌐 Starting 3-node Raft cluster"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo ""

# Build the scheduler
echo "� Building scheduler..."
go build -o bin/scheduler cmd/scheduler/main.go

if [ $? -ne 0 ]; then
  echo "❌ Build failed!"
  exit 1
fi

# Create data directories
for node in node-1 node-2 node-3; do
  mkdir -p data/cluster/$node
done

# Start node 1
echo "📡 Starting node-1 (port 8081)..."
NODE_ID=node-1 HTTP_PORT=8081 DATA_DIR=data/cluster/node-1 \
  CLUSTER_MODE=true CLUSTER_CONFIG=cluster.config.json \
  ./bin/scheduler &

sleep 2

# Start node 2
echo "📡 Starting node-2 (port 8082)..."
NODE_ID=node-2 HTTP_PORT=8082 DATA_DIR=data/cluster/node-2 \
  CLUSTER_MODE=true CLUSTER_CONFIG=cluster.config.json \
  ./bin/scheduler &

sleep 2

# Start node 3
echo "📡 Starting node-3 (port 8083)..."
NODE_ID=node-3 HTTP_PORT=8083 DATA_DIR=data/cluster/node-3 \
  CLUSTER_MODE=true CLUSTER_CONFIG=cluster.config.json \
  ./bin/scheduler &

echo ""
echo "✅ All nodes started"
echo ""
echo "Access URLs:"
echo "  Node 1: http://localhost:8081"
echo "  Node 2: http://localhost:8082"
echo "  Node 3: http://localhost:8083"
echo ""
echo "Check Raft status:"
echo "  curl http://localhost:8081/raft/status"
echo "  curl http://localhost:8082/raft/status"
echo "  curl http://localhost:8083/raft/status"
echo ""
echo "Press Ctrl+C to stop all nodes"
echo ""

# Wait for all background processes
wait

