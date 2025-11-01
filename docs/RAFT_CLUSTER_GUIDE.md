# Raft + 哈希槽集群部署指南

本文档说明如何使用新实现的 Raft 协议和哈希槽机制部署高可用任务调度集群。

## 📋 功能概述

### 架构特点
- **16384 个哈希槽**：任务通过 CRC16 算法映射到槽位
- **Raft 一致性**：所有节点通过 Raft 协议同步任务数据
- **数据完整性**：每个节点都有完整的任务列表
- **执行分片**：每个节点只执行分配给自己的槽位内的任务
- **高可用**：只要多数节点存活，集群就可用

### 工作原理

```
客户端 --> 任意节点 --> Leader节点 --> Raft日志 --> 所有节点
                                          ↓
                                    任务数据同步
                                          ↓
                        每个节点只执行自己的哈希槽任务
```

## 🚀 快速开始

### 1. 创建集群配置文件

创建 `cluster.config.json`:

```json
{
  "nodes": [
    {
      "id": "node-1",
      "host": "192.168.1.101",
      "port": 3000,
      "raftPort": 3100
    },
    {
      "id": "node-2", 
      "host": "192.168.1.102",
      "port": 3000,
      "raftPort": 3100
    },
    {
      "id": "node-3",
      "host": "192.168.1.103",
      "port": 3000,
      "raftPort": 3100
    }
  ]
}
```

**字段说明**:
- `id`: 节点唯一标识
- `host`: 节点IP地址
- `port`: HTTP API 端口
- `raftPort`: Raft RPC 通信端口

### 2. 启动节点（本地测试）

**节点 1**:
```bash
NODE_ID=node-1 \
PORT=3000 \
RAFT_PORT=3100 \
CLUSTER_CONFIG=./cluster.config.json \
ENABLE_RAFT=true \
bun run src/app.ts
```

**节点 2**:
```bash
NODE_ID=node-2 \
PORT=3001 \
RAFT_PORT=3101 \
CLUSTER_CONFIG=./cluster.config.json \
ENABLE_RAFT=true \
bun run src/app.ts
```

**节点 3**:
```bash
NODE_ID=node-3 \
PORT=3002 \
RAFT_PORT=3102 \
CLUSTER_CONFIG=./cluster.config.json \
ENABLE_RAFT=true \
bun run src/app.ts
```

### 3. 验证集群状态

检查 Raft 状态：
```bash
curl http://localhost:3000/api/raft/status
```

响应示例：
```json
{
  "nodeId": "node-1",
  "state": "leader",
  "term": 5,
  "leaderId": "node-1",
  "logLength": 120,
  "commitIndex": 115
}
```

检查哈希槽分配：
```bash
curl http://localhost:3000/api/cluster/slots
```

响应示例：
```json
{
  "totalSlots": 16384,
  "assignments": {
    "node-1": {
      "slots": 5462,
      "ranges": "0-5461"
    },
    "node-2": {
      "slots": 5461,
      "ranges": "5462-10922"
    },
    "node-3": {
      "slots": 5461,
      "ranges": "10923-16383"
    }
  }
}
```

## 📊 使用示例

### 创建任务

向任意节点发送请求（会自动转发到 Leader）：

```bash
curl -X POST http://localhost:3000/api/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "name": "示例任务",
    "url": "http://example.com/webhook",
    "type": "cron",
    "cronExpression": "*/5 * * * *"
  }'
```

### 查看任务

从任意节点查看所有任务：
```bash
curl http://localhost:3000/api/tasks
```

### 查看任务归属

检查任务属于哪个节点：
```bash
curl http://localhost:3000/api/tasks/task-123/owner
```

响应：
```json
{
  "taskId": "task-123",
  "slot": 8192,
  "ownerId": "node-2"
}
```

## 🔧 配置选项

### 环境变量

| 变量 | 说明 | 默认值 |
|------|------|--------|
| `NODE_ID` | 节点ID（必须与配置文件匹配） | - |
| `PORT` | HTTP API 端口 | 3000 |
| `RAFT_PORT` | Raft RPC 端口 | 3100 |
| `CLUSTER_CONFIG` | 集群配置文件路径 | ./cluster.config.json |
| `ENABLE_RAFT` | 是否启用 Raft | false |
| `ELECTION_TIMEOUT_MIN` | 选举超时最小值（ms） | 150 |
| `ELECTION_TIMEOUT_MAX` | 选举超时最大值（ms） | 300 |
| `HEARTBEAT_INTERVAL` | 心跳间隔（ms） | 100 |

### 应用配置

在代码中配置：

```typescript
import { ConfigManager } from './src/config/config';

const config = new ConfigManager({
  cluster: {
    nodeId: 'node-1',
    enableRaft: true,
    raftPort: 3100,
    configPath: './cluster.config.json'
  }
});
```

## 🧪 测试

### 单元测试

测试哈希槽功能：
```bash
bun test test/distributed/hash_slot.test.ts
```

### 集群测试

测试完整集群功能：
```bash
# 启动3节点集群测试
bun run scripts/test-raft-cluster.ts
```

## 🔍 故障排查

### 检查 Leader 状态

```bash
# 节点1
curl http://localhost:3000/api/raft/status | jq '.state'

# 节点2  
curl http://localhost:3001/api/raft/status | jq '.state'

# 节点3
curl http://localhost:3002/api/raft/status | jq '.state'
```

应该有一个节点是 `leader`，其他是 `follower`。

### 检查日志同步

```bash
# 查看各节点的日志长度
curl http://localhost:3000/api/raft/status | jq '.logLength'
curl http://localhost:3001/api/raft/status | jq '.logLength'
curl http://localhost:3002/api/raft/status | jq '.logLength'
```

所有节点的日志长度应该接近。

### 模拟节点故障

停止一个节点（例如 node-3），集群应该继续工作：

```bash
# 停止 node-3
# Ctrl+C 或 kill 进程

# 集群应该自动选举新 Leader（如果停的是 Leader）
# 剩余节点继续处理任务
```

## 📈 性能调优

### Raft 参数优化

- **减少选举超时**：加快故障恢复，但可能增加不必要的选举
- **增加心跳频率**：更快检测故障，但增加网络开销
- **批量日志追加**：减少 RPC 调用次数

### 哈希槽优化

- **槽位数量固定**：16384 是经过验证的最佳数量
- **CRC16 算法**：快速且分布均匀
- **虚拟节点**：不需要（已由槽位机制替代）

## 🌐 生产部署

### Docker Compose

```yaml
version: '3.8'
services:
  node-1:
    image: task-scheduler:latest
    environment:
      - NODE_ID=node-1
      - PORT=3000
      - RAFT_PORT=3100
      - ENABLE_RAFT=true
    ports:
      - "3000:3000"
      - "3100:3100"
    volumes:
      - ./cluster.config.json:/app/cluster.config.json

  node-2:
    image: task-scheduler:latest
    environment:
      - NODE_ID=node-2
      - PORT=3000
      - RAFT_PORT=3100
      - ENABLE_RAFT=true
    ports:
      - "3001:3000"
      - "3101:3100"
    volumes:
      - ./cluster.config.json:/app/cluster.config.json

  node-3:
    image: task-scheduler:latest
    environment:
      - NODE_ID=node-3
      - PORT=3000
      - RAFT_PORT=3100
      - ENABLE_RAFT=true
    ports:
      - "3002:3000"
      - "3102:3100"
    volumes:
      - ./cluster.config.json:/app/cluster.config.json
```

### Kubernetes

参考 `k8s/` 目录下的部署清单，添加 Raft 相关配置。

## 📚 相关文档

- [Raft 协议论文](https://raft.github.io/raft.pdf)
- [Redis Cluster 规范](https://redis.io/docs/reference/cluster-spec/)
- [项目架构文档](./docs/architecture.md)
- [API 参考](./docs/api_reference.md)

## ❓ 常见问题

**Q: 为什么选择 16384 个槽位？**  
A: 这是 Redis Cluster 验证过的最佳数量，平衡了分布均匀性和管理开销。

**Q: Raft 和之前的 Leader 选举有什么区别？**  
A: Raft 提供了强一致性保证，确保所有节点的数据完全一致，而之前的简单选举只是负载分配。

**Q: 如果 Leader 故障会怎样？**  
A: 剩余节点会自动选举新 Leader，整个过程通常在几百毫秒内完成。

**Q: 任务会重复执行吗？**  
A: 不会，每个任务的哈希槽是固定的，确保只有一个节点执行。

**Q: 如何添加新节点？**  
A: 更新配置文件，重启集群或使用动态添加 API（待实现）。
