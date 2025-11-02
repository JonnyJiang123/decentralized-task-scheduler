# 功能测试脚本
# 测试Go版本任务调度器的所有核心功能

$baseUrl = "http://localhost:3000"
$testResults = @()

Write-Host "====== 任务调度器功能测试 ======" -ForegroundColor Cyan
Write-Host "基础URL: $baseUrl`n" -ForegroundColor Yellow

# 辅助函数
function Test-API {
    param(
        [string]$Name,
        [string]$Method,
        [string]$Url,
        [object]$Body = $null,
        [hashtable]$ExpectedFields = @{}
    )
    
    Write-Host "测试: $Name" -ForegroundColor Yellow
    
    try {
        $params = @{
            Uri = $Url
            Method = $Method
            ContentType = "application/json"
            TimeoutSec = 10
        }
        
        if ($Body) {
            $params.Body = ($Body | ConvertTo-Json -Depth 10)
        }
        
        $response = Invoke-RestMethod @params
        
        # 验证预期字段
        $allFieldsValid = $true
        foreach ($field in $ExpectedFields.Keys) {
            if ($null -eq $response.$field) {
                Write-Host "  ✗ 缺少字段: $field" -ForegroundColor Red
                $allFieldsValid = $false
            }
        }
        
        if ($allFieldsValid) {
            Write-Host "  ✓ 通过" -ForegroundColor Green
            $script:testResults += @{Name=$Name; Status="通过"; Result=$response}
            return $response
        } else {
            Write-Host "  ✗ 失败: 响应字段不完整" -ForegroundColor Red
            $script:testResults += @{Name=$Name; Status="失败"; Error="响应字段不完整"}
            return $null
        }
    }
    catch {
        Write-Host "  ✗ 失败: $($_.Exception.Message)" -ForegroundColor Red
        $script:testResults += @{Name=$Name; Status="失败"; Error=$_.Exception.Message}
        return $null
    }
}

# 1. 健康检查
Write-Host "`n【1. 健康检查】" -ForegroundColor Cyan
Test-API -Name "健康检查" -Method GET -Url "$baseUrl/health" -ExpectedFields @{status=$true}

# 2. 获取系统指标
Write-Host "`n【2. 系统监控】" -ForegroundColor Cyan
Test-API -Name "获取系统指标" -Method GET -Url "$baseUrl/api/metrics" -ExpectedFields @{cpuUsage=$true; memoryUsage=$true}

# 3. 任务CRUD操作
Write-Host "`n【3. 任务CRUD操作】" -ForegroundColor Cyan

# 3.1 创建一次性任务
$onceTask = @{
    name = "测试一次性任务"
    url = "http://httpbin.org/post"
    type = "once"
    timeout = 10000
    retryCount = 3
}
$createdOnce = Test-API -Name "创建一次性任务" -Method POST -Url "$baseUrl/api/tasks" -Body $onceTask -ExpectedFields @{id=$true; name=$true}
$onceTaskId = $createdOnce.id

# 3.2 创建定时任务
$cronTask = @{
    name = "测试Cron任务"
    url = "http://httpbin.org/post"
    type = "cron"
    cronExpression = "*/5 * * * *"
    timeout = 10000
    retryCount = 3
}
$createdCron = Test-API -Name "创建Cron任务" -Method POST -Url "$baseUrl/api/tasks" -Body $cronTask -ExpectedFields @{id=$true; name=$true}
$cronTaskId = $createdCron.id

# 3.3 获取任务列表
Test-API -Name "获取任务列表" -Method GET -Url "$baseUrl/api/tasks?page=1&pageSize=10" -ExpectedFields @{tasks=$true; total=$true}

# 3.4 获取单个任务
if ($onceTaskId) {
    Test-API -Name "获取单个任务" -Method GET -Url "$baseUrl/api/tasks/$onceTaskId" -ExpectedFields @{id=$true; name=$true}
}

# 3.5 更新任务
if ($onceTaskId) {
    $updateBody = @{
        name = "更新后的任务名称"
    }
    Test-API -Name "更新任务" -Method PUT -Url "$baseUrl/api/tasks/$onceTaskId" -Body $updateBody
}

# 4. 任务控制操作
Write-Host "`n【4. 任务控制操作】" -ForegroundColor Cyan

if ($cronTaskId) {
    # 4.1 暂停任务
    Test-API -Name "暂停任务" -Method POST -Url "$baseUrl/api/tasks/$cronTaskId/pause"
    
    Start-Sleep -Seconds 1
    
    # 4.2 恢复任务
    Test-API -Name "恢复任务" -Method POST -Url "$baseUrl/api/tasks/$cronTaskId/resume"
}

# 5. 执行记录测试
Write-Host "`n【5. 执行记录】" -ForegroundColor Cyan

# 等待任务执行
Write-Host "等待任务执行..." -ForegroundColor Yellow
Start-Sleep -Seconds 3

# 5.1 获取执行记录列表
Test-API -Name "获取执行记录列表" -Method GET -Url "$baseUrl/api/executions?page=1&pageSize=10" -ExpectedFields @{executions=$true; total=$true}

# 5.2 获取任务执行历史
if ($onceTaskId) {
    Test-API -Name "获取任务执行历史" -Method GET -Url "$baseUrl/api/tasks/$onceTaskId/history?limit=10"
}

# 6. 批量操作测试
Write-Host "`n【6. 批量操作】" -ForegroundColor Cyan

# 6.1 批量创建任务
$batchTasks = @()
for ($i = 1; $i -le 10; $i++) {
    $batchTasks += @{
        name = "批量任务_$i"
        url = "http://httpbin.org/post"
        type = "once"
        timeout = 10000
        retryCount = 3
    }
}

Write-Host "创建10个批量任务..." -ForegroundColor Yellow
$batchCreated = @()
foreach ($task in $batchTasks) {
    $result = Test-API -Name "批量创建任务 #$($batchTasks.IndexOf($task)+1)" -Method POST -Url "$baseUrl/api/tasks" -Body $task -ExpectedFields @{id=$true}
    if ($result) {
        $batchCreated += $result.id
    }
}

# 7. 并发性能测试
Write-Host "`n【7. 并发性能测试】" -ForegroundColor Cyan

Write-Host "创建100个并发任务..." -ForegroundColor Yellow
$concurrentStart = Get-Date
$jobs = @()

for ($i = 1; $i -le 100; $i++) {
    $job = Start-Job -ScriptBlock {
        param($url, $index)
        $task = @{
            name = "并发任务_$index"
            url = "http://httpbin.org/post"
            type = "once"
            timeout = 10000
            retryCount = 3
        } | ConvertTo-Json
        
        try {
            Invoke-RestMethod -Uri "$url/api/tasks" -Method POST -Body $task -ContentType "application/json" -TimeoutSec 10
        } catch {
            $null
        }
    } -ArgumentList $baseUrl, $i
    $jobs += $job
}

# 等待所有任务完成
$jobs | Wait-Job -Timeout 30 | Out-Null
$successCount = ($jobs | Receive-Job -ErrorAction SilentlyContinue | Where-Object { $_ -ne $null }).Count
$jobs | Remove-Job -Force

$concurrentDuration = (Get-Date) - $concurrentStart
Write-Host "  并发创建完成: $successCount/100 成功" -ForegroundColor $(if($successCount -ge 90){"Green"}else{"Red"})
Write-Host "  耗时: $($concurrentDuration.TotalSeconds) 秒" -ForegroundColor Yellow

# 8. 清理测试数据
Write-Host "`n【8. 清理测试数据】" -ForegroundColor Cyan

# 删除创建的任务
$taskIdsToDelete = @($onceTaskId, $cronTaskId) + $batchCreated
$deleteCount = 0

foreach ($taskId in $taskIdsToDelete) {
    if ($taskId) {
        try {
            Invoke-RestMethod -Uri "$baseUrl/api/tasks/$taskId" -Method DELETE -TimeoutSec 5
            $deleteCount++
        } catch {
            # 忽略删除错误
        }
    }
}

Write-Host "  已删除 $deleteCount 个测试任务" -ForegroundColor Green

# 9. 测试总结
Write-Host "`n====== 测试总结 ======" -ForegroundColor Cyan

$passCount = ($testResults | Where-Object { $_.Status -eq "通过" }).Count
$failCount = ($testResults | Where-Object { $_.Status -eq "失败" }).Count
$totalCount = $testResults.Count

Write-Host "总测试数: $totalCount" -ForegroundColor Yellow
Write-Host "通过: $passCount" -ForegroundColor Green
Write-Host "失败: $failCount" -ForegroundColor $(if($failCount -eq 0){"Green"}else{"Red"})
Write-Host "通过率: $([math]::Round($passCount / $totalCount * 100, 2))%" -ForegroundColor Yellow

if ($failCount -gt 0) {
    Write-Host "`n失败的测试:" -ForegroundColor Red
    $testResults | Where-Object { $_.Status -eq "失败" } | ForEach-Object {
        Write-Host "  - $($_.Name): $($_.Error)" -ForegroundColor Red
    }
}

Write-Host "`n测试完成！" -ForegroundColor Cyan

# 返回测试结果
return @{
    Total = $totalCount
    Passed = $passCount
    Failed = $failCount
    PassRate = [math]::Round($passCount / $totalCount * 100, 2)
}
