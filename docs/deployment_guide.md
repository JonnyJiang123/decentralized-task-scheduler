# 部署指南

本文档介绍如何在不同模式下部署 Bun 高性能任务调度系统。

## 部署模式

系统支持两种部署模式：

### 1. 单机模式（Standalone Mode）

**适用场景**：
- 单机部署
- 小规模任务调度
- 开发和测试环境
- 无需高可用性的场景

**特点**：
- ✅ 部署简单，无需配置文件
- ✅ 零依赖，开箱即用
- ✅ 资源占用小
- ❌ 无分布式容错
- ❌ 无任务分片

**启动命令**：

```bash
# 默认启动（单机模式）
bun run start.ts

# 或使用 npm script
bun run start

# 指定端口
bun run start.ts --port 3000

# 指定日志级别
bun run start.ts --log-level debug
```

**环境变量**：

```bash
PORT=3000
LOG_LEVEL=info
LOCK_TYPE=memory
REPOSITORY_TYPE=memory
```

---

### 2. 集群模式（Cluster Mode）

**适用场景**：
- 多节点分布式部署
- 大规模任务调度（百万级+）
- 生产环境
- 需要高可用性和容错能力

**特点**：
- ✅ 分布式容错（Raft 协议）
- ✅ 自动任务分片（16384 哈希槽）
- ✅ Leader 自动选举
- ✅ 数据一致性保证
- ❌ 配置相对复杂
- ❌ 至少需要 3 个节点

**架构**：

```
┌─────────────┐      ┌─────────────┐      ┌─────────────┐
│   Node-1    │      │   Node-2    │      │   Node-3    │
│  (Leader)   │◄────►│ (Follower)  │◄────►│ (Follower)  │
│             │      │             │      │             │
│ Slots:      │      │ Slots:      │      │ Slots:      │
│ 0-5461      │      │ 5462-10922  │      │ 10923-16383 │
└─────────────┘      └─────────────┘      └─────────────┘
```

#### 配置文件

创建 `cluster.config.json`：

```json
{
  "nodes": [
    {
      "id": "node-1",
      "host": "localhost",
      "port": 3000,
      "raftPort": 3100
    },
    {
      "id": "node-2",
      "host": "localhost",
      "port": 3001,
      "raftPort": 3101
    },
    {
      "id": "node-3",
      "host": "localhost",
      "port": 3002,
      "raftPort": 3102
    }
  ]
}
```

#### 启动集群

**方式一：使用脚本（推荐）**

```bash
# 启动3节点集群
bun run start:cluster

# 或直接运行脚本
bash scripts/start-cluster.sh
```

**方式二：手动启动各节点**

```bash
# 终端 1 - 启动节点 1
bun run start.ts \
  --mode cluster \
  --config ./cluster.config.json \
  --node-id node-1 \
  --port 3000 \
  --raft-port 3100 \
  --enable-raft

# 终端 2 - 启动节点 2
bun run start.ts \
  --mode cluster \
  --config ./cluster.config.json \
  --node-id node-2 \
  --port 3001 \
  --raft-port 3101 \
  --enable-raft

# 终端 3 - 启动节点 3
bun run start.ts \
  --mode cluster \
  --config ./cluster.config.json \
  --node-id node-3 \
  --port 3002 \
  --raft-port 3102 \
  --enable-raft
```

---

## CLI 参数说明

```bash
bun run start.ts [选项]

选项:
  -m, --mode <mode>           部署模式: standalone 或 cluster
                              默认: standalone

  -c, --config <path>         集群配置文件路径（集群模式必需）
                              示例: ./cluster.config.json

  -n, --node-id <id>          节点ID（集群模式必需）
                              示例: node-1

  -p, --port <port>           HTTP API 端口
                              默认: 3000

  -r, --raft-port <port>      Raft RPC 端口（集群模式）
                              默认: 3100

  -e, --enable-raft           启用 Raft 协议（集群模式）
                              默认: false

  -l, --log-level <level>     日志级别: debug, info, warn, error
                              默认: info

  -h, --help                  显示帮助信息
```

---

## 访问地址

### 单机模式

- Web UI: http://localhost:3000/ui
- API 端点: http://localhost:3000/api/health
- 系统状态: http://localhost:3000/api/scheduler/status

### 集群模式

**Node 1:**
- Web UI: http://localhost:3000/ui
- API: http://localhost:3000/api/health

**Node 2:**
- Web UI: http://localhost:3001/ui
- API: http://localhost:3001/api/health

**Node 3:**
- Web UI: http://localhost:3002/ui
- API: http://localhost:3002/api/health

---

## 健康检查

### 检查节点状态

```bash
# 单机模式
curl http://localhost:3000/api/health

# 集群模式 - 检查所有节点
curl http://localhost:3000/api/health
curl http://localhost:3001/api/health
curl http://localhost:3002/api/health
```

### 检查调度器状态

```bash
curl http://localhost:3000/api/scheduler/status
```

---

## 生产部署建议

### 单机模式

1. **使用持久化存储**：
   ```bash
   REPOSITORY_TYPE=file FILE_REPOSITORY_PATH=/data/tasks
   ```

2. **配置日志级别**：
   ```bash
   LOG_LEVEL=warn
   ```

3. **使用进程管理器**：
   ```bash
   # PM2
   pm2 start "bun run start.ts" --name task-scheduler

   # systemd
   sudo systemctl enable task-scheduler
   sudo systemctl start task-scheduler
   ```

### 集群模式

1. **最少 3 个节点**（Raft 要求奇数节点）

2. **跨机房部署**（提高容错能力）

3. **使用 Redis 分布式锁**：
   ```bash
   LOCK_TYPE=redis REDIS_URL=redis://redis-cluster:6379
   ```

4. **使用 MySQL 持久化**：
   ```bash
   REPOSITORY_TYPE=mysql \
   DB_HOST=mysql-master \
   DB_PORT=3306 \
   DB_USER=scheduler \
   DB_PASSWORD=secret \
   DB_NAME=task_scheduler
   ```

5. **负载均衡配置**（Nginx 示例）：
   ```nginx
   upstream task_scheduler {
       server node1:3000;
       server node2:3001;
       server node3:3002;
   }

   server {
       listen 80;
       location / {
           proxy_pass http://task_scheduler;
       }
   }
   ```

---

## 监控和运维

### 关键指标

1. **Raft 状态**：
   - Leader 节点（应该只有 1 个）
   - 日志复制延迟
   - 选举次数

2. **哈希槽分布**：
   - 每个节点的槽数量
   - 槽分配是否均衡

3. **任务执行**：
   - 任务队列长度
   - 执行成功率
   - 平均执行时间

### 日志查看

```bash
# 实时查看日志
tail -f /var/log/task-scheduler.log

# 搜索错误
grep "ERROR" /var/log/task-scheduler.log

# 查看 Raft 选举
grep "Became leader" /var/log/task-scheduler.log
```

---

## 故障排查

### 问题：集群无法启动

**可能原因**：
1. 配置文件格式错误
2. 端口被占用
3. 节点无法互相访问

**解决方法**：
```bash
# 检查配置文件
cat cluster.config.json | jq

# 检查端口占用
lsof -i :3000
lsof -i :3100

# 检查网络连通性
curl http://localhost:3000/api/health
```

### 问题：无法选举出 Leader

**可能原因**：
1. 节点数量不足（需要至少 2 个节点）
2. 网络分区
3. 时钟不同步

**解决方法**：
```bash
# 检查所有节点状态
for port in 3000 3001 3002; do
  echo "Node on port $port:"
  curl http://localhost:$port/api/scheduler/status | jq .raft
done

# 检查时钟
date
ntpq -p
```

### 问题：任务分配不均

**可能原因**：
1. 哈希槽未正确分配
2. 某个节点离线

**解决方法**：
```bash
# 检查哈希槽分配
curl http://localhost:3000/api/scheduler/status | jq .hashSlots
```

---

## 性能优化

### 单机模式

1. 增加并发任务数：
   ```bash
   MAX_CONCURRENT_TASKS=5000
   ```

2. 使用内存存储（最快）：
   ```bash
   REPOSITORY_TYPE=memory
   LOCK_TYPE=memory
   ```

### 集群模式

1. 增加节点数量（提高吞吐量）

2. 优化 Raft 参数：
   - 减少心跳间隔（提高响应速度）
   - 增加批量大小（提高吞吐量）

3. 使用本地网络（减少延迟）

---

## 参考文档

- [架构设计](./architecture.md)
- [API 参考](./api_reference.md)
- [Raft 集群指南](./RAFT_CLUSTER_GUIDE.md)
- [项目总结](../PROJECT_SUMMARY.md)
