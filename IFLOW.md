# 去中心化任务调度系统 - iFlow上下文

## 项目概述

这是一个高性能、可扩展、去中心化的任务调度系统，支持千万级任务调度，延迟低于10ms。系统采用去中心化架构，无单点故障，支持水平扩展。

### 核心功能

- **去中心化架构**：无单点故障，支持水平扩展
- **高性能调度**：调度延迟低于10ms
- **多任务类型**：支持一次性、延迟执行、周期执行、Cron表达式任务
- **多持久化方式**：支持MySQL、本地文件、内存存储
- **RESTful API**：完整的任务管理接口
- **可视化管理界面**：类似xxl-job的管理页面
- **容器化支持**：提供Docker和K8s部署配置
- **分布式锁**：确保任务只在一个节点上执行
- **失败重试**：支持任务执行失败自动重试
- **健康检查**：节点状态监控和自动恢复

### 技术栈

- **运行时**：Bun.js
- **Web框架**：Elysia
- **持久化**：MySQL、文件存储、内存存储
- **前端**：HTML、Tailwind CSS、JavaScript
- **容器化**：Docker、Kubernetes
- **其他工具**：Chart.js (图表), Font Awesome (图标)

## 项目结构

```
F:\vscodeProjects\js\bun_demo\
├───absolute\               # 绝对路径测试相关文件
├───data\                   # 数据文件目录
├───dist\                   # 构建输出目录
├───docker\                 # Docker配置文件
├───docs\                   # 文档目录
├───k8s\                    # Kubernetes配置文件
├───node_modules\           # Node.js依赖包
├───src\                    # 源代码目录
│   ├───app.ts              # 应用入口和初始化
│   ├───api\                # API服务层
│   │   └───server.ts       # API服务器实现
│   ├───common\             # 通用工具模块
│   │   ├───cron_parser.ts  # Cron表达式解析器
│   │   ├───distributed_lock.ts # 分布式锁实现
│   │   └───logger.ts       # 日志处理器
│   ├───core\               # 核心调度模块
│   │   ├───cluster_manager.ts # 集群管理器
│   │   ├───decentralized_scheduler.ts # 去中心化调度器
│   │   └───interfaces.ts   # 接口定义
│   ├───persistence\        # 持久化层
│   │   ├───execution_repository.ts # 执行结果存储库
│   │   ├───file_task_repository.ts # 文件任务存储库
│   │   ├───memory_task_repository.ts # 内存任务存储库
│   │   ├───mysql_task_repository.ts # MySQL任务存储库
│   │   └───task_repository.ts # 任务存储库接口
│   └───ui\                 # 前端界面
└───test\                   # 测试目录
```

## 核心组件

### 1. 应用入口 (src/app.ts)

应用的主入口点，负责初始化和配置整个系统：

- 创建分布式锁（支持Redis和内存降级）
- 初始化集群管理器
- 创建任务仓库（支持内存、文件、MySQL三种存储方式）
- 初始化任务调度器
- 创建API服务器
- 设置优雅关闭机制

### 2. 核心调度器 (src/core/decentralized_scheduler.ts)

系统的调度核心，实现了去中心化的任务调度逻辑：

- 任务扫描和执行
- 分布式锁确保任务只在一个节点上执行
- 任务执行结果记录
- 任务生命周期管理（创建、更新、删除、暂停、恢复）
- 心跳机制维护节点状态

### 3. API服务层 (src/api/server.ts)

提供RESTful API接口：

- 任务管理接口（CRUD操作）
- 集群状态查询
- 工作节点管理
- 任务执行日志查询
- 批量操作支持

### 4. 持久化层 (src/persistence/)

支持多种持久化方式：

- 内存存储（适用于测试和开发）
- 文件存储（适用于简单部署）
- MySQL存储（适用于生产环境）

### 5. 集群管理 (src/core/cluster_manager.ts)

负责工作节点的注册、发现和管理：

- 节点注册和注销
- 心跳检测
- 负载均衡
- 节点状态监控

## 构建和运行

### 开发环境

```bash
# 安装依赖
bun install

# 启动开发服务器
bun run dev
```

### 构建生产版本

```bash
# 构建
bun run build

# 启动生产服务器
bun run start
```

### 测试

```bash
# 运行测试
bun test
```

## 配置说明

系统支持通过环境变量进行配置：

| 环境变量 | 说明 | 默认值 |
|---------|------|--------|
| NODE_ENV | 运行环境 | development |
| PORT | 服务端口 | 3000 |
| LOG_LEVEL | 日志级别 | info |
| REPOSITORY_TYPE | 存储类型 (memory/file/mysql) | memory |
| LOCK_TYPE | 锁类型 (memory/redis) | memory |
| FILE_REPOSITORY_PATH | 文件存储路径 | ./data/tasks.json |
| MAX_CONCURRENT_TASKS | 最大并发任务数 | 1000 |

## API接口

### 健康检查

```
GET /api/health
```

### 任务管理

- **创建任务**
  ```
  POST /api/tasks
  ```

- **获取所有任务**
  ```
  GET /api/tasks
  ```

- **获取单个任务**
  ```
  GET /api/tasks/:id
  ```

- **更新任务**
  ```
  PUT /api/tasks/:id
  ```

- **删除任务**
  ```
  DELETE /api/tasks/:id
  ```

- **暂停任务**
  ```
  POST /api/tasks/:id/pause
  ```

- **恢复任务**
  ```
  POST /api/tasks/:id/resume
  ```

- **触发任务立即执行**
  ```
  POST /api/tasks/:id/trigger
  ```

### 集群管理

- **获取集群状态**
  ```
  GET /api/cluster/stats
  ```

- **获取调度器状态**
  ```
  GET /api/scheduler/status
  ```

## 开发约定

1. **代码风格**：遵循TypeScript标准，使用ESLint进行代码检查
2. **测试**：所有核心功能都需要有对应的单元测试
3. **日志**：使用统一的日志接口，包含适当的日志级别
4. **错误处理**：统一的错误处理机制，提供友好的错误信息
5. **类型安全**：充分利用TypeScript的类型系统，确保类型安全