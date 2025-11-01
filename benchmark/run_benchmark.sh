#!/bin/bash

# 性能测试运行脚本

echo "========================================="
echo "  千万级任务调度性能基准测试"
echo "========================================="

# 检查服务器是否运行
if ! curl -s http://localhost:3000/api/health > /dev/null; then
    echo "错误: 调度器服务未运行"
    echo "请先启动调度器: ./scheduler.exe"
    exit 1
fi

echo "✓ 服务器运行正常"
echo ""

# 运行基准测试
echo "开始性能测试..."
go run performance_benchmark.go

echo ""
echo "测试完成"
