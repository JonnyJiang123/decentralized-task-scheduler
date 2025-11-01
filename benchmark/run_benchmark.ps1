# 性能测试运行脚本 (PowerShell)

Write-Host "=========================================" -ForegroundColor Cyan
Write-Host "  千万级任务调度性能基准测试" -ForegroundColor Cyan
Write-Host "=========================================" -ForegroundColor Cyan
Write-Host ""

# 检查服务器是否运行
try {
    $response = Invoke-WebRequest -Uri "http://localhost:3000/api/health" -TimeoutSec 5 -ErrorAction Stop
    Write-Host "✓ 服务器运行正常" -ForegroundColor Green
} catch {
    Write-Host "错误: 调度器服务未运行" -ForegroundColor Red
    Write-Host "请先启动调度器: .\scheduler.exe" -ForegroundColor Yellow
    exit 1
}

Write-Host ""

# 询问测试规模
Write-Host "选择测试规模:" -ForegroundColor Yellow
Write-Host "1. 小规模测试 (1万任务, 适合快速验证)"
Write-Host "2. 中规模测试 (10万任务, 默认)"
Write-Host "3. 大规模测试 (100万任务)"
Write-Host "4. 极限测试 (1000万任务, 需要大量资源)"
Write-Host ""

$choice = Read-Host "请选择 [1-4] (默认:2)"
if ([string]::IsNullOrWhiteSpace($choice)) {
    $choice = "2"
}

Write-Host ""
Write-Host "开始性能测试..." -ForegroundColor Green
Write-Host ""

# 根据选择设置环境变量并运行
switch ($choice) {
    "1" {
        Write-Host "运行小规模测试..." -ForegroundColor Cyan
        $env:TEST_SCALE = "small"
    }
    "2" {
        Write-Host "运行中规模测试..." -ForegroundColor Cyan
        $env:TEST_SCALE = "medium"
    }
    "3" {
        Write-Host "运行大规模测试..." -ForegroundColor Cyan
        $env:TEST_SCALE = "large"
    }
    "4" {
        Write-Host "运行极限测试..." -ForegroundColor Cyan
        Write-Host "警告: 此测试将消耗大量系统资源!" -ForegroundColor Red
        $env:TEST_SCALE = "extreme"
    }
    default {
        Write-Host "无效选择，使用默认中规模测试" -ForegroundColor Yellow
        $env:TEST_SCALE = "medium"
    }
}

# 运行测试
go run .\performance_benchmark.go

Write-Host ""
Write-Host "=========================================" -ForegroundColor Cyan
Write-Host "  测试完成" -ForegroundColor Cyan
Write-Host "=========================================" -ForegroundColor Cyan
