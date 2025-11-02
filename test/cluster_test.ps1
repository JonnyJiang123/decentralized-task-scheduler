# Test 3-Node Raft Cluster
# This script starts a 3-node cluster and tests basic Raft functionality

Write-Host "=== Raft Cluster Test ===" -ForegroundColor Cyan
Write-Host ""

# Clean up previous data
Write-Host "Cleaning up previous test data..." -ForegroundColor Yellow
Remove-Item -Path "data/cluster" -Recurse -Force -ErrorAction SilentlyContinue
Remove-Item -Path "bin/scheduler.exe" -Force -ErrorAction SilentlyContinue

# Build the scheduler
Write-Host "Building scheduler..." -ForegroundColor Yellow
go build -o bin/scheduler.exe cmd/scheduler/main.go

if ($LASTEXITCODE -ne 0) {
    Write-Host "Build failed!" -ForegroundColor Red
    exit 1
}

Write-Host "✓ Build successful" -ForegroundColor Green
Write-Host ""

# Create cluster config
Write-Host "Creating cluster configuration..." -ForegroundColor Yellow
$clusterConfig = @{
    nodes = @(
        @{ id = "node-1"; address = "http://localhost:8081" }
        @{ id = "node-2"; address = "http://localhost:8082" }
        @{ id = "node-3"; address = "http://localhost:8083" }
    )
} | ConvertTo-Json -Depth 10

$clusterConfig | Out-File -FilePath "cluster.config.json" -Encoding UTF8
Write-Host "✓ Cluster config created" -ForegroundColor Green
Write-Host ""

# Start node 1
Write-Host "Starting node-1 on port 8081..." -ForegroundColor Cyan
$env:NODE_ID="node-1"
$env:HTTP_PORT="8081"
$env:DATA_DIR="data/cluster/node-1"
$env:CLUSTER_MODE="true"
$env:CLUSTER_CONFIG="cluster.config.json"

$node1 = Start-Process powershell -ArgumentList "-NoExit", "-Command", `
    "cd '$PWD'; `$env:NODE_ID='node-1'; `$env:HTTP_PORT='8081'; `$env:DATA_DIR='data/cluster/node-1'; `$env:CLUSTER_MODE='true'; `$env:CLUSTER_CONFIG='cluster.config.json'; ./bin/scheduler.exe" `
    -PassThru

Start-Sleep -Seconds 3

# Start node 2
Write-Host "Starting node-2 on port 8082..." -ForegroundColor Cyan
$node2 = Start-Process powershell -ArgumentList "-NoExit", "-Command", `
    "cd '$PWD'; `$env:NODE_ID='node-2'; `$env:HTTP_PORT='8082'; `$env:DATA_DIR='data/cluster/node-2'; `$env:CLUSTER_MODE='true'; `$env:CLUSTER_CONFIG='cluster.config.json'; ./bin/scheduler.exe" `
    -PassThru

Start-Sleep -Seconds 3

# Start node 3
Write-Host "Starting node-3 on port 8083..." -ForegroundColor Cyan
$node3 = Start-Process powershell -ArgumentList "-NoExit", "-Command", `
    "cd '$PWD'; `$env:NODE_ID='node-3'; `$env:HTTP_PORT='8083'; `$env:DATA_DIR='data/cluster/node-3'; `$env:CLUSTER_MODE='true'; `$env:CLUSTER_CONFIG='cluster.config.json'; ./bin/scheduler.exe" `
    -PassThru

Write-Host ""
Write-Host "✓ All nodes started" -ForegroundColor Green
Write-Host ""

# Wait for nodes to stabilize
Write-Host "Waiting for cluster to stabilize..." -ForegroundColor Yellow
Start-Sleep -Seconds 5

# Test Raft status
Write-Host ""
Write-Host "=== Testing Raft Status ===" -ForegroundColor Cyan
Write-Host ""

$ports = @(8081, 8082, 8083)
$leader = $null

foreach ($port in $ports) {
    try {
        Write-Host "Node on port $port" ":" -ForegroundColor Yellow
        $response = Invoke-RestMethod -Uri "http://localhost:$port/raft/status" -Method Get
        
        $status = "  State: $($response.state)"
        if ($response.state -eq "leader") {
            $status += " [LEADER]"
            $leader = $port
            Write-Host $status -ForegroundColor Green
        } else {
            Write-Host $status -ForegroundColor Gray
        }
        
        Write-Host "  Term: $($response.term)" -ForegroundColor Gray
        Write-Host "  Leader ID: $($response.leaderId)" -ForegroundColor Gray
        Write-Host "  Log Length: $($response.logLength)" -ForegroundColor Gray
        Write-Host "  Commit Index: $($response.commitIndex)" -ForegroundColor Gray
        Write-Host ""
    }
    catch {
        Write-Host "  ERROR: Failed to get status - $($_.Exception.Message)" -ForegroundColor Red
        Write-Host ""
    }
}

# Summary
Write-Host "=== Test Summary ===" -ForegroundColor Cyan
if ($leader) {
    Write-Host "✓ Leader elected on port $leader" -ForegroundColor Green
} else {
    Write-Host "✗ No leader elected" -ForegroundColor Red
}

Write-Host ""
Write-Host "Cluster is running. Access points:" -ForegroundColor Yellow
Write-Host "  Node 1: http://localhost:8081" -ForegroundColor Gray
Write-Host "  Node 2: http://localhost:8082" -ForegroundColor Gray
Write-Host "  Node 3: http://localhost:8083" -ForegroundColor Gray
Write-Host ""
Write-Host "Press any key to stop all nodes and exit..." -ForegroundColor Yellow
$null = $Host.UI.RawUI.ReadKey("NoEcho,IncludeKeyDown")

# Cleanup
Write-Host ""
Write-Host "Stopping all nodes..." -ForegroundColor Yellow
Stop-Process -Id $node1.Id -Force -ErrorAction SilentlyContinue
Stop-Process -Id $node2.Id -Force -ErrorAction SilentlyContinue
Stop-Process -Id $node3.Id -Force -ErrorAction SilentlyContinue

Write-Host "✓ All nodes stopped" -ForegroundColor Green
