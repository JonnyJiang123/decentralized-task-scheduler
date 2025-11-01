# 分布式任务调度系统 - 快速开始

## 项目简介

这是一个高性能的分布式任务调度系统，支持多种任务类型（一次性、延迟、周期性、Cron），提供 RESTful API 和 Web 管理界面。

## 技术栈

### 后端
- **Go 1.25.3** - 高性能后端服务
- **Gin** - Web 框架
- **GORM** - ORM 框架
- **SQLite** - 数据库（glebarez/sqlite，无需 CGO）
- **Zap** - 结构化日志
- **Viper** - 配置管理

### 前端
- **Vue 3** - 渐进式框架（Composition API）
- **TypeScript** - 类型安全
- **Element Plus** - UI 组件库
- **Pinia** - 状态管理
- **Vue Router** - 路由管理
- **Axios** - HTTP 客户端
- **Vite** - 构建工具

## 快速开始

### 1. 安装依赖

#### 后端依赖
```bash
# 安装 Go 依赖
go mod download
```

#### 前端依赖
```bash
# 进入前端目录
cd web

# 安装 npm 依赖
npm install
```

### 2. 配置文件

复制示例配置文件：
```bash
cp config.example.yaml config.yaml
```

配置说明：
```yaml
server:
  host: "0.0.0.0"
  port: 3000          # HTTP 服务端口
  
database:
  dsn: "./data/scheduler.db"  # SQLite 数据库文件路径
  
scheduler:
  maxConcurrentTasks: 1000    # 最大并发任务数
  scanInterval: 10            # 扫描间隔（毫秒）
  
log:
  level: "info"               # 日志级别
  format: "json"              # 日志格式
```

### 3. 构建前端

```bash
cd web
npm run build
cd ..
```

### 4. 启动服务

```bash
# 方式1：直接运行
go run ./cmd/scheduler

# 方式2：编译后运行
make build
./build/scheduler

# 方式3：使用 make
make run
```

### 5. 访问应用

打开浏览器访问：`http://localhost:3000`

## API 文档

### 任务管理 API

#### 创建任务
```bash
POST /api/tasks
Content-Type: application/json

{
  "name": "测试任务",
  "url": "https://example.com/webhook",
  "type": "cron",
  "cronExpr": "0 */5 * * * *",
  "timeout": 10000,
  "retryCount": 3
}
```

#### 获取任务列表
```bash
GET /api/tasks?page=1&pageSize=10&status=active
```

#### 获取任务详情
```bash
GET /api/tasks/:id
```

#### 更新任务
```bash
PUT /api/tasks/:id
Content-Type: application/json

{
  "name": "更新后的任务名称"
}
```

#### 删除任务
```bash
DELETE /api/tasks/:id
```

#### 暂停任务
```bash
POST /api/tasks/:id/pause
```

#### 恢复任务
```bash
POST /api/tasks/:id/resume
```

### 执行记录 API

#### 获取执行记录列表
```bash
GET /api/executions?page=1&pageSize=20&taskId=xxx
```

#### 获取执行统计
```bash
GET /api/executions/stats?startTime=2025-01-01T00:00:00Z&endTime=2025-01-02T00:00:00Z
```

#### 清理旧记录
```bash
POST /api/executions/cleanup?days=30
```

## 开发指南

### 前端开发

```bash
cd web

# 开发模式（热重载）
npm run dev

# 构建生产版本
npm run build

# 预览生产构建
npm run preview
```

### 后端开发

```bash
# 运行测试
make test

# 代码格式化
make fmt

# 代码检查
make lint

# 查看所有可用命令
make help
```

### 项目结构

```
.
├── cmd/
│   └── scheduler/          # 主程序入口
├── internal/
│   ├── api/               # HTTP API 层
│   │   ├── handler/       # 请求处理器
│   │   ├── middleware/    # 中间件
│   │   └── router.go      # 路由配置
│   ├── common/            # 公共工具（Cron 解析器等）
│   ├── config/            # 配置管理
│   ├── model/             # 数据模型
│   ├── repository/        # 数据访问层
│   └── scheduler/         # 调度器核心
├── pkg/
│   └── logger/            # 日志工具
├── web/                   # Vue 3 前端
│   ├── src/
│   │   ├── api/          # API 客户端
│   │   ├── stores/       # Pinia 状态管理
│   │   ├── views/        # 页面组件
│   │   ├── router/       # 路由配置
│   │   └── types/        # TypeScript 类型定义
│   └── dist/             # 构建产物
├── test/                  # 测试文件
├── Makefile              # 构建脚本
└── config.yaml           # 配置文件
```

## 任务类型说明

### 1. 一次性任务 (once)
执行一次后自动完成。

```json
{
  "type": "once",
  "startTime": "2025-01-01T10:00:00Z"
}
```

### 2. 延迟任务 (delayed)
延迟指定时间后执行一次。

```json
{
  "type": "delayed",
  "interval": 60000  // 延迟 60 秒
}
```

### 3. 周期性任务 (periodic)
按固定间隔周期执行。

```json
{
  "type": "periodic",
  "interval": 300000  // 每 5 分钟执行一次
}
```

### 4. Cron 任务 (cron)
使用 Cron 表达式定时执行。

```json
{
  "type": "cron",
  "cronExpr": "0 */5 * * * *"  // 每 5 分钟执行一次
}
```

Cron 表达式格式：`秒 分 时 日 月 星期`

示例：
- `0 */5 * * * *` - 每 5 分钟
- `0 0 * * * *` - 每小时
- `0 0 0 * * *` - 每天零点
- `0 0 9 * * 1-5` - 工作日上午 9 点

## 常见问题

### 1. 数据库连接失败
确保 `data/` 目录存在且有写权限。

### 2. 前端页面空白
检查前端是否已构建：
```bash
cd web && npm run build
```

### 3. API 请求跨域错误
已配置 CORS 中间件，允许所有来源。如需限制，修改 `internal/api/middleware/cors.go`。

### 4. 端口已被占用
修改 `config.yaml` 中的 `server.port` 配置。

## 性能指标

- 支持 1000+ 并发任务
- 数据库操作 50k+ ops/s
- API 响应时间 < 10ms（平均）
- 调度精度 ±10ms

## License

MIT License
