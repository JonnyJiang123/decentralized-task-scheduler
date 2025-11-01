# 去中心化任务调度系统API参考文档

本文档详细介绍去中心化任务调度系统提供的所有API接口，帮助开发者集成和使用该系统。

## 1. API概述

系统提供了完整的RESTful API，用于管理任务、查询系统状态和集群信息。所有API接口都以`/api/`前缀开始。

### 1.1 基础URL

本地开发环境：`http://localhost:3000/api/`
生产环境：根据实际部署配置的域名，如`http://scheduler.your-domain.com/api/`

### 1.2 认证方式

注：当前版本API接口未提供内置认证机制，建议在生产环境中通过反向代理（如Nginx）或API网关添加认证和授权机制。

### 1.3 响应格式

所有API接口返回JSON格式的数据，基本响应结构如下：

```json
{
  "success": true,  // 操作是否成功
  "data": {},      // 返回的数据
  "message": "",   // 消息描述
  "code": 0        // 错误码，0表示成功
}
```

## 2. 健康检查API

### 2.1 获取系统健康状态

**请求**：
```
GET /api/health
```

**响应**：
```json
{
  "success": true,
  "data": {
    "status": "UP",
    "version": "1.0.0",
    "uptime": 1234567,  // 系统运行时间（毫秒）
    "memoryUsage": {
      "rss": 123456789,     // 常驻集大小
      "heapTotal": 123456789,  // 堆总量
      "heapUsed": 123456789,   // 堆使用量
      "external": 123456789    // 外部内存使用量
    }
  },
  "message": "System is healthy",
  "code": 0
}
```

## 3. 任务管理API

### 3.1 创建任务

**请求**：
```
POST /api/tasks
```

**请求体**：
```json
{
  "name": "任务名称",
  "url": "http://example.com/api",
  "type": "cron",  // 可选值: once, delayed, periodic, cron
  "cronExpression": "0 * * * *",  // type为cron时必填
  "interval": 60000,  // type为periodic时必填，单位毫秒
  "delay": 30000,  // type为delayed时必填，单位毫秒
  "params": {"param1": "value1"},  // 任务参数
  "timeout": 30000,  // 任务超时时间，单位毫秒
  "retryCount": 3,  // 失败重试次数
  "retryInterval": 1000,  // 重试间隔，单位毫秒
  "description": "任务描述"
}
```

**响应**：
```json
{
  "success": true,
  "data": {
    "id": "task-123456",
    "name": "任务名称",
    "type": "cron",
    "url": "http://example.com/api",
    "cronExpression": "0 * * * *",
    "params": {"param1": "value1"},
    "timeout": 30000,
    "retryCount": 3,
    "retryInterval": 1000,
    "status": "active",
    "nextExecutionTime": 1688888888888,
    "createdTime": 1688888888888,
    "updatedTime": 1688888888888,
    "description": "任务描述"
  },
  "message": "Task created successfully",
  "code": 0
}
```

### 3.2 获取所有任务

**请求**：
```
GET /api/tasks?status=active&type=cron&page=1&pageSize=10
```

**参数说明**：
- `status`：可选，任务状态过滤（active, paused, completed, failed）
- `type`：可选，任务类型过滤（once, delayed, periodic, cron）
- `page`：可选，页码，默认为1
- `pageSize`：可选，每页记录数，默认为10

**响应**：
```json
{
  "success": true,
  "data": {
    "tasks": [
      {
        "id": "task-123456",
        "name": "任务名称",
        "type": "cron",
        "status": "active",
        "nextExecutionTime": 1688888888888,
        "lastExecutionTime": 1688888888888,
        "createdTime": 1688888888888
      }
      // 更多任务...
    ],
    "total": 100,
    "page": 1,
    "pageSize": 10,
    "pages": 10
  },
  "message": "Tasks fetched successfully",
  "code": 0
}
```

### 3.3 获取单个任务详情

**请求**：
```
GET /api/tasks/:id
```

**路径参数**：
- `id`：任务ID

**响应**：
```json
{
  "success": true,
  "data": {
    "id": "task-123456",
    "name": "任务名称",
    "type": "cron",
    "url": "http://example.com/api",
    "cronExpression": "0 * * * *",
    "params": {"param1": "value1"},
    "timeout": 30000,
    "retryCount": 3,
    "retryInterval": 1000,
    "status": "active",
    "nextExecutionTime": 1688888888888,
    "lastExecutionTime": 1688888888888,
    "lastResult": {
      "id": "result-123456",
      "taskId": "task-123456",
      "startTime": 1688888888888,
      "endTime": 1688888888888,
      "duration": 1000,
      "status": "success",
      "output": "success",
      "retryCount": 0
    },
    "createdTime": 1688888888888,
    "updatedTime": 1688888888888,
    "description": "任务描述"
  },
  "message": "Task fetched successfully",
  "code": 0
}
```

### 3.4 更新任务

**请求**：
```
PUT /api/tasks/:id
```

**路径参数**：
- `id`：任务ID

**请求体**：
```json
{
  "name": "新任务名称",
  "url": "http://new-example.com/api",
  "params": {"param1": "new-value"},
  "timeout": 60000,
  "description": "新任务描述"
}
```

**响应**：
```json
{
  "success": true,
  "data": {
    "id": "task-123456",
    "name": "新任务名称",
    "type": "cron",
    "url": "http://new-example.com/api",
    "cronExpression": "0 * * * *",
    "params": {"param1": "new-value"},
    "timeout": 60000,
    "retryCount": 3,
    "retryInterval": 1000,
    "status": "active",
    "nextExecutionTime": 1688888888888,
    "lastExecutionTime": 1688888888888,
    "createdTime": 1688888888888,
    "updatedTime": 1688888888888,
    "description": "新任务描述"
  },
  "message": "Task updated successfully",
  "code": 0
}
```

### 3.5 删除任务

**请求**：
```
DELETE /api/tasks/:id
```

**路径参数**：
- `id`：任务ID

**响应**：
```json
{
  "success": true,
  "data": true,
  "message": "Task deleted successfully",
  "code": 0
}
```

### 3.6 暂停任务

**请求**：
```
POST /api/tasks/:id/pause
```

**路径参数**：
- `id`：任务ID

**响应**：
```json
{
  "success": true,
  "data": {
    "id": "task-123456",
    "status": "paused"
  },
  "message": "Task paused successfully",
  "code": 0
}
```

### 3.7 恢复任务

**请求**：
```
POST /api/tasks/:id/resume
```

**路径参数**：
- `id`：任务ID

**响应**：
```json
{
  "success": true,
  "data": {
    "id": "task-123456",
    "status": "active"
  },
  "message": "Task resumed successfully",
  "code": 0
}
```

### 3.8 触发任务立即执行

**请求**：
```
POST /api/tasks/:id/trigger
```

**路径参数**：
- `id`：任务ID

**响应**：
```json
{
  "success": true,
  "data": {
    "id": "result-123456",
    "taskId": "task-123456",
    "startTime": 1688888888888,
    "endTime": 1688888888888,
    "duration": 1000,
    "status": "success",
    "output": "success",
    "retryCount": 0
  },
  "message": "Task triggered and executed successfully",
  "code": 0
}
```

### 3.9 获取任务执行日志

**请求**：
```
GET /api/tasks/:id/logs?page=1&pageSize=10&status=success
```

**路径参数**：
- `id`：任务ID

**查询参数**：
- `page`：可选，页码，默认为1
- `pageSize`：可选，每页记录数，默认为10
- `status`：可选，执行状态过滤（success, failed, timeout）

**响应**：
```json
{
  "success": true,
  "data": {
    "logs": [
      {
        "id": "result-123456",
        "taskId": "task-123456",
        "startTime": 1688888888888,
        "endTime": 1688888888888,
        "duration": 1000,
        "status": "success",
        "output": "success",
        "retryCount": 0
      }
      // 更多日志...
    ],
    "total": 100,
    "page": 1,
    "pageSize": 10,
    "pages": 10
  },
  "message": "Task logs fetched successfully",
  "code": 0
}
```

## 4. 集群管理API

### 4.1 获取集群统计信息

**请求**：
```
GET /api/cluster/stats
```

**响应**：
```json
{
  "success": true,
  "data": {
    "nodeCount": 3,
    "activeNodes": 3,
    "pendingTasks": 0,
    "runningTasks": 10,
    "totalTasks": 1000,
    "leaderNodeId": "node-123456",
    "averageCpuLoad": 0.5,
    "averageMemoryUsage": 0.6
  },
  "message": "Cluster stats fetched successfully",
  "code": 0
}
```

### 4.2 获取集群节点列表

**请求**：
```
GET /api/cluster/nodes
```

**响应**：
```json
{
  "success": true,
  "data": [
    {
      "id": "node-123456",
      "host": "192.168.1.1",
      "port": 3000,
      "status": "active",
      "isLeader": true,
      "lastHeartbeat": 1688888888888,
      "taskCount": 5,
      "systemInfo": {
        "cpuCount": 4,
        "cpuLoad": 0.4,
        "memoryTotal": 8589934592,
        "memoryUsed": 5368709120,
        "diskTotal": 107374182400,
        "diskUsed": 26843545600
      }
    }
    // 更多节点...
  ],
  "message": "Cluster nodes fetched successfully",
  "code": 0
}
```

### 4.3 获取单个节点详情

**请求**：
```
GET /api/cluster/nodes/:id
```

**路径参数**：
- `id`：节点ID

**响应**：
```json
{
  "success": true,
  "data": {
    "id": "node-123456",
    "host": "192.168.1.1",
    "port": 3000,
    "status": "active",
    "isLeader": true,
    "lastHeartbeat": 1688888888888,
    "taskCount": 5,
    "runningTasks": [
      {
        "id": "task-123456",
        "name": "任务名称",
        "status": "running",
        "startTime": 1688888888888
      }
      // 更多运行中的任务...
    ],
    "systemInfo": {
      "cpuCount": 4,
      "cpuLoad": 0.4,
      "memoryTotal": 8589934592,
      "memoryUsed": 5368709120,
      "diskTotal": 107374182400,
      "diskUsed": 26843545600
    }
  },
  "message": "Node details fetched successfully",
  "code": 0
}
```

## 5. 调度器管理API

### 5.1 获取调度器状态

**请求**：
```
GET /api/scheduler/status
```

**响应**：
```json
{
  "success": true,
  "data": {
    "status": "running",
    "taskQueueLength": 0,
    "maxConcurrentTasks": 1000,
    "currentConcurrentTasks": 10,
    "schedulingDelay": 5,  // 调度延迟，单位毫秒
    "averageExecutionTime": 1000,  // 平均执行时间，单位毫秒
    "successRate": 99.5,  // 成功率，百分比
    "failedTasks": 5  // 失败任务数
  },
  "message": "Scheduler status fetched successfully",
  "code": 0
}
```

### 5.2 启动调度器

**请求**：
```
POST /api/scheduler/start
```

**响应**：
```json
{
  "success": true,
  "data": {
    "status": "running"
  },
  "message": "Scheduler started successfully",
  "code": 0
}
```

### 5.3 暂停调度器

**请求**：
```
POST /api/scheduler/pause
```

**响应**：
```json
{
  "success": true,
  "data": {
    "status": "paused"
  },
  "message": "Scheduler paused successfully",
  "code": 0
}
```

## 6. 批量操作API

### 6.1 批量创建任务

**请求**：
```
POST /api/tasks/batch
```

**请求体**：
```json
{
  "tasks": [
    {
      "name": "任务1",
      "url": "http://example.com/api1",
      "type": "cron",
      "cronExpression": "0 * * * *"
    },
    {
      "name": "任务2",
      "url": "http://example.com/api2",
      "type": "periodic",
      "interval": 60000
    }
    // 更多任务...
  ]
}
```

**响应**：
```json
{
  "success": true,
  "data": {
    "createdCount": 2,
    "tasks": [
      {
        "id": "task-123456",
        "name": "任务1",
        "status": "active"
      },
      {
        "id": "task-789012",
        "name": "任务2",
        "status": "active"
      }
    ]
  },
  "message": "Tasks created successfully",
  "code": 0
}
```

### 6.2 批量删除任务

**请求**：
```
DELETE /api/tasks/batch
```

**请求体**：
```json
{
  "taskIds": ["task-123456", "task-789012"]
}
```

**响应**：
```json
{
  "success": true,
  "data": {
    "deletedCount": 2
  },
  "message": "Tasks deleted successfully",
  "code": 0
}
```

### 6.3 批量暂停任务

**请求**：
```
POST /api/tasks/batch/pause
```

**请求体**：
```json
{
  "taskIds": ["task-123456", "task-789012"]
}
```

**响应**：
```json
{
  "success": true,
  "data": {
    "pausedCount": 2
  },
  "message": "Tasks paused successfully",
  "code": 0
}
```

### 6.4 批量恢复任务

**请求**：
```
POST /api/tasks/batch/resume
```

**请求体**：
```json
{
  "taskIds": ["task-123456", "task-789012"]
}
```

**响应**：
```json
{
  "success": true,
  "data": {
    "resumedCount": 2
  },
  "message": "Tasks resumed successfully",
  "code": 0
}
```

## 7. 任务执行回调API

### 7.1 任务执行回调接口

**请求**：
```
POST /api/tasks/callback/:taskId
```

**路径参数**：
- `taskId`：任务ID

**请求体**：
```json
{
  "status": "success",  // 可选值: success, failed, timeout
  "output": "执行结果",
  "error": "错误信息",  // 仅在status为failed时有效
  "duration": 1000  // 执行时间，单位毫秒
}
```

**响应**：
```json
{
  "success": true,
  "data": {
    "id": "result-123456",
    "taskId": "task-123456",
    "status": "success"
  },
  "message": "Task execution result received",
  "code": 0
}
```

## 8. 系统配置API

### 8.1 获取系统配置

**请求**：
```
GET /api/config
```

**响应**：
```json
{
  "success": true,
  "data": {
    "logLevel": "info",
    "dbType": "mysql",
    "maxConcurrentTasks": 1000,
    "scanInterval": 10,
    "heartbeatInterval": 5000,
    "workerExpiryTimeout": 30000
  },
  "message": "System config fetched successfully",
  "code": 0
}
```

### 8.2 更新系统配置

**请求**：
```
PUT /api/config
```

**请求体**：
```json
{
  "logLevel": "debug",
  "maxConcurrentTasks": 2000,
  "scanInterval": 5
}
```

**响应**：
```json
{
  "success": true,
  "data": {
    "logLevel": "debug",
    "maxConcurrentTasks": 2000,
    "scanInterval": 5,
    "heartbeatInterval": 5000,
    "workerExpiryTimeout": 30000
  },
  "message": "System config updated successfully",
  "code": 0
}
```

## 9. 错误码说明

| 错误码 | 描述 | 解决方案 |
|-------|------|---------|
| 0 | 成功 | - |
| 400 | 参数错误 | 检查请求参数是否正确 |
| 401 | 未授权 | 提供有效的认证信息 |
| 403 | 禁止访问 | 检查权限设置 |
| 404 | 资源不存在 | 确认资源ID是否正确 |
| 405 | 方法不支持 | 检查HTTP方法是否正确 |
| 429 | 请求过多 | 减少请求频率 |
| 500 | 服务器内部错误 | 检查系统日志获取详细错误信息 |
| 503 | 服务不可用 | 稍后重试，或联系系统管理员 |

## 10. 最佳实践

### 10.1 任务管理建议

- 使用有意义的任务名称，便于识别和管理
- 合理设置任务的超时时间，避免长时间阻塞
- 根据任务重要性设置合适的重试次数和间隔
- 定期清理不需要的任务，保持系统整洁

### 10.2 API调用建议

- 使用分页查询获取大量任务数据
- 批量操作API适用于处理大量任务，减少API调用次数
- 合理设置请求超时时间，避免请求长时间等待
- 实现错误重试机制，处理网络波动等临时问题

### 10.3 性能优化建议

- 避免频繁创建和删除任务
- 批量操作优于单个操作
- 减少不必要的查询操作
- 使用过滤器减少返回的数据量

## 11. 总结

本API参考文档详细介绍了去中心化任务调度系统提供的所有API接口，包括任务管理、集群管理、调度器管理等功能。开发者可以根据本文档集成和使用该系统，实现各种定时任务调度需求。