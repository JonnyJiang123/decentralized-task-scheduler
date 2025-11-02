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

# 编译服务
echo -e "${YELLOW}[1/2] 编译服务...${NC}"
go build -o ./bin/scheduler ./cmd/scheduler
if [ $? -ne 0 ]; then
    echo -e "${RED}编译失败${NC}"
    exit 1
fi
echo -e "${GREEN}✓ 编译完成${NC}"

# 创建必要目录
mkdir -p logs data

# 启动服务
echo -e "${YELLOW}[2/2] 启动服务...${NC}"

# 启动服务（后台运行）
echo "启动调度服务 (端口 3000)..."
./bin/scheduler > logs/scheduler.log 2>&1 &
SERVICE_PID=$!
echo $SERVICE_PID > .service.pid

# 等待服务启动
sleep 2

echo ""
echo -e "${GREEN}========================================${NC}"
echo -e "${GREEN}✓ 服务启动成功！${NC}"
echo -e "${GREEN}========================================${NC}"
echo ""
echo "访问地址: http://localhost:3000"
echo ""
echo "按 Ctrl+C 停止服务"
echo ""

# 等待中断信号
trap "echo '\n正在停止服务...'; kill $SERVICE_PID 2>/dev/null; rm -f .service.pid; echo '服务已停止'; exit 0" INT TERM

# 保持脚本运行
wait
