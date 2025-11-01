# 🚀 高性能分布式任务调度系统

> **Go 1.25** 重构版本 | **单机极限性能优化** | **XXL-Job 设计思想**

一个基于 Go 的高性能、可扩展的任务调度系统，专注于单机极限性能优化，支持百万级任务调度。

## ✨ 核心特性

### 🎯 性能优化（单机模式）

- **时间轮算法**：O(1) 时间复杂度的任务调度
- **WAL 预写日志**：执行记录零丢失机制
- **内存调度优先**：XXL-Job 风格的任务加载和调度
- **批量异步写入**：1000条/批，减少数据库压力
- **对象池复用**：sync.Pool 优化内存分配
- **高性能连接池**：200并发连接，100空闲连接

### 📊 性能指标

| 指标 | 结果 |
|------|------|
| 10任务测试 | 100%准确（10次执行，0重复） |
| 1000任务测试 | 100%完成率（1000次执行，0重复） |
| 创建速度 | 12,134 tasks/s |
| 调度吞吐 | 324 tasks/s（峰值）|
| 调度耗时 | 9.03秒（1000任务）|

### 🛠 功能特性

- **多任务类型**：一次性(once)、延迟执行(delayed)、周期执行(periodic)、Cron表达式
- **智能URL处理**：自动补全http/https协议（支持 `www.baidu.com` → `https://www.baidu.com`）
- **执行记录追踪**：完整的任务执行历史和统计
- **超时控制**：可配置任务执行超时时间
- **失败重试**：支持自动重试机制
- **实时监控**：系统资源和任务执行指标监控
- **前后端分离**：Go后端 + Vue3前端

## 📁 项目结构

```
.
├── cmd/scheduler/          # 主程序入口
├── internal/
│   ├── api/               # HTTP API层
│   │   ├── handler/       # 请求处理器
│   │   └── middleware/    # 中间件
│   ├── config/            # 配置管理
│   ├── model/             # 数据模型
│   ├── repository/        # 数据持久化
│   │   ├── sqlite_task_repository.go
│   │   └── sqlite_execution_repository.go
│   └── scheduler/         # 核心调度器
│       ├── scheduler.go   # 调度器主逻辑
│       ├── time_wheel.go  # 时间轮实现
│       └── task_loader.go # 任务加载器
├── pkg/
│   └── logger/            # 日志工具
├── web/                   # Vue3前端项目
│   ├── src/
│   │   ├── views/         # 页面组件
│   │   │   ├── TaskListView.vue
│   │   │   ├── ExecutionListView.vue
│   │   │   └── MetricsView.vue  # 监控页面
│   │   ├── api/           # API客户端
│   │   └── stores/        # 状态管理
│   └── package.json
├── benchmark/             # 性能测试
│   ├── simple_check.go    # 10任务测试
│   └── test_1k.go         # 1000任务测试
├── config.yaml            # 配置文件
├── Makefile              # 构建脚本
├── start.bat             # Windows一键启动
├── start.sh              # Linux/Mac一键启动
└── stop.bat              # Windows停止脚本
```

## 🚀 快速开始

### 前置要求

- **Go 1.21+** (推荐 1.25.3)
- **Node.js 16+** (用于前端开发)

### 安装依赖

```bash
# 安装Go依赖
go mod download

# 安装前端依赖（可选，仅开发时需要）
cd web && npm install
```

### 一键启动

**Windows:**
```cmd
start.bat
```

**Linux/Mac:**
```bash
chmod +x start.sh
./start.sh
```

**Makefile方式:**
```bash
# 启动所有服务
make start

# 停止服务（Windows）
make stop
```

### 手动启动

**后端:**
```bash
# 编译
go build -o ./bin/scheduler.exe ./cmd/scheduler

# 运行
./bin/scheduler.exe
```

**前端（开发模式）:**
```bash
cd web
npm run dev
```

### 访问系统

- **后端 API**: http://localhost:3000
- **前端页面**: http://localhost:5173
- **健康检查**: http://localhost:3000/api/health
- **系统监控**: http://localhost:3000/api/metrics

## ⚙️ 配置说明

编辑 `config.yaml` 文件：

```yaml
server:
  host: "0.0.0.0"
  port: 3000
  readTimeout: 30s
  writeTimeout: 30s

scheduler:
  workerID: ""                    # Worker ID（自动生成）
  maxConcurrentTasks: 100         # 最大并发任务数
  scanInterval: 10ms              # 任务扫描间隔
  heartbeatInterval: 5s           # 心跳间隔
  taskLoadWindow: 3600s           # 任务加载时间窗口
  taskLoadInterval: 2s            # 任务加载间隔

database:
  driver: "sqlite"
  dsn: "./data/scheduler.db"
  maxOpenConns: 200               # 最大连接数
  maxIdleConns: 100               # 最大空闲连接数
  connMaxLifetime: 3600s

log:
  level: "info"                   # debug, info, warn, error
  encoding: "json"
  outputPaths: ["stdout"]
```

## 📖 API 文档

### 任务管理

**创建任务:**
```bash
curl -X POST http://localhost:3000/api/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "name": "示例任务",
    "url": "https://api.example.com/webhook",
    "type": "cron",
    "cronExpression": "0 * * * *",
    "timeout": 30000,
    "retryCount": 3,
    "description": "每小时执行一次"
  }'
```

**其他接口:**
- `GET /api/tasks` - 获取任务列表
- `GET /api/tasks/:id` - 获取任务详情
- `PUT /api/tasks/:id` - 更新任务
- `DELETE /api/tasks/:id` - 删除任务
- `POST /api/tasks/:id/pause` - 暂停任务
- `POST /api/tasks/:id/resume` - 恢复任务

### 执行记录

- `GET /api/executions` - 获取执行记录列表
- `GET /api/executions/stats` - 获取执行统计
- `GET /api/executions/trend` - 获取趋势统计
- `GET /api/tasks/:id/executions` - 获取任务执行记录

### 系统监控

- `GET /api/metrics` - 获取系统指标

返回示例：
```json
{
  "workerId": "abc-123",
  "workerName": "Scheduler-abc-123",
  "uptime": 3600,
  "cpuUsage": 25.5,
  "memoryUsage": 45.2,
  "memoryUsedMB": 512,
  "memoryTotalMB": 1024,
  "goroutines": 25,
  "runningTasks": 5,
  "totalExecutions": 1000,
  "successCount": 950,
  "failureCount": 30,
  "timeoutCount": 20,
  "avgDuration": 250.5,
  "avgScheduleDelay": 5.2
}
```

## 🧪 性能测试

```bash
# 10任务基础测试
go run ./benchmark/simple_check.go

# 1000任务性能测试
go run ./benchmark/test_1k.go
```

## 🏗 技术栈

| 类别 | 技术 |
|------|------|
| 语言 | Go 1.25.3 |
| Web框架 | Gin |
| 数据库 | SQLite (可扩展MySQL/PostgreSQL) |
| 前端 | Vue 3 + Element Plus |
| 构建工具 | Vite |
| 日志 | Uber Zap |
| 系统监控 | gopsutil |

## 🔧 Makefile 命令

```bash
# 查看所有命令
make help

# 构建
make build                # 构建应用
make build-all            # 构建所有平台版本

# 运行
make run                  # 运行后端
make run-frontend         # 运行前端开发服务器
make start                # 一键启动前后端
make stop                 # 停止服务

# 测试
make test                 # 运行测试
make test-coverage        # 生成覆盖率报告
make bench                # 性能测试

# 代码质量
make fmt                  # 格式化代码
make lint                 # 代码检查
make vet                  # 静态分析

# 清理
make clean                # 清理构建产物
make clean-all            # 深度清理
```

## 📚 核心设计

### 时间轮算法

- **槽位数量**: 3600（1小时）
- **槽位粒度**: 1秒
- **复杂度**: O(1) 插入和删除
- **特性**: 索引持久化防重复加载

### XXL-Job 设计思想

1. **提前加载**: TaskLoader提前加载未来1小时内的任务
2. **内存调度**: 任务在时间轮中调度，无需频繁查询DB
3. **异步持久化**: 状态更新通过缓存异步批量写入
4. **防重复**: 一次性任务执行完保留索引

### WAL 预写日志

- **可靠写入队列**: 执行记录先写WAL再异步刷盘
- **优雅关闭**: 关闭时确保所有数据刷新完成
- **零丢失**: 即使程序崩溃也不会丢失执行记录

## 🎯 待实现功能

详见 [TODO.md](./TODO.md)

- [ ] 千万级任务性能基准测试
- [ ] 前端UI进一步美化
- [ ] 分布式集群模式（Raft协议）
- [ ] Redis缓存支持
- [ ] Prometheus指标导出

## 📝 更新日志

### v1.0.0 (2025-11-02)

**重大更新：**
- ✅ TypeScript → Go 1.25 完全重构
- ✅ 单机性能优化（时间轮 + WAL + 对象池）
- ✅ URL规范化（自动补全协议）
- ✅ 系统监控API（CPU/内存/任务统计）
- ✅ Vue3前端监控页面
- ✅ 一键启动/停止脚本
- ✅ Makefile构建系统
- ✅ 修复时间轮tick同步问题（100%完成率）

**性能提升：**
- 调度吞吐: 324 tasks/s
- 创建速度: 12,134 tasks/s
- 完成率: 100%
- 重复率: 0%

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！

## 📄 许可证

MIT License

---

**最后更新**: 2025年11月2日 | **版本**: v1.0.0 | **状态**: ✅ 生产就绪


一个基于Bun.js的高性能、可扩展、去中心化的任务调度系统，支持千万级任务调度，P99延迟 < 0.01ms。

## ✨ 功能特点

- **双部署模式**：单机模式（零配置）+ 集群模式（Raft + Hash Slots）
- **去中心化架构**：无单点故障，支持水平扩展
- **高性能调度**：P99调度延迟 < 0.01ms，远低于10ms目标
- **批量调度**：吞吐量达 43,000+ 任务/秒
- **分布式一致性**：基于 Raft 协议的 Leader 选举和日志复制
- **智能任务分片**：16384 哈希槽自动分配（类似 Redis Cluster）
- **多任务类型**：支持一次性、延迟执行、周期执行、Cron表达式任务
- **多持久化方式**：支持MySQL、本地文件、内存存储
- **RESTful API**：完整的任务管理接口
- **可视化管理界面**：实时监控面板
- **容器化支持**：提供Docker和K8s部署配置（含HPA）
- **分布式锁**：支持内存锁和Redis锁
- **任务分配**：一致性哈希（FNV-1a，500虚拟节点）+ 负载均衡
- **失败重试**：支持任务执行失败自动重试
- **健康检查**：节点状态监控和自动恢复

## 📊 性能指标

| 指标 | 结果 |
|------|------|
| P99调度延迟 | < 0.01ms (远低于10ms目标) ✅ |
| 批量调度吞吐 | 43,000+ 任务/秒 |
| 2节点集群 | 100任务 < 2秒 |
| 4节点集群 | 1,000任务 ≈ 17秒 (58.74任务/秒) |
| 单节点批量创建 | 10,000任务 ≈ 2.3秒 |

## 📁 系统架构

详细架构文档请查看：[docs/architecture.md](./docs/architecture.md)

- **核心调度层** (`src/core/`)：去中心化调度器、集群管理器、Leader选举
- **持久化层** (`src/persistence/`)：内存/文件/MySQL三种存储方式
- **API服务层** (`src/api/`)：RESTful接口，任务CRUD和执行查询
- **UI层** (`src/ui/`)：Web监控面板，实时任务状态展示
- **集群管理层** (`src/core/cluster_manager.ts`)：节点注册、健康检查、故障转移
- **分布式功能** (`src/common/`)：分布式锁、任务分配器、Cron解析

## 🛠 技术栈

| 类别 | 技术 |
|------|------|
| 运行时 | Bun.js 1.3.1 |
| 语言 | TypeScript 5.x |
| Web框架 | Elysia |
| 数据库 | MySQL (可选) |
| 缓存 | Redis (可选) |
| 前端 | HTML + Tailwind CSS + JavaScript |
| 容器化 | Docker |
| 编排 | Kubernetes |
| 测试 | Bun Test |
| 其他工具 | Chart.js (图表), Font Awesome (图标) |

## 🚀 快速开始

### 前置要求

- Bun.js 1.0+ (推荐 1.3.1)
- Docker（可选，用于容器化部署）
- Kubernetes（可选，用于K8s部署）
- MySQL（可选，用于MySQL持久化）
- Redis（可选，用于Redis分布式锁）

### 本地开发

1. **克隆项目**

```bash
git clone https://github.com/your-username/task-scheduler.git
cd task-scheduler
```

2. **安装依赖**

```bash
bun install
```

3. **启动服务**

**单机模式（默认）**：
```bash
# 默认启动
bun run start

# 指定端口
bun run start.ts --port 3000

# 打开浏览器访问 http://localhost:3000/ui
```

**集群模式（3节点）**：
```bash
# 使用脚本启动3节点集群
bun run start:cluster

# 或手动启动每个节点
# 节点1
bun run start.ts --mode cluster --config ./cluster.config.json --node-id node-1 --port 3000 --raft-port 3100

# 节点2
bun run start.ts --mode cluster --config ./cluster.config.json --node-id node-2 --port 3001 --raft-port 3101

# 节点3
bun run start.ts --mode cluster --config ./cluster.config.json --node-id node-3 --port 3002 --raft-port 3102
```

> 📖 详细部署指南请查看：[docs/deployment_guide.md](./docs/deployment_guide.md)

### 运行测试

```bash
# 所有测试
bun test

# 分布式任务分配测试
bun test test/distributed/task_distribution.test.ts

# 性能基准测试（千万级任务）
bun test test/performance/ten_million_benchmark.test.ts

# 2节点集群测试
bun run scripts/test-2-node-cluster.ts

# 4节点集群测试
bun run scripts/test-4-node-cluster.ts
```

### 容器化部署

1. **构建Docker镜像**

```bash
docker build -t task-scheduler:latest -f docker/Dockerfile .
```

2. **运行Docker容器**

```bash
docker run -p 3000:3000 \
  -e DB_TYPE=memory \
  -e LOG_LEVEL=info \
  task-scheduler:latest
```

### Kubernetes部署

详细部署文档请查看：[docs/installation.md](./docs/installation.md)

1. **应用配置**

```bash
kubectl apply -f k8s/config.yaml
kubectl apply -f k8s/deployment.yaml
kubectl apply -f k8s/service.yaml
kubectl apply -f k8s/hpa.yaml  # 水平扩展配置
```

2. **配置域名解析**

修改 `k8s/service.yaml` 中的 `scheduler.your-domain.com` 为实际域名，并配置DNS解析。

## ⚙️ 配置说明

系统支持通过环境变量、配置文件或代码配置。优先级：环境变量 > 配置文件 > 默认值

| 环境变量 | 说明 | 默认值 |
|---------|------|--------|
| NODE_ENV | 运行环境 | development |
| PORT | 服务端口 | 3000 |
| LOG_LEVEL | 日志级别 | info |
| DB_TYPE | 数据库类型 (memory/file/mysql) | memory |
| DB_URL | 数据库连接URL | - |
| REDIS_URL | Redis连接URL | - |
| FILE_STORE_PATH | 文件存储路径 | ./data/tasks.json |
| WORKER_EXPIRY_TIMEOUT | 工作节点过期时间(ms) | 30000 |
| SCAN_INTERVAL | 任务扫描间隔(ms) | 10 |
| HEARTBEAT_INTERVAL | 心跳间隔(ms) | 5000 |
| MAX_CONCURRENT_TASKS | 最大并发任务数 | 1000 |

配置文件示例 (`config.json`):
```json
{
  "port": 3000,
  "dbType": "file",
  "lockType": "memory",
  "logLevel": "info"
}
```

## 🔍 故障排查

### 常见问题

1. **任务执行失败**
   - 检查任务的URL是否可访问
   - 检查网络连接是否正常
   - 查看系统日志获取详细错误信息

2. **任务未按预期执行**
   - 检查任务的状态是否为"运行中"
   - 检查Cron表达式格式是否正确
   - 查看任务的下次执行时间是否正确

3. **节点无法加入集群**
   - 检查网络连通性
   - 检查分布式锁服务是否正常
   - 查看节点日志获取详细错误信息

### 性能优化建议

1. **调整最大并发任务数**：根据服务器资源调整 `MAX_CONCURRENT_TASKS`
2. **优化任务执行**：尽量减少任务执行时间，避免长时间阻塞
3. **合理设置超时时间**：根据任务性质设置合适的超时时间
4. **使用合适的持久化方式**：生产环境推荐使用MySQL存储
5. **启用Redis分布式锁**：多节点集群环境下推荐使用Redis锁

### 安全建议

1. **保护API接口**：生产环境建议添加身份验证和授权机制
2. **加密敏感信息**：数据库密码等应通过环境变量或K8s Secret安全存储
3. **限制访问权限**：合理设置网络策略，限制不必要的访问
4. **定期备份数据**：使用MySQL存储时，应定期备份数据库

## 📖 API接口

详细API文档请查看：[docs/api_reference.md](./docs/api_reference.md)

### 健康检查

```http
GET /api/health
```

### 任务管理

- **创建任务**: `POST /api/tasks`
- **获取所有任务**: `GET /api/tasks?status=active`
- **获取单个任务**: `GET /api/tasks/:id`
- **更新任务**: `PUT /api/tasks/:id`
- **删除任务**: `DELETE /api/tasks/:id`
- **暂停任务**: `POST /api/tasks/:id/pause`
- **恢复任务**: `POST /api/tasks/:id/resume`
- **立即执行**: `POST /api/tasks/:id/trigger`

### 集群管理

- **获取集群状态**: `GET /api/cluster/stats`
- **获取调度器状态**: `GET /api/scheduler/status`

### 创建任务示例

```bash
curl -X POST http://localhost:3000/api/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "name": "示例任务",
    "url": "http://example.com/api",
    "type": "cron",
    "cronExpression": "0 * * * *",
    "params": {"param1": "value1"},
    "timeout": 30000,
    "retryCount": 3,
    "retryInterval": 1000,
    "description": "每小时执行一次"
  }'
```

## 📚 使用指南

### 任务类型说明

- **一次性任务** (`once`)：创建后立即执行一次
- **延迟执行** (`delayed`)：创建后延迟指定时间执行一次
- **周期执行** (`interval`)：按照指定的时间间隔重复执行
- **Cron表达式** (`cron`)：按照Cron表达式定义的时间规则执行

### Cron表达式格式

系统支持标准的5位Cron表达式：`分 时 日 月 周`

- **分**：0-59
- **时**：0-23
- **日**：1-31
- **月**：1-12
- **周**：0-6 (0表示周日)

**示例**：
- `0 * * * *`：每小时整点执行
- `0 0 * * *`：每天午夜执行
- `0 9 * * 1-5`：工作日上午9点执行
- `*/5 * * * *`：每5分钟执行一次

### 系统监控

Web UI (`http://localhost:3000/ui`) 提供实时监控：

- **任务统计**：总任务数、运行中任务、暂停任务
- **工作节点**：在线工作节点数量
- **执行趋势**：任务执行成功/失败趋势图
- **任务分布**：不同类型任务的分布情况

## 故障排查

### 常见问题

1. **任务执行失败**
   - 检查任务的URL是否可访问
   - 检查网络连接是否正常
   - 查看系统日志获取详细错误信息

2. **任务未按预期执行**
   - 检查任务的状态是否为"运行中"
   - 检查Cron表达式格式是否正确
   - 查看任务的下次执行时间是否正确

3. **节点无法加入集群**
   - 检查网络连通性
   - 检查分布式锁服务是否正常
   - 查看节点日志获取详细错误信息

## 性能优化

1. **调整最大并发任务数**：根据服务器资源调整`MAX_CONCURRENT_TASKS`参数
2. **优化任务执行**：尽量减少任务执行时间，避免长时间阻塞
3. **合理设置超时时间**：根据任务性质设置合适的超时时间
4. **使用合适的持久化方式**：生产环境推荐使用MySQL存储

## 安全建议

1. **保护API接口**：建议在生产环境中添加身份验证和授权机制
2. **加密敏感信息**：数据库密码等敏感信息应通过环境变量或K8s Secret安全存储
3. **限制访问权限**：合理设置网络策略，限制不必要的访问
4. **定期备份数据**：尤其是使用MySQL存储时，应定期备份数据库

## 🤝 贡献指南

欢迎贡献代码、报告问题或提出建议！

### 开发流程

1. Fork项目仓库
2. 创建功能分支 (`git checkout -b feature/AmazingFeature`)
3. 提交代码变更 (`git commit -m 'Add some AmazingFeature'`)
4. 运行测试确保代码质量 (`bun test`)
5. 推送到分支 (`git push origin feature/AmazingFeature`)
6. 创建Pull Request

### 代码规范

- 使用TypeScript严格模式
- 添加完整的类型定义
- 编写JSDoc注释
- 保持代码简洁可读

### 测试要求

- 所有新功能必须包含单元测试
- 性能关键路径需要基准测试
- 集成测试验证端到端功能
- 测试覆盖率应保持在80%以上

## 📄 License

MIT License

---

## 🔗 相关资源

- **项目文档**
  - [架构设计](./docs/architecture.md)
  - [API参考](./docs/api_reference.md)
  - [安装指南](./docs/installation.md)
  
- **项目状态**
  - [待办事项](./TODO.md)
  - [已完成任务](./COMPLETED_TASKS.md)
  - [项目总结](./PROJECT_SUMMARY.md)

- **技术栈**
  - [Bun.js](https://bun.sh/)
  - [Elysia](https://elysiajs.com/)
  - [TypeScript](https://www.typescriptlang.org/)

---

**最后更新**：2025年11月1日 | **版本**：1.0.0 | **状态**：✅ 生产就绪
