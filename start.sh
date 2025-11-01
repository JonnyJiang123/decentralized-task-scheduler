#!/bin/bash

# 颜色定义
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
NC='\033[0m' # No Color

echo "========================================"
echo "  任务调度系统 - 一键启动"
echo "========================================"

# 检查Go是否安装
if ! command -v go &> /dev/null; then
    echo -e "${RED}错误: 未找到 Go 环境${NC}"
    echo "请先安装 Go 1.21+ 版本"
    exit 1
fi

# 检查Node.js是否安装（用于前端）
if ! command -v node &> /dev/null; then
    echo -e "${RED}错误: 未找到 Node.js 环境${NC}"
    echo "请先安装 Node.js 16+ 版本"
    exit 1
fi

# 编译后端
echo -e "${YELLOW}[1/3] 编译后端服务...${NC}"
go build -o ./bin/scheduler ./cmd/scheduler
if [ $? -ne 0 ]; then
    echo -e "${RED}后端编译失败${NC}"
    exit 1
fi
echo -e "${GREEN}✓ 后端编译完成${NC}"

# 安装前端依赖
echo -e "${YELLOW}[2/3] 安装前端依赖...${NC}"
cd web
if [ ! -d "node_modules" ]; then
    npm install
    if [ $? -ne 0 ]; then
        echo -e "${RED}前端依赖安装失败${NC}"
        exit 1
    fi
fi
echo -e "${GREEN}✓ 前端依赖已安装${NC}"

# 启动服务
echo -e "${YELLOW}[3/3] 启动服务...${NC}"
cd ..

# 启动后端（后台运行）
echo "启动后端服务 (端口 3000)..."
./bin/scheduler > logs/scheduler.log 2>&1 &
BACKEND_PID=$!
echo $BACKEND_PID > .backend.pid

# 等待后端启动
sleep 2

# 启动前端开发服务器（前台运行）
echo "启动前端服务 (端口 5173)..."
cd web
npm run dev &
FRONTEND_PID=$!
cd ..
echo $FRONTEND_PID > .frontend.pid

echo ""
echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}✓ 服务启动成功！${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""
echo "后端 API: http://localhost:3000"
echo "前端页面: http://localhost:5173"
echo ""
echo "按 Ctrl+C 停止所有服务"
echo ""

# 等待中断信号
trap "echo '\n正在停止服务...'; kill $BACKEND_PID $FRONTEND_PID 2>/dev/null; rm -f .backend.pid .frontend.pid; echo '服务已停止'; exit 0" INT TERM

# 保持脚本运行
wait
