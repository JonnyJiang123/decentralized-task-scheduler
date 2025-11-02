# 集群容量测试 - 验证3节点集群支持的最大定时任务数
# 测试策略：逐步增加任务数量，观察系统性能和稳定性

param(
    [int]$StartCount = 1000,
    [int]$MaxCount = 50000,
    [int]$Step = 5000,
    [int]$TestDuration = 30  # 每个测试持续时间（秒）
)

$BaseUrl = "http://localhost:8081"

Write-Host "========================================" -ForegroundColor Cyan
Write-Host "集群容量压力测试" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan
Write-Host "起始任务数: $StartCount"
Write-Host "最大任务数: $MaxCount"
Write-Host "步长: $Step"
Write-Host "每轮测试时长: $TestDuration 秒"
Write-Host ""

function Get-ClusterStatus {
    try {
        $node1 = Invoke-RestMethod -Uri "http://localhost:8081/raft/status" -ErrorAction SilentlyContinue
        $node2 = Invoke-RestMethod -Uri "http://localhost:8082/raft/status" -ErrorAction SilentlyContinue
        $node3 = Invoke-RestMethod -Uri "http://localhost:8083/raft/status" -ErrorAction SilentlyContinue
        
        return @{
            Node1 = $node1
            Node2 = $node2
            Node3 = $node3
            Leader = if ($node1.state -eq "leader") { "node-1" } 
                     elseif ($node2.state -eq "leader") { "node-2" }
                     elseif ($node3.state -eq "leader") { "node-3" }
                     else { "none" }
        }
    } catch {
        Write-Host "获取集群状态失败: $_" -ForegroundColor Red
        return $null
    }
}

function Get-SystemMetrics {
    $processes = Get-Process -Name scheduler -ErrorAction SilentlyContinue
    if ($processes) {
        $totalCpu = ($processes | Measure-Object -Property CPU -Sum).Sum
        $totalMem = ($processes | Measure-Object -Property WorkingSet64 -Sum).Sum / 1MB
        
        return @{
            ProcessCount = $processes.Count
            TotalCPU = [math]::Round($totalCpu, 2)
            TotalMemoryMB = [math]::Round($totalMem, 2)
            Processes = $processes | ForEach-Object {
                @{
                    Id = $_.Id
                    CPU = [math]::Round($_.CPU, 2)
                    MemoryMB = [math]::Round($_.WorkingSet64 / 1MB, 2)
                }
            }
        }
    }
    return $null
}

function Create-BatchTasks {
    param([int]$Count, [int]$BatchSize = 1000)
    
    Write-Host "创建 $Count 个定时任务..." -ForegroundColor Yellow
    
    $created = 0
    $failed = 0
    
    for ($i = 0; $i -lt $Count; $i += $BatchSize) {
        $batchCount = [Math]::Min($BatchSize, $Count - $i)
        
        $tasks = @()
        for ($j = 0; $j -lt $batchCount; $j++) {
            $taskId = $i + $j + 1
            $tasks += @{
                name = "stress_test_task_$taskId"
                type = "cron"
                cron_expr = "*/5 * * * *"  # 每5分钟执行
                url = "http://httpbin.org/delay/1"
                method = "GET"
                timeout = 5
                max_retries = 0
                enabled = $true
            }
        }
        
        try {
            $body = @{ tasks = $tasks } | ConvertTo-Json -Depth 10
            $response = Invoke-RestMethod -Uri "$BaseUrl/api/tasks/batch/create" -Method Post -Body $body -ContentType "application/json" -TimeoutSec 30
            $created += $response.created
            $failed += $response.failed
            
            Write-Progress -Activity "创建任务" -Status "$created/$Count 已创建" -PercentComplete (($i + $batchCount) / $Count * 100)
        } catch {
            Write-Host "批量创建失败: $_" -ForegroundColor Red
            $failed += $batchCount
        }
    }
    
    Write-Progress -Activity "创建任务" -Completed
    
    return @{
        Created = $created
        Failed = $failed
    }
}

function Get-TaskStats {
    try {
        $response = Invoke-RestMethod -Uri "$BaseUrl/api/tasks?page=1&pageSize=1" -ErrorAction SilentlyContinue
        return @{
            Total = $response.total
            Active = $response.total
        }
    } catch {
        return @{ Total = 0; Active = 0 }
    }
}

function Delete-AllTasks {
    Write-Host "清理所有测试任务..." -ForegroundColor Yellow
    
    try {
        $page = 1
        $deleted = 0
        
        while ($true) {
            $response = Invoke-RestMethod -Uri "$BaseUrl/api/tasks?page=$page&pageSize=100"
            if ($response.tasks.Count -eq 0) { break }
            
            foreach ($task in $response.tasks) {
                try {
                    Invoke-RestMethod -Uri "$BaseUrl/api/tasks/$($task.id)" -Method Delete -ErrorAction SilentlyContinue | Out-Null
                    $deleted++
                } catch { }
            }
            
            Write-Progress -Activity "删除任务" -Status "$deleted 已删除"
            
            if ($response.tasks.Count -lt 100) { break }
            $page++
        }
        
        Write-Progress -Activity "删除任务" -Completed
        Write-Host "已删除 $deleted 个任务" -ForegroundColor Green
    } catch {
        Write-Host "清理任务失败: $_" -ForegroundColor Red
    }
}

# 主测试流程
$results = @()

Write-Host "`n检查集群状态..." -ForegroundColor Cyan
$clusterStatus = Get-ClusterStatus
if (-not $clusterStatus) {
    Write-Host "集群未运行，请先启动集群！" -ForegroundColor Red
    exit 1
}

Write-Host "集群状态: Leader = $($clusterStatus.Leader)" -ForegroundColor Green
Write-Host ""

# 清理旧任务
Delete-AllTasks
Start-Sleep -Seconds 2

# 逐步增加任务数量进行测试
for ($taskCount = $StartCount; $taskCount -le $MaxCount; $taskCount += $Step) {
    Write-Host "`n========================================" -ForegroundColor Cyan
    Write-Host "测试轮次: $taskCount 个任务" -ForegroundColor Cyan
    Write-Host "========================================" -ForegroundColor Cyan
    
    # 获取测试前系统指标
    $beforeMetrics = Get-SystemMetrics
    Write-Host "测试前系统状态:"
    Write-Host "  进程数: $($beforeMetrics.ProcessCount)"
    Write-Host "  总CPU时间: $($beforeMetrics.TotalCPU)s"
    Write-Host "  总内存: $($beforeMetrics.TotalMemoryMB) MB"
    
    # 创建任务
    $startTime = Get-Date
    $createResult = Create-BatchTasks -Count $taskCount
    $createTime = ((Get-Date) - $startTime).TotalSeconds
    
    Write-Host "`n任务创建结果:"
    Write-Host "  成功: $($createResult.Created)" -ForegroundColor Green
    Write-Host "  失败: $($createResult.Failed)" -ForegroundColor $(if ($createResult.Failed -gt 0) { "Red" } else { "Green" })
    Write-Host "  耗时: $([math]::Round($createTime, 2)) 秒"
    
    # 等待系统稳定
    Write-Host "`n等待系统稳定 ($TestDuration 秒)..." -ForegroundColor Yellow
    Start-Sleep -Seconds $TestDuration
    
    # 获取测试后系统指标
    $afterMetrics = Get-SystemMetrics
    $taskStats = Get-TaskStats
    
    Write-Host "`n测试后系统状态:"
    Write-Host "  任务总数: $($taskStats.Total)"
    Write-Host "  进程数: $($afterMetrics.ProcessCount)"
    Write-Host "  总CPU时间: $($afterMetrics.TotalCPU)s"
    Write-Host "  总内存: $($afterMetrics.TotalMemoryMB) MB"
    Write-Host "  内存增长: $([math]::Round($afterMetrics.TotalMemoryMB - $beforeMetrics.TotalMemoryMB, 2)) MB"
    
    # 检查集群健康状态
    $clusterHealthy = $true
    $clusterStatus = Get-ClusterStatus
    if (-not $clusterStatus -or $clusterStatus.Leader -eq "none") {
        Write-Host "`n⚠️  集群状态异常！" -ForegroundColor Red
        $clusterHealthy = $false
    }
    
    # 记录结果
    $results += @{
        TaskCount = $taskCount
        Created = $createResult.Created
        Failed = $createResult.Failed
        CreateTimeSeconds = [math]::Round($createTime, 2)
        MemoryMB = $afterMetrics.TotalMemoryMB
        MemoryGrowthMB = [math]::Round($afterMetrics.TotalMemoryMB - $beforeMetrics.TotalMemoryMB, 2)
        ClusterHealthy = $clusterHealthy
        Leader = $clusterStatus.Leader
    }
    
    # 如果失败率超过5%或集群不健康，停止测试
    if ($createResult.Failed -gt ($taskCount * 0.05) -or -not $clusterHealthy) {
        Write-Host "`n⚠️  检测到系统压力过大或集群异常，停止测试" -ForegroundColor Red
        break
    }
    
    # 清理任务准备下一轮
    if ($taskCount -lt $MaxCount) {
        Delete-AllTasks
        Start-Sleep -Seconds 5
    }
}

# 输出测试总结
Write-Host "`n`n========================================" -ForegroundColor Cyan
Write-Host "测试结果汇总" -ForegroundColor Cyan
Write-Host "========================================" -ForegroundColor Cyan

$results | ForEach-Object {
    $status = if ($_.ClusterHealthy -and $_.Failed -eq 0) { "✅ 通过" } else { "❌ 失败" }
    Write-Host "`n任务数: $($_.TaskCount) - $status"
    Write-Host "  创建成功率: $([math]::Round($_.Created / $_.TaskCount * 100, 2))%"
    Write-Host "  创建耗时: $($_.CreateTimeSeconds)s"
    Write-Host "  内存占用: $($_.MemoryMB) MB (增长 $($_.MemoryGrowthMB) MB)"
    Write-Host "  集群Leader: $($_.Leader)"
}

# 找出最大成功任务数
$maxSuccess = ($results | Where-Object { $_.ClusterHealthy -and $_.Failed -eq 0 } | Measure-Object -Property TaskCount -Maximum).Maximum

Write-Host "`n`n========================================" -ForegroundColor Green
Write-Host "结论: 3节点集群可稳定支持 $maxSuccess 个定时任务" -ForegroundColor Green
Write-Host "========================================" -ForegroundColor Green
