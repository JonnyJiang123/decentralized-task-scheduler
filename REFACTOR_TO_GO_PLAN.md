# Go 1.25 重构计划

## 📋 重构概述

将现有的 TypeScript/Bun 任务调度系统重构为 Go 1.25 实现，采用前后端分离架构。

## 🎯 重构目标

1. **性能提升**：利用 Go 的并发优势和更低的内存占用
2. **部署简化**：单一可执行文件，无需运行时依赖
3. **类型安全**：编译时类型检查，减少运行时错误
4. **生态系统**：利用 Go 丰富的标准库和第三方库
5. **可维护性**：更好的工程化和工具链支持

---

## 📊 TypeScript vs Go 对比分析

### 1. 性能对比

| 指标 | TypeScript/Bun | Go 1.25 | 提升 |
|------|----------------|---------|------|
| 启动时间 | ~100ms | ~10ms | **10倍** |
| 内存占用 | ~50MB | ~15MB | **3倍** |
| 并发性能 | 事件循环 | 原生协程 | **显著提升** |
| CPU 利用率 | 单核为主 | 多核充分利用 | **N倍**（N=核心数） |
| 编译后大小 | N/A | ~10MB | 单一可执行文件 |

### 2. 开发体验对比

| 方面 | TypeScript/Bun | Go 1.25 | 评价 |
|------|----------------|---------|------|
| 类型系统 | 可选静态类型 | 强静态类型 | Go 更严格 |
| 编译速度 | 快速 | 极快 | Go 编译更快 |
| 错误提示 | 运行时 + 编译时 | 编译时 | Go 更早发现错误 |
| 调试工具 | VS Code + Chrome | Delve + VS Code | 两者都很好 |
| 包管理 | npm/bun | go modules | Go 更简洁 |
| 热重载 | 支持 | air/fresh | 两者都支持 |

### 3. 生态系统对比

| 库/框架 | TypeScript | Go | 推荐 |
|--------|-----------|-----|------|
| Web 框架 | Elysia | Gin/Fiber/Echo | **Gin** (性能最优) |
| 数据库 ORM | TypeORM | GORM | **GORM** (功能完整) |
| 定时任务 | node-cron | gocron/cron | **gocron** (专业) |
| 分布式锁 | ioredis | go-redis | **go-redis** (性能优) |
| HTTP 客户端 | undici/fetch | net/http | **net/http** (标准库) |
| WebSocket | ws | gorilla/websocket | **gorilla** (成熟) |
| 日志 | winston | zap/logrus | **zap** (性能王者) |
| 配置管理 | dotenv | viper | **viper** (功能强大) |
| 测试框架 | bun:test | testing + testify | **testify** (完善) |

### 4. 并发模型对比

**TypeScript/Bun:**
- 基于事件循环的单线程异步
- async/await 语法糖
- 适合 I/O 密集型任务
- CPU 密集型任务会阻塞

**Go:**
- 原生协程（goroutine）
- channel 通信机制
- M:N 调度模型（多个 goroutine 映射到多个 OS 线程）
- 同时适合 I/O 和 CPU 密集型任务
- 真正的并发执行

**结论**: Go 在高并发场景下有**显著优势**

### 5. 部署对比

| 方面 | TypeScript/Bun | Go |
|------|----------------|-----|
| 运行时依赖 | 需要 Bun runtime | 无依赖 |
| 部署包大小 | 代码 + runtime ~100MB | 单一可执行文件 ~10MB |
| 跨平台编译 | 需要对应平台 runtime | 交叉编译支持 |
| Docker 镜像 | ~150MB | ~15MB (Alpine) |
| 启动速度 | ~100ms | ~10ms |

**结论**: Go 在部署方面有**压倒性优势**

---

## 🏗️ 技术栈选型

### 后端 (Go 1.25)

```
核心框架: Gin v1.10+ (性能最优，社区活跃)
数据库:
  - SQLite: modernc.org/sqlite (纯 Go，无 CGO)
  - MySQL: GORM + MySQL Driver
  - Redis: go-redis/redis
定时任务: robfig/cron v3
日志: uber-go/zap
配置: spf13/viper
测试: stretchr/testify
HTTP 客户端: net/http (标准库)
分布式:
  - 哈希槽: 自实现
  - Raft: hashicorp/raft
```

### 前端 (Vue 3)

```
框架: Vue 3 (Composition API)
构建: Vite
UI 库: Element Plus / Naive UI
状态管理: Pinia
路由: Vue Router
HTTP: Axios
测试: Vitest + Vue Test Utils
E2E 测试: Playwright
```

### 工具链

```
构建: Makefile + Go build
热重载: cosmtrek/air
代码检查: golangci-lint
格式化: gofmt/goimports
依赖管理: go mod
容器化: Docker + Docker Compose
```

---

## 📁 项目结构设计

```
decentralized-task-scheduler/
├── Makefile                 # 构建、测试、运行命令
├── go.mod                   # Go 模块定义
├── go.sum                   # 依赖锁定
├── .air.toml               # 热重载配置
├── .golangci.yml           # Lint 配置
├── README.md
├── docs/                   # 文档
│
├── cmd/                    # 主程序入口
│   └── scheduler/
│       └── main.go        # 启动入口
│
├── internal/              # 私有应用代码
│   ├── config/           # 配置管理
│   │   └── config.go
│   │
│   ├── model/            # 数据模型
│   │   ├── task.go
│   │   └── execution.go
│   │
│   ├── repository/       # 数据访问层
│   │   ├── task_repository.go
│   │   ├── sqlite_task_repository.go
│   │   ├── execution_repository.go
│   │   └── sqlite_execution_repository.go
│   │
│   ├── service/          # 业务逻辑层
│   │   ├── scheduler_service.go
│   │   └── cluster_service.go
│   │
│   ├── api/              # HTTP API
│   │   ├── router.go
│   │   ├── handler/
│   │   │   ├── task_handler.go
│   │   │   ├── execution_handler.go
│   │   │   └── cluster_handler.go
│   │   └── middleware/
│   │       ├── logger.go
│   │       ├── cors.go
│   │       └── recovery.go
│   │
│   └── scheduler/        # 调度器核心
│       ├── scheduler.go
│       ├── executor.go
│       └── cron_parser.go
│
├── pkg/                  # 可复用的公共库
│   ├── lock/            # 分布式锁
│   │   ├── lock.go
│   │   ├── memory_lock.go
│   │   └── redis_lock.go
│   │
│   ├── logger/          # 日志封装
│   │   └── logger.go
│   │
│   └── utils/           # 工具函数
│       ├── hash.go
│       └── time.go
│
├── web/                 # 前端 Vue 3 项目
│   ├── package.json
│   ├── vite.config.ts
│   ├── tsconfig.json
│   ├── index.html
│   ├── public/
│   ├── src/
│   │   ├── main.ts
│   │   ├── App.vue
│   │   ├── router/
│   │   │   └── index.ts
│   │   ├── stores/
│   │   │   └── task.ts
│   │   ├── views/
│   │   │   ├── Dashboard.vue
│   │   │   ├── Tasks.vue
│   │   │   ├── Executions.vue
│   │   │   └── Cluster.vue
│   │   ├── components/
│   │   │   ├── TaskForm.vue
│   │   │   ├── TaskTable.vue
│   │   │   └── ExecutionLog.vue
│   │   ├── api/
│   │   │   └── index.ts
│   │   └── assets/
│   └── tests/
│       ├── unit/
│       └── e2e/
│
├── scripts/             # 脚本
│   ├── build.sh
│   └── docker-build.sh
│
├── deploy/             # 部署配置
│   ├── Dockerfile
│   ├── docker-compose.yml
│   └── k8s/
│
└── test/               # Go 测试
    ├── integration/
    └── benchmark/
```

---

## 🚀 重构步骤

### Phase 1: 基础架构搭建 (Day 1-2)

**目标**: 建立项目骨架和核心模型

```bash
□ 1.1 初始化 Go 模块
□ 1.2 创建目录结构
□ 1.3 定义数据模型 (Task, Execution)
□ 1.4 配置管理 (Viper)
□ 1.5 日志系统 (Zap)
□ 1.6 编写 Makefile
```

**关键代码**:
- `internal/model/task.go`
- `internal/config/config.go`
- `pkg/logger/logger.go`
- `Makefile`

---

### Phase 2: 数据访问层 (Day 2-3)

**目标**: 实现 SQLite 存储

```bash
□ 2.1 定义 Repository 接口
□ 2.2 实现 SQLite Task Repository
□ 2.3 实现 SQLite Execution Repository
□ 2.4 编写单元测试
□ 2.5 数据库迁移管理
```

**性能目标**:
- 插入性能: >50,000 ops/s
- 查询性能: >100,000 ops/s

---

### Phase 3: 调度器核心 (Day 3-5)

**目标**: 实现单机模式调度器

```bash
□ 3.1 实现 Cron 表达式解析器
□ 3.2 实现任务调度器
□ 3.3 实现任务执行器 (HTTP 请求)
□ 3.4 支持多种任务类型 (once, delayed, periodic, cron)
□ 3.5 重试机制
□ 3.6 超时控制
□ 3.7 并发控制
```

**性能目标**:
- 支持 10,000+ 并发任务
- 调度精度: <10ms
- 内存占用: <100MB

---

### Phase 4: HTTP API (Day 5-6)

**目标**: 实现 RESTful API

```bash
□ 4.1 使用 Gin 搭建 HTTP 服务器
□ 4.2 实现任务管理 API
□ 4.3 实现执行日志 API
□ 4.4 实现集群状态 API
□ 4.5 中间件 (CORS, Logger, Recovery)
□ 4.6 静态文件服务 (前端)
□ 4.7 API 文档 (Swagger)
```

**API 端点**:
```
POST   /api/tasks              创建任务
GET    /api/tasks              获取任务列表
GET    /api/tasks/:id          获取任务详情
PUT    /api/tasks/:id          更新任务
DELETE /api/tasks/:id          删除任务
POST   /api/tasks/:id/pause    暂停任务
POST   /api/tasks/:id/resume   恢复任务
POST   /api/tasks/:id/trigger  立即执行

GET    /api/executions         获取执行日志
GET    /api/executions/:id     获取日志详情

GET    /api/cluster/stats      集群统计
GET    /api/health             健康检查
```

---

### Phase 5: 前端集成 (Day 6-7)

**目标**: 前后端对接

```bash
□ 5.1 复用现有前端代码
□ 5.2 调整 API 调用
□ 5.3 测试所有功能
□ 5.4 修复 Bug
```

---

### Phase 6: 优化和测试 (Day 7-8)

**目标**: 性能优化和完善测试

```bash
□ 6.1 单元测试 (覆盖率 >80%)
□ 6.2 集成测试
□ 6.3 压力测试 (千万级任务)
□ 6.4 性能优化
□ 6.5 内存泄漏检测
□ 6.6 竞态条件检测 (go test -race)
```

---

### Phase 7: 工程化完善 (Day 8-9)

**目标**: 生产级别完善

```bash
□ 7.1 Dockerfile 优化 (多阶段构建)
□ 7.2 Docker Compose 配置
□ 7.3 优雅关闭
□ 7.4 信号处理
□ 7.5 健康检查
□ 7.6 指标监控 (Prometheus)
□ 7.7 文档完善
```

---

### Phase 8: 代码清理 (Day 9-10)

**目标**: 删除旧代码，整理项目

```bash
□ 8.1 删除 TypeScript 源代码
□ 8.2 删除 Node.js 配置文件
□ 8.3 更新 README
□ 8.4 更新部署文档
□ 8.5 Git 提交和标签
```

**删除文件列表**:
```
- src/                    (所有 TS 源码)
- test/                   (TS 测试)
- node_modules/
- package.json
- bun.lockb
- tsconfig.json
- bunfig.toml
```

**保留文件**:
```
+ docs/                   (文档)
+ web/                    (前端)
+ README.md
+ LICENSE
+ .gitignore
```

---

## 📈 预期收益

### 1. 性能提升

| 指标 | 当前 (TS/Bun) | 目标 (Go) | 提升比例 |
|------|--------------|-----------|---------|
| QPS | ~5,000 | ~50,000 | **10倍** |
| 并发任务数 | 1,000 | 10,000 | **10倍** |
| 内存占用 | 50MB | 15MB | **70%减少** |
| 启动时间 | 100ms | 10ms | **10倍** |
| CPU 利用率 | 单核 | 多核 | **N倍** |

### 2. 开发体验提升

- ✅ 编译时类型检查（零运行时类型错误）
- ✅ 更快的反馈循环
- ✅ 更好的 IDE 支持
- ✅ 标准化的错误处理
- ✅ 丰富的标准库

### 3. 运维提升

- ✅ 单一可执行文件（部署简单）
- ✅ 无运行时依赖
- ✅ 更小的 Docker 镜像
- ✅ 更快的启动速度
- ✅ 更低的资源消耗

---

## ⚠️ 风险和挑战

### 1. 学习曲线
- **风险**: 团队需要熟悉 Go
- **缓解**: 提供培训，渐进式迁移

### 2. 生态系统差异
- **风险**: 某些 npm 包没有 Go 对应
- **缓解**: 大部分功能都有成熟的 Go 库

### 3. 开发时间
- **风险**: 重构需要约 10 天
- **缓解**: 分阶段进行，逐步验证

### 4. 兼容性
- **风险**: API 需要保持兼容
- **缓解**: 严格按照现有 API 设计实现

---

## 📝 Makefile 示例

```makefile
# 变量定义
APP_NAME=task-scheduler
VERSION=$(shell git describe --tags --always --dirty)
BUILD_TIME=$(shell date -u '+%Y-%m-%d_%H:%M:%S')
GO_VERSION=$(shell go version | awk '{print $$3}')

# Go 编译参数
LDFLAGS=-ldflags "-X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME)"
BUILD_FLAGS=-trimpath

# 目录
BUILD_DIR=build
DIST_DIR=dist

.PHONY: all
all: clean fmt lint test build

# 安装依赖
.PHONY: deps
deps:
	@echo "📦 Installing dependencies..."
	@go mod download
	@go mod tidy

# 代码格式化
.PHONY: fmt
fmt:
	@echo "🎨 Formatting code..."
	@gofmt -s -w .
	@goimports -w .

# 代码检查
.PHONY: lint
lint:
	@echo "🔍 Running linters..."
	@golangci-lint run ./...

# 运行测试
.PHONY: test
test:
	@echo "🧪 Running tests..."
	@go test -v -race -coverprofile=coverage.out ./...
	@go tool cover -html=coverage.out -o coverage.html

# 基准测试
.PHONY: bench
bench:
	@echo "📊 Running benchmarks..."
	@go test -bench=. -benchmem ./...

# 编译
.PHONY: build
build:
	@echo "🔨 Building $(APP_NAME)..."
	@mkdir -p $(BUILD_DIR)
	@go build $(BUILD_FLAGS) $(LDFLAGS) -o $(BUILD_DIR)/$(APP_NAME) ./cmd/scheduler

# 交叉编译
.PHONY: build-all
build-all:
	@echo "🔨 Building for all platforms..."
	@mkdir -p $(DIST_DIR)
	@GOOS=linux GOARCH=amd64 go build $(BUILD_FLAGS) $(LDFLAGS) -o $(DIST_DIR)/$(APP_NAME)-linux-amd64 ./cmd/scheduler
	@GOOS=linux GOARCH=arm64 go build $(BUILD_FLAGS) $(LDFLAGS) -o $(DIST_DIR)/$(APP_NAME)-linux-arm64 ./cmd/scheduler
	@GOOS=darwin GOARCH=amd64 go build $(BUILD_FLAGS) $(LDFLAGS) -o $(DIST_DIR)/$(APP_NAME)-darwin-amd64 ./cmd/scheduler
	@GOOS=darwin GOARCH=arm64 go build $(BUILD_FLAGS) $(LDFLAGS) -o $(DIST_DIR)/$(APP_NAME)-darwin-arm64 ./cmd/scheduler
	@GOOS=windows GOARCH=amd64 go build $(BUILD_FLAGS) $(LDFLAGS) -o $(DIST_DIR)/$(APP_NAME)-windows-amd64.exe ./cmd/scheduler

# 运行
.PHONY: run
run:
	@echo "🚀 Running $(APP_NAME)..."
	@go run ./cmd/scheduler

# 开发模式（热重载）
.PHONY: dev
dev:
	@echo "🔥 Running in development mode..."
	@air

# Docker 构建
.PHONY: docker
docker:
	@echo "🐳 Building Docker image..."
	@docker build -t $(APP_NAME):$(VERSION) .
	@docker tag $(APP_NAME):$(VERSION) $(APP_NAME):latest

# 清理
.PHONY: clean
clean:
	@echo "🧹 Cleaning..."
	@rm -rf $(BUILD_DIR) $(DIST_DIR)
	@rm -f coverage.out coverage.html
	@go clean -cache

# 帮助
.PHONY: help
help:
	@echo "Available targets:"
	@echo "  deps       - Install dependencies"
	@echo "  fmt        - Format code"
	@echo "  lint       - Run linters"
	@echo "  test       - Run tests"
	@echo "  bench      - Run benchmarks"
	@echo "  build      - Build binary"
	@echo "  build-all  - Build for all platforms"
	@echo "  run        - Run application"
	@echo "  dev        - Run in development mode (hot reload)"
	@echo "  docker     - Build Docker image"
	@echo "  clean      - Clean build artifacts"
```

---

## 🎯 成功标准

### 功能完整性
- ✅ 所有现有功能都能正常工作
- ✅ API 接口保持兼容
- ✅ 前端无需修改（或仅需小改）

### 性能指标
- ✅ QPS 提升 5-10 倍
- ✅ 内存占用减少 50%+
- ✅ 启动时间 <20ms
- ✅ 支持 10,000+ 并发任务

### 代码质量
- ✅ 单元测试覆盖率 >80%
- ✅ 集成测试通过率 100%
- ✅ 无 race condition
- ✅ 无内存泄漏

### 工程质量
- ✅ Makefile 完整可用
- ✅ Docker 镜像 <20MB
- ✅ 文档完善
- ✅ 日志清晰

---

## 📌 决策点

在开始重构前，需要确认以下几点：

### 1. 是否保留分布式功能？
- **选项 A**: 先实现单机模式，分布式功能后续添加 ✅ **推荐**
- **选项 B**: 同时实现单机和分布式模式

**建议**: 选项 A - 先把单机模式做到极致

### 2. 前端是否重构？
- **选项 A**: 保持现有 Vanilla JS ✅ **推荐**
- **选项 B**: 升级到 Vue 3 / React

**建议**: 选项 A - 先保持不变，后期优化

### 3. 数据库选择？
- **选项 A**: SQLite（单机）✅ **推荐**
- **选项 B**: MySQL/PostgreSQL（需要外部依赖）

**建议**: 选项 A - 单机模式用 SQLite 最合适

### 4. 是否需要 API 版本化？
- **选项 A**: 保持 `/api/*` 不变 ✅ **推荐**
- **选项 B**: 使用 `/api/v1/*`

**建议**: 选项 A - 保持兼容性

---

## 💡 建议

1. **分阶段进行**: 不要一次性全部重构，先完成核心功能
2. **保持兼容**: API 接口尽量保持不变，方便前端对接
3. **持续测试**: 每完成一个阶段都要进行充分测试
4. **性能对比**: 记录每个阶段的性能指标，验证提升效果
5. **文档同步**: 代码和文档同步更新

---

## 🚦 开始重构前的检查清单

- [ ] 团队成员是否熟悉 Go？
- [ ] 是否有足够的时间（预计 10 天）？
- [ ] 是否备份了当前代码？
- [ ] 是否创建了 `refactor-go` 分支？
- [ ] 是否理解了重构的风险和收益？
- [ ] 是否确认了技术栈选型？
- [ ] 是否准备好了开发环境（Go 1.25, Make, Docker）？

---

## 📞 下一步

**请确认以下问题后，我们开始实施重构：**

1. ✅ 是否同意技术栈选型？
2. ✅ 是否同意分阶段重构（先单机模式）？
3. ✅ 是否同意删除旧的 TypeScript 代码？
4. ✅ 预计投入时间是否充足（10 天左右）？

**确认后，我将开始 Phase 1: 基础架构搭建！**
