# 项目信息
APP_NAME=task-scheduler
VERSION=$(shell git describe --tags --always --dirty 2>/dev/null || echo "dev")
BUILD_TIME=$(shell date -u '+%Y-%m-%d_%H:%M:%S')
GO_VERSION=$(shell go version | awk '{print $$3}')

# 构建参数
LDFLAGS=-ldflags "-X main.Version=$(VERSION) -X main.BuildTime=$(BUILD_TIME)"
BUILD_FLAGS=-trimpath -v

# 目录
BUILD_DIR=build
DIST_DIR=dist
WEB_DIR=web

# Go 相关
GOFILES=$(shell find . -name "*.go" -type f)
GOPACKAGES=$(shell go list ./... | grep -v /vendor/)

# 颜色输出
RED=\033[0;31m
GREEN=\033[0;32m
YELLOW=\033[0;33m
BLUE=\033[0;34m
NC=\033[0m # No Color

.PHONY: all
all: clean fmt lint test build

##@ 依赖管理

.PHONY: deps
deps: ## 安装 Go 依赖
	@echo "$(BLUE)📦 Installing Go dependencies...$(NC)"
	@go mod download
	@go mod tidy
	@echo "$(GREEN)✓ Dependencies installed$(NC)"

.PHONY: deps-frontend
deps-frontend: ## 安装前端依赖
	@echo "$(BLUE)📦 Installing frontend dependencies...$(NC)"
	@cd $(WEB_DIR) && npm install
	@echo "$(GREEN)✓ Frontend dependencies installed$(NC)"

##@ 开发

.PHONY: dev
dev: ## 运行开发模式（热重载）
	@echo "$(BLUE)🔥 Running in development mode...$(NC)"
	@air || (echo "$(RED)✗ air not found. Install: go install github.com/cosmtrek/air@latest$(NC)" && exit 1)

.PHONY: run
run: ## 运行应用
	@echo "$(BLUE)🚀 Running $(APP_NAME)...$(NC)"
	@go run $(LDFLAGS) ./cmd/scheduler

.PHONY: run-frontend
run-frontend: ## 运行前端开发服务器
	@echo "$(BLUE)🚀 Running frontend dev server...$(NC)"
	@cd $(WEB_DIR) && npm run dev

.PHONY: start
start: ## 一键启动前后端服务（Windows使用start.bat，Linux/Mac使用start.sh）
	@echo "$(BLUE)🚀 Starting all services...$(NC)"
ifeq ($(OS),Windows_NT)
	@cmd /c start.bat
else
	@bash start.sh
endif

.PHONY: stop
stop: ## 停止所有服务（仅Windows）
	@echo "$(BLUE)🛑 Stopping all services...$(NC)"
ifeq ($(OS),Windows_NT)
	@cmd /c stop.bat
else
	@echo "$(YELLOW)⚠ On Linux/Mac, press Ctrl+C in start.sh terminal to stop$(NC)"
endif

##@ 代码质量

.PHONY: fmt
fmt: ## 格式化代码
	@echo "$(BLUE)🎨 Formatting code...$(NC)"
	@gofmt -s -w .
	@goimports -w . 2>/dev/null || echo "$(YELLOW)⚠ goimports not found, skipping...$(NC)"
	@echo "$(GREEN)✓ Code formatted$(NC)"

.PHONY: lint
lint: ## 运行代码检查
	@echo "$(BLUE)🔍 Running linters...$(NC)"
	@golangci-lint run ./... || (echo "$(RED)✗ golangci-lint not found. Install: https://golangci-lint.run/usage/install/$(NC)" && exit 1)
	@echo "$(GREEN)✓ Linting passed$(NC)"

.PHONY: vet
vet: ## 运行 go vet
	@echo "$(BLUE)🔍 Running go vet...$(NC)"
	@go vet $(GOPACKAGES)
	@echo "$(GREEN)✓ Vet passed$(NC)"

##@ 测试

.PHONY: test
test: ## 运行所有测试
	@echo "$(BLUE)🧪 Running tests...$(NC)"
	@go test -v -race -coverprofile=coverage.out $(GOPACKAGES)
	@echo "$(GREEN)✓ Tests passed$(NC)"

.PHONY: test-coverage
test-coverage: test ## 生成测试覆盖率报告
	@echo "$(BLUE)📊 Generating coverage report...$(NC)"
	@go tool cover -html=coverage.out -o coverage.html
	@echo "$(GREEN)✓ Coverage report generated: coverage.html$(NC)"

.PHONY: test-unit
test-unit: ## 运行单元测试
	@echo "$(BLUE)🧪 Running unit tests...$(NC)"
	@go test -v -short -race $(GOPACKAGES)

.PHONY: test-integration
test-integration: ## 运行集成测试
	@echo "$(BLUE)🧪 Running integration tests...$(NC)"
	@go test -v -run Integration $(GOPACKAGES)

.PHONY: bench
bench: ## 运行性能测试
	@echo "$(BLUE)📊 Running benchmarks...$(NC)"
	@go test -bench=. -benchmem -run=^$ $(GOPACKAGES)

.PHONY: test-frontend
test-frontend: ## 运行前端测试
	@echo "$(BLUE)🧪 Running frontend tests...$(NC)"
	@cd $(WEB_DIR) && npm run test

##@ 构建

.PHONY: build
build: ## 构建应用
	@echo "$(BLUE)🔨 Building $(APP_NAME)...$(NC)"
	@mkdir -p $(BUILD_DIR)
	@go build $(BUILD_FLAGS) $(LDFLAGS) -o $(BUILD_DIR)/$(APP_NAME) ./cmd/scheduler
	@echo "$(GREEN)✓ Build complete: $(BUILD_DIR)/$(APP_NAME)$(NC)"

.PHONY: build-linux
build-linux: ## 构建 Linux 版本
	@echo "$(BLUE)🔨 Building for Linux...$(NC)"
	@mkdir -p $(DIST_DIR)
	@GOOS=linux GOARCH=amd64 go build $(BUILD_FLAGS) $(LDFLAGS) -o $(DIST_DIR)/$(APP_NAME)-linux-amd64 ./cmd/scheduler
	@echo "$(GREEN)✓ Linux build complete$(NC)"

.PHONY: build-darwin
build-darwin: ## 构建 macOS 版本
	@echo "$(BLUE)🔨 Building for macOS...$(NC)"
	@mkdir -p $(DIST_DIR)
	@GOOS=darwin GOARCH=amd64 go build $(BUILD_FLAGS) $(LDFLAGS) -o $(DIST_DIR)/$(APP_NAME)-darwin-amd64 ./cmd/scheduler
	@GOOS=darwin GOARCH=arm64 go build $(BUILD_FLAGS) $(LDFLAGS) -o $(DIST_DIR)/$(APP_NAME)-darwin-arm64 ./cmd/scheduler
	@echo "$(GREEN)✓ macOS build complete$(NC)"

.PHONY: build-windows
build-windows: ## 构建 Windows 版本
	@echo "$(BLUE)🔨 Building for Windows...$(NC)"
	@mkdir -p $(DIST_DIR)
	@GOOS=windows GOARCH=amd64 go build $(BUILD_FLAGS) $(LDFLAGS) -o $(DIST_DIR)/$(APP_NAME)-windows-amd64.exe ./cmd/scheduler
	@echo "$(GREEN)✓ Windows build complete$(NC)"

.PHONY: build-all
build-all: build-linux build-darwin build-windows ## 构建所有平台版本
	@echo "$(GREEN)✓ All platforms built$(NC)"

.PHONY: build-frontend
build-frontend: ## 构建前端
	@echo "$(BLUE)🔨 Building frontend...$(NC)"
	@cd $(WEB_DIR) && npm run build
	@echo "$(GREEN)✓ Frontend build complete$(NC)"

##@ Docker

.PHONY: docker
docker: ## 构建 Docker 镜像
	@echo "$(BLUE)🐳 Building Docker image...$(NC)"
	@docker build -t $(APP_NAME):$(VERSION) -t $(APP_NAME):latest .
	@echo "$(GREEN)✓ Docker image built$(NC)"

.PHONY: docker-run
docker-run: ## 运行 Docker 容器
	@echo "$(BLUE)🐳 Running Docker container...$(NC)"
	@docker run --rm -p 3000:3000 --name $(APP_NAME) $(APP_NAME):latest

##@ 清理

.PHONY: clean
clean: ## 清理构建产物
	@echo "$(BLUE)🧹 Cleaning...$(NC)"
	@rm -rf $(BUILD_DIR) $(DIST_DIR)
	@rm -f coverage.out coverage.html
	@go clean -cache
	@echo "$(GREEN)✓ Cleaned$(NC)"

.PHONY: clean-all
clean-all: clean ## 深度清理（包括依赖）
	@echo "$(BLUE)🧹 Deep cleaning...$(NC)"
	@rm -rf vendor/
	@cd $(WEB_DIR) && rm -rf node_modules/ dist/
	@echo "$(GREEN)✓ Deep cleaned$(NC)"

##@ 工具

.PHONY: install-tools
install-tools: ## 安装开发工具
	@echo "$(BLUE)🔧 Installing development tools...$(NC)"
	@go install github.com/cosmtrek/air@latest
	@go install golang.org/x/tools/cmd/goimports@latest
	@go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	@echo "$(GREEN)✓ Tools installed$(NC)"

.PHONY: update
update: ## 更新依赖
	@echo "$(BLUE)⬆️  Updating dependencies...$(NC)"
	@go get -u ./...
	@go mod tidy
	@echo "$(GREEN)✓ Dependencies updated$(NC)"

##@ 信息

.PHONY: version
version: ## 显示版本信息
	@echo "Version: $(VERSION)"
	@echo "Build Time: $(BUILD_TIME)"
	@echo "Go Version: $(GO_VERSION)"

.PHONY: info
info: ## 显示项目信息
	@echo "$(BLUE)Project Information$(NC)"
	@echo "  Name: $(APP_NAME)"
	@echo "  Version: $(VERSION)"
	@echo "  Build Time: $(BUILD_TIME)"
	@echo "  Go Version: $(GO_VERSION)"
	@echo ""
	@echo "$(BLUE)Directories$(NC)"
	@echo "  Build: $(BUILD_DIR)"
	@echo "  Dist: $(DIST_DIR)"
	@echo "  Web: $(WEB_DIR)"

##@ 帮助

.PHONY: help
help: ## 显示帮助信息
	@awk 'BEGIN {FS = ":.*##"; printf "\n$(BLUE)Usage:$(NC)\n  make $(YELLOW)<target>$(NC)\n"} /^[a-zA-Z_-]+:.*?##/ { printf "  $(YELLOW)%-20s$(NC) %s\n", $$1, $$2 } /^##@/ { printf "\n$(BLUE)%s$(NC)\n", substr($$0, 5) } ' $(MAKEFILE_LIST)

.DEFAULT_GOAL := help
