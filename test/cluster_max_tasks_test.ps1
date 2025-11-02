# Test maximum concurrent tasks for 3-node cluster
param(
    [int]$StartTasks = 1000,
    [int]$MaxTasks = 10000,
    [int]$StepSize = 2000,
    [string]$NodeUrl = "http://localhost:8081"
)

Write-Host "=== 3-Node Cluster Max Tasks Test ===" -ForegroundColor Green
Write-Host "Start: $StartTasks, Max: $MaxTasks, Step: $StepSize" -ForegroundColor Cyan
Write-Host ""

function Create-TestTask {
    param([int]$Id)
    
    $body = @{
        name = "load_test_$Id"
        cron_expr = "*/5 * * * *"
        command = "echo 'Task $Id'"
        timeout = 30
        max_retries = 1
        enabled = $true
    } | ConvertTo-Json
    
    try {
        Invoke-RestMethod -Uri "$NodeUrl/api/tasks" -Method Post -Body $body -ContentType "application/json" -TimeoutSec 5 | Out-Null
        return $true
    } catch {
        return $false
    }
}

function Get-Metrics {
    try {
        return Invoke-RestMethod -Uri "$NodeUrl/api/cluster/metrics" -Method Get -TimeoutSec 5
    } catch {
        return $null
    }
}

function Delete-TestTasks {
    try {
        $tasks = Invoke-RestMethod -Uri "$NodeUrl/api/tasks" -Method Get
        $count = 0
        foreach ($task in $tasks) {
            if ($task.name -like "load_test_*") {
                Invoke-RestMethod -Uri "$NodeUrl/api/tasks/$($task.id)" -Method Delete | Out-Null
                $count++
            }
        }
        Write-Host "Deleted $count tasks" -ForegroundColor Yellow
    } catch {}
}

$results = @()
$current = $StartTasks

while ($current -le $MaxTasks) {
    Write-Host "Testing $current tasks..." -ForegroundColor Cyan
    
    $created = 0
    for ($i = 1; $i -le $current; $i++) {
        if (Create-TestTask -Id $i) {
            $created++
        }
        if ($i % 100 -eq 0) {
            Write-Host "  Created $i tasks..." -ForegroundColor Gray
        }
    }
    
    Start-Sleep -Seconds 5
    
    $metrics = Get-Metrics
    if ($metrics) {
        Write-Host "  Healthy: $($metrics.cluster_healthy)" -ForegroundColor Green
        Write-Host "  CPU: $($metrics.avg_cpu_percent.ToString('F2'))%" -ForegroundColor Green
        Write-Host "  Memory: $($metrics.total_memory_mb.ToString('F2'))MB" -ForegroundColor Green
        
        $results += @{
            Tasks = $current
            Created = $created
            Healthy = $metrics.cluster_healthy
            CPU = $metrics.avg_cpu_percent
            Memory = $metrics.total_memory_mb
        }
    }
    
    Delete-TestTasks
    Start-Sleep -Seconds 3
    
    $current += $StepSize
}

Write-Host ""
Write-Host "=== Results ===" -ForegroundColor Green
$results | ForEach-Object {
    Write-Host "Tasks: $($_.Tasks) | Created: $($_.Created) | Healthy: $($_.Healthy) | CPU: $($_.CPU.ToString('F2'))% | Mem: $($_.Memory.ToString('F2'))MB"
}
