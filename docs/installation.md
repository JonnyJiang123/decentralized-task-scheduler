# 去中心化任务调度系统安装和部署指南

本文档详细介绍去中心化任务调度系统的安装、配置和部署步骤，帮助您快速搭建和使用该系统。

## 1. 环境要求

### 1.1 基本要求

- **操作系统**：Linux、macOS、Windows
- **Node.js**：18.0+（如果不使用Bun）
- **Bun.js**：1.0+（推荐使用最新版本）
- **内存**：至少2GB（生产环境建议4GB以上）
- **CPU**：至少2核（生产环境建议4核以上）
- **磁盘空间**：至少10GB

### 1.2 可选依赖

- **MySQL**：5.7+（如需MySQL持久化）
- **Redis**：5.0+（如需Redis分布式锁）
- **Docker**：20.0+（如需容器化部署）
- **Kubernetes**：1.20+（如需Kubernetes部署）

## 2. 安装Bun.js

Bun.js是一个高性能的JavaScript运行时，本系统推荐使用Bun.js运行。

### 2.1 安装Bun.js

**Linux/macOS**: 
```bash
bash <(curl -fsSL https://bun.sh/install)
```

**Windows**: 
```powershell
powershell -c "irm bun.sh/install.ps1 | iex"
```

### 2.2 验证安装

```bash
bun --version
```

如果显示版本号，则表示安装成功。

## 3. 本地开发环境搭建

### 3.1 克隆项目

```bash
git clone https://github.com/your-username/task-scheduler.git
cd task-scheduler
```

### 3.2 安装依赖

```bash
bun install
```

### 3.3 配置环境变量

创建 `.env` 文件，配置必要的环境变量：

```env
# 运行环境\NODE_ENV=development

# 服务端口
PORT=3000

# 日志级别
LOG_LEVEL=info

# 数据库类型 (memory/file/mysql)
DB_TYPE=memory

# MySQL连接URL (如果使用MySQL)
# DB_URL=mysql://user:password@localhost:3306/task_scheduler

# 文件存储路径 (如果使用文件存储)
# FILE_STORE_PATH=./data/tasks.json

# Redis连接URL (如果使用Redis分布式锁)
# REDIS_URL=redis://localhost:6379/0

# 工作节点过期时间(ms)
WORKER_EXPIRY_TIMEOUT=30000

# 任务扫描间隔(ms)
SCAN_INTERVAL=10

# 心跳间隔(ms)
HEARTBEAT_INTERVAL=5000

# 最大并发任务数
MAX_CONCURRENT_TASKS=1000
```

### 3.4 启动开发服务

```bash
bun run index.ts
```

服务启动后，访问 http://localhost:3000 查看管理界面。

### 3.5 开发注意事项

- 开发环境建议使用内存存储，便于快速测试
- 如需使用MySQL或Redis，请确保相应服务已启动并配置正确
- 开发过程中，可通过调整SCAN_INTERVAL来控制任务扫描频率

## 4. Docker部署

### 4.1 构建Docker镜像

```bash
docker build -t task-scheduler:latest -f docker/Dockerfile .
```

### 4.2 运行Docker容器

**基本运行方式**：
```bash
docker run -p 3000:3000 \
  -e NODE_ENV=production \
  -e LOG_LEVEL=info \
  task-scheduler:latest
```

**使用MySQL持久化**：
```bash
docker run -p 3000:3000 \
  -e NODE_ENV=production \
  -e DB_TYPE=mysql \
  -e DB_URL=mysql://user:password@mysql-host:3306/task_scheduler \
  task-scheduler:latest
```

**使用文件存储**：
```bash
docker run -p 3000:3000 \
  -v /path/to/data:/app/data \
  -e NODE_ENV=production \
  -e DB_TYPE=file \
  -e FILE_STORE_PATH=/app/data/tasks.json \
  task-scheduler:latest
```

**使用Redis分布式锁**：
```bash
docker run -p 3000:3000 \
  -e NODE_ENV=production \
  -e REDIS_URL=redis://redis-host:6379/0 \
  task-scheduler:latest
```

### 4.3 使用Docker Compose

创建 `docker-compose.yml` 文件：

```yaml
version: '3'
services:
  task-scheduler:
    build:
      context: .
      dockerfile: docker/Dockerfile
    ports:
      - "3000:3000"
    environment:
      - NODE_ENV=production
      - LOG_LEVEL=info
      - DB_TYPE=mysql
      - DB_URL=mysql://root:password@mysql:3306/task_scheduler
      - WORKER_EXPIRY_TIMEOUT=30000
      - SCAN_INTERVAL=10
      - HEARTBEAT_INTERVAL=5000
      - MAX_CONCURRENT_TASKS=1000
    depends_on:
      - mysql
    restart: always

  mysql:
    image: mysql:5.7
    environment:
      - MYSQL_ROOT_PASSWORD=password
      - MYSQL_DATABASE=task_scheduler
    volumes:
      - mysql-data:/var/lib/mysql
    ports:
      - "3306:3306"
    restart: always

volumes:
  mysql-data:
```

启动服务：
```bash
docker-compose up -d
```

## 5. Kubernetes部署

### 5.1 准备Kubernetes环境

确保您有一个可用的Kubernetes集群，并且已配置好 `kubectl` 命令行工具。

### 5.2 应用配置

1. **应用ConfigMap和Secret**
   ```bash
   kubectl apply -f k8s/config.yaml
   ```

2. **应用Deployment**
   ```bash
   kubectl apply -f k8s/deployment.yaml
   ```

3. **应用Service**
   ```bash
   kubectl apply -f k8s/service.yaml
   ```

4. **应用HorizontalPodAutoscaler**
   ```bash
   kubectl apply -f k8s/hpa.yaml
   ```

### 5.3 配置自定义参数

根据您的实际需求，修改Kubernetes配置文件中的相应参数：

- **修改域名**：修改 `k8s/service.yaml` 中的 `scheduler.your-domain.com` 为您的实际域名
- **调整副本数**：修改 `k8s/deployment.yaml` 中的 `replicas` 参数
- **调整资源限制**：修改 `k8s/deployment.yaml` 中的 `resources` 部分
- **调整水平扩展参数**：修改 `k8s/hpa.yaml` 中的相关参数

### 5.4 部署完成后验证

```bash
# 查看Pod状态
kubectl get pods -l app=task-scheduler

# 查看服务状态
kubectl get svc task-scheduler-service

# 查看HPA状态
kubectl get hpa task-scheduler-hpa

# 查看Pod日志
kubectl logs -f <pod-name>
```

## 6. 配置说明

系统支持通过环境变量进行配置，以下是主要的配置参数：

| 环境变量 | 说明 | 默认值 |
|---------|------|--------|
| NODE_ENV | 运行环境 | development |
| PORT | 服务端口 | 3000 |
| LOG_LEVEL | 日志级别 | info |
| DB_TYPE | 数据库类型 (memory/file/mysql) | memory |
| DB_URL | MySQL数据库连接URL | - |
| FILE_STORE_PATH | 文件存储路径 | ./data/tasks.json |
| REDIS_URL | Redis连接URL | - |
| WORKER_EXPIRY_TIMEOUT | 工作节点过期时间(ms) | 30000 |
| SCAN_INTERVAL | 任务扫描间隔(ms) | 10 |
| HEARTBEAT_INTERVAL | 心跳间隔(ms) | 5000 |
| MAX_CONCURRENT_TASKS | 最大并发任务数 | 1000 |

## 7. MySQL数据库配置

### 7.1 创建数据库

```sql
CREATE DATABASE task_scheduler CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci;
```

### 7.2 创建用户

```sql
CREATE USER 'task_scheduler'@'%' IDENTIFIED BY 'your_password';
GRANT ALL PRIVILEGES ON task_scheduler.* TO 'task_scheduler'@'%';
FLUSH PRIVILEGES;
```

### 7.3 表结构自动创建

系统启动时会自动创建所需的表结构，无需手动创建。

## 8. 性能优化建议

### 8.1 生产环境配置

- 使用MySQL作为持久化存储
- 使用Redis作为分布式锁
- 适当增加MAX_CONCURRENT_TASKS参数值
- 调整SCAN_INTERVAL参数，平衡性能和资源占用

### 8.2 数据库优化

- 定期备份数据库
- 配置MySQL主从复制，提高读写性能
- 对频繁查询的字段建立索引

### 8.3 集群优化

- 根据任务量合理规划集群规模
- 配置适当的水平扩展策略
- 监控集群状态，及时调整资源配置

## 9. 监控和维护

### 9.1 系统监控

- 使用管理界面监控系统状态
- 通过API接口获取系统统计信息
- 配置外部监控工具（如Prometheus）监控系统指标

### 9.2 日志管理

- 生产环境建议使用INFO级别日志
- 配置日志轮转，避免日志文件过大
- 定期清理过期日志

### 9.3 常见问题排查

| 问题现象 | 可能原因 | 解决方案 |
|---------|---------|---------|
| 任务执行失败 | URL不可访问 | 检查任务的URL是否可访问 |
| 任务未按预期执行 | Cron表达式错误 | 检查Cron表达式格式是否正确 |
| 节点无法加入集群 | 网络问题 | 检查网络连接是否正常 |
| 系统性能下降 | 资源不足 | 增加系统资源或调整配置参数 |
| 数据库连接失败 | 数据库配置错误或服务未启动 | 检查数据库配置和服务状态 |

## 10. 升级和回滚

### 10.1 Docker环境升级

1. 停止并删除旧容器
   ```bash
docker stop <container-id>
docker rm <container-id>
   ```

2. 拉取或构建新版本镜像
   ```bash
docker pull task-scheduler:latest
# 或
docker build -t task-scheduler:latest -f docker/Dockerfile .
   ```

3. 启动新版本容器
   ```bash
docker run -p 3000:3000 \
  -e DB_TYPE=mysql \
  -e DB_URL=mysql://user:password@mysql-host:3306/task_scheduler \
  task-scheduler:latest
   ```

### 10.2 Kubernetes环境升级

1. 更新Deployment配置
   ```bash
kubectl set image deployment/task-scheduler task-scheduler=task-scheduler:latest
   ```

2. 回滚到之前的版本
   ```bash
kubectl rollout undo deployment/task-scheduler
   ```

3. 查看升级状态
   ```bash
kubectl rollout status deployment/task-scheduler
   ```

## 11. 安全建议

### 11.1 API安全

- 在生产环境中，建议为API接口添加身份验证和授权机制
- 配置HTTPS，加密传输数据
- 限制API接口的访问IP

### 11.2 数据库安全

- 不要在配置文件中明文存储数据库密码
- 使用环境变量或Kubernetes Secret存储敏感信息
- 定期更改数据库密码
- 限制数据库的访问IP

### 11.3 系统安全

- 定期更新系统和依赖库
- 关闭不必要的端口和服务
- 配置防火墙，限制外部访问
- 定期备份数据，确保数据安全

## 12. 总结

本指南详细介绍了去中心化任务调度系统的安装、配置和部署步骤，涵盖了本地开发环境、Docker部署和Kubernetes部署等多种场景。根据您的实际需求和环境，选择合适的部署方式，并按照本指南的建议进行配置和优化，可以快速搭建一个高性能、高可用的任务调度系统。