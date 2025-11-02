# Start a 3-node Raft cluster
# Each node will run on a different port with cluster mode enabled

Write-Host "Starting 3-node Raft cluster..." -ForegroundColor Green

# Build the scheduler binary
Write-Host "Building scheduler..." -ForegroundColor Yellow
go build -o bin/scheduler.exe cmd/scheduler/main.go

if ($LASTEXITCODE -ne 0) {
    Write-Host "Build failed!" -ForegroundColor Red
    exit 1
}

# Create data directories for each node
$nodes = @("node-1", "node-2", "node-3")
foreach ($node in $nodes) {
    $dataDir = "data/cluster/$node"
    if (!(Test-Path $dataDir)) {
        New-Item -ItemType Directory -Path $dataDir -Force | Out-Null
    }
}

# Start node 1
Write-Host "Starting node-1 on port 8081..." -ForegroundColor Cyan
Start-Process powershell -ArgumentList "-NoExit", "-Command", `
    "cd '$PWD'; $env:NODE_ID='node-1'; $env:HTTP_PORT='8081'; $env:DATA_DIR='data/cluster/node-1'; $env:CLUSTER_MODE='true'; $env:CLUSTER_CONFIG='cluster.config.json'; ./bin/scheduler.exe"

# Wait a bit for node 1 to start
Start-Sleep -Seconds 2

# Start node 2
Write-Host "Starting node-2 on port 8082..." -ForegroundColor Cyan
Start-Process powershell -ArgumentList "-NoExit", "-Command", `
    "cd '$PWD'; $env:NODE_ID='node-2'; $env:HTTP_PORT='8082'; $env:DATA_DIR='data/cluster/node-2'; $env:CLUSTER_MODE='true'; $env:CLUSTER_CONFIG='cluster.config.json'; ./bin/scheduler.exe"

# Wait a bit for node 2 to start
Start-Sleep -Seconds 2

# Start node 3
Write-Host "Starting node-3 on port 8083..." -ForegroundColor Cyan
Start-Process powershell -ArgumentList "-NoExit", "-Command", `
    "cd '$PWD'; $env:NODE_ID='node-3'; $env:HTTP_PORT='8083'; $env:DATA_DIR='data/cluster/node-3'; $env:CLUSTER_MODE='true'; $env:CLUSTER_CONFIG='cluster.config.json'; ./bin/scheduler.exe"

Write-Host ""
Write-Host "Cluster started successfully!" -ForegroundColor Green
Write-Host "Node 1: http://localhost:8081" -ForegroundColor Yellow
Write-Host "Node 2: http://localhost:8082" -ForegroundColor Yellow
Write-Host "Node 3: http://localhost:8083" -ForegroundColor Yellow
Write-Host ""
Write-Host "Check Raft status:" -ForegroundColor Yellow
Write-Host "  curl http://localhost:8081/raft/status" -ForegroundColor Gray
Write-Host "  curl http://localhost:8082/raft/status" -ForegroundColor Gray
Write-Host "  curl http://localhost:8083/raft/status" -ForegroundColor Gray
