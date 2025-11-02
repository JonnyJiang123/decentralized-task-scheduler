#!/usr/bin/env pwsh
# 简单的API测试脚本

$baseUrl = "http://localhost:3000"

Write-Host "====== 基础功能测试 ======`n" -ForegroundColor Cyan

# 1. 健康检查
Write-Host "[1/6] 健康检查..." -ForegroundColor Yellow
try {
    $health = Invoke-RestMethod -Uri "$baseUrl/health" -Method GET
    Write-Host "  ✓ 服务状态: $($health.status)" -ForegroundColor Green
} catch {
    Write-Host "  ✗ 服务未启动" -ForegroundColor Red
    exit 1
}

# 2. 创建任务
Write-Host "`n[2/6] 创建测试任务..." -ForegroundColor Yellow
$taskBody = @{
    name = "功能测试任务"
    url = "http://httpbin.org/post"
    type = "once"
    timeout = 10000
    retryCount = 3
} | ConvertTo-Json

try {
    $task = Invoke-RestMethod -Uri "$baseUrl/api/tasks" -Method POST -Body $taskBody -ContentType "application/json"
    $taskId = $task.id
    Write-Host "  ✓ 任务已创建: $taskId" -ForegroundColor Green
} catch {
    Write-Host "  ✗ 创建失败: $($_.Exception.Message)" -ForegroundColor Red
    exit 1
}

# 3. 获取任务
Write-Host "`n[3/6] 获取任务..." -ForegroundColor Yellow
try {
    $getTask = Invoke-RestMethod -Uri "$baseUrl/api/tasks/$taskId" -Method GET
    Write-Host "  ✓ 任务名称: $($getTask.name)" -ForegroundColor Green
    Write-Host "  ✓ 任务状态: $($getTask.status)" -ForegroundColor Green
} catch {
    Write-Host "  ✗ 获取失败" -ForegroundColor Red
}

# 4. 获取任务列表
Write-Host "`n[4/6] 获取任务列表..." -ForegroundColor Yellow
try {
    $list = Invoke-RestMethod -Uri "$baseUrl/api/tasks?page=1&pageSize=10" -Method GET
    Write-Host "  ✓ 任务总数: $($list.total)" -ForegroundColor Green
    Write-Host "  ✓ 当前页: $($list.tasks.Count) 条" -ForegroundColor Green
} catch {
    Write-Host "  ✗ 获取列表失败" -ForegroundColor Red
}

# 5. 等待任务执行
Write-Host "`n[5/6] 等待任务执行 (3秒)..." -ForegroundColor Yellow
Start-Sleep -Seconds 3

try {
    $executions = Invoke-RestMethod -Uri "$baseUrl/api/executions?page=1&pageSize=10" -Method GET
    Write-Host "  ✓ 执行记录数: $($executions.total)" -ForegroundColor Green
} catch {
    Write-Host "  ✗ 获取执行记录失败" -ForegroundColor Red
}

# 6. 删除任务
Write-Host "`n[6/6] 清理测试任务..." -ForegroundColor Yellow
try {
    Invoke-RestMethod -Uri "$baseUrl/api/tasks/$taskId" -Method DELETE | Out-Null
    Write-Host "  ✓ 任务已删除" -ForegroundColor Green
} catch {
    Write-Host "  ✗ 删除失败" -ForegroundColor Red
}

Write-Host "`n====== 基础功能测试完成 ======" -ForegroundColor Cyan
