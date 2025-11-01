# API 文档

## 基础信息

- **Base URL**: `http://localhost:3000/api`
- **Content-Type**: `application/json`

## 健康检查

### GET /api/health

检查服务健康状态

**响应示例**:
```json
{
  "status": "ok",
  "time": "2025-11-01T22:00:00Z"
}
```

---

## 任务管理

### POST /api/tasks

创建新任务

**请求体**:
```json
{
  "name": "每日数据同步",
  "url": "https://api.example.com/sync",
  "type": "cron",
  "cronExpression": "0 0 2 * * *",
  "timeout": 30000,
  "retryCount": 3,
  "retryInterval": 1000,
  "description": "每天凌晨2点同步数据"
}
```

**字段说明**:
- `name` (string, required): 任务名称
- `url` (string, required): 请求 URL
- `type` (string, required): 任务类型
  - `once`: 一次性任务
  - `delayed`: 延迟任务
  - `periodic`: 周期任务
  - `cron`: Cron 表达式任务
- `cronExpression` (string): Cron 表达式（type=cron 时必填）
- `interval` (int): 执行间隔毫秒（type=periodic 时必填）
- `delay` (int): 延迟时间毫秒（type=delayed 时必填）
- `params` (string): 请求参数 JSON
- `timeout` (int): 超时时间毫秒，默认 30000
- `retryCount` (int): 重试次数，默认 3
- `retryInterval` (int): 重试间隔毫秒，默认 1000
- `description` (string): 任务描述

**响应示例**:
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "每日数据同步",
  "url": "https://api.example.com/sync",
  "type": "cron",
  "cronExpression": "0 0 2 * * *",
  "status": "active",
  "timeout": 30000,
  "retryCount": 3,
  "retryInterval": 1000,
  "description": "每天凌晨2点同步数据",
  "nextRunAt": "2025-11-02T02:00:00Z",
  "createdAt": "2025-11-01T22:00:00Z",
  "updatedAt": "2025-11-01T22:00:00Z"
}
```

---

### GET /api/tasks

获取任务列表

**查询参数**:
- `page` (int): 页码，默认 1
- `pageSize` (int): 每页数量，默认 10，最大 100
- `status` (string): 按状态过滤 (active/paused/completed/failed)
- `type` (string): 按类型过滤 (once/delayed/periodic/cron)

**响应示例**:
```json
{
  "tasks": [
    {
      "id": "550e8400-e29b-41d4-a716-446655440000",
      "name": "每日数据同步",
      "status": "active",
      ...
    }
  ],
  "pagination": {
    "page": 1,
    "pageSize": 10,
    "total": 25,
    "totalPage": 3
  }
}
```

---

### GET /api/tasks/:id

获取任务详情

**路径参数**:
- `id` (string): 任务 ID

**响应示例**:
```json
{
  "id": "550e8400-e29b-41d4-a716-446655440000",
  "name": "每日数据同步",
  "url": "https://api.example.com/sync",
  "type": "cron",
  "cronExpression": "0 0 2 * * *",
  "status": "active",
  "executionCount": 150,
  "lastRunAt": "2025-11-01T02:00:00Z",
  "nextRunAt": "2025-11-02T02:00:00Z",
  ...
}
```

---

### PUT /api/tasks/:id

更新任务

**路径参数**:
- `id` (string): 任务 ID

**请求体** (所有字段可选):
```json
{
  "name": "更新的任务名",
  "url": "https://new-api.example.com/sync",
  "cronExpression": "0 0 3 * * *",
  "timeout": 60000,
  "retryCount": 5,
  "description": "更新描述"
}
```

**响应**: 返回更新后的完整任务对象

---

### DELETE /api/tasks/:id

删除任务

**路径参数**:
- `id` (string): 任务 ID

**响应示例**:
```json
{
  "message": "Task deleted successfully"
}
```

---

### POST /api/tasks/:id/pause

暂停任务

**路径参数**:
- `id` (string): 任务 ID

**响应示例**:
```json
{
  "message": "Task paused successfully"
}
```

---

### POST /api/tasks/:id/resume

恢复任务

**路径参数**:
- `id` (string): 任务 ID

**响应示例**:
```json
{
  "message": "Task resumed successfully"
}
```

---

### GET /api/tasks/:taskId/executions

获取任务的执行记录

**路径参数**:
- `taskId` (string): 任务 ID

**查询参数**:
- `page` (int): 页码，默认 1
- `pageSize` (int): 每页数量，默认 20

**响应示例**:
```json
{
  "executions": [
    {
      "id": 12345,
      "taskId": "550e8400-e29b-41d4-a716-446655440000",
      "taskName": "每日数据同步",
      "success": true,
      "startTime": 1730476800000,
      "endTime": 1730476805000,
      "duration": 5000,
      "response": "{\"status\":\"ok\"}",
      "workerId": "worker-001",
      "createdAt": "2025-11-01T02:00:00Z"
    }
  ],
  "pagination": {
    "page": 1,
    "pageSize": 20,
    "total": 150,
    "totalPage": 8
  }
}
```

---

### GET /api/tasks/:taskId/stats

获取任务统计信息

**路径参数**:
- `taskId` (string): 任务 ID

**响应示例**:
```json
{
  "task": {
    "id": "550e8400-e29b-41d4-a716-446655440000",
    "name": "每日数据同步",
    ...
  },
  "stats": {
    "totalExecutions": 150,
    "successRate": 0.96,
    "executionCount": 150,
    "lastRunAt": "2025-11-01T02:00:00Z"
  },
  "latestExecutions": [...]
}
```

---

## 执行记录管理

### GET /api/executions

获取执行记录列表

**查询参数**:
- `page` (int): 页码，默认 1
- `pageSize` (int): 每页数量，默认 20
- `taskId` (string): 按任务 ID 过滤

**响应示例**:
```json
{
  "executions": [...],
  "pagination": {
    "page": 1,
    "pageSize": 20,
    "total": 500,
    "totalPage": 25
  }
}
```

---

### GET /api/executions/:id

获取执行记录详情

**路径参数**:
- `id` (string): 执行记录 ID

**响应示例**:
```json
{
  "id": 12345,
  "taskId": "550e8400-e29b-41d4-a716-446655440000",
  "taskName": "每日数据同步",
  "success": true,
  "startTime": 1730476800000,
  "endTime": 1730476805000,
  "duration": 5000,
  "error": "",
  "response": "{\"status\":\"ok\",\"recordsProcessed\":1500}",
  "workerId": "worker-001",
  "createdAt": "2025-11-01T02:00:00Z"
}
```

---

### GET /api/executions/stats

获取全局执行统计

**查询参数**:
- `startTime` (string): 开始时间 RFC3339 格式，默认 24 小时前
- `endTime` (string): 结束时间 RFC3339 格式，默认当前时间

**响应示例**:
```json
{
  "totalExecutions": 1500,
  "successCount": 1440,
  "failureCount": 60,
  "averageDuration": 5234.5
}
```

---

### POST /api/executions/cleanup

清理旧的执行记录

**查询参数**:
- `days` (int): 保留天数，默认 30

**响应示例**:
```json
{
  "message": "Old executions deleted successfully",
  "deleted": 250
}
```

---

## 错误响应

所有 API 在发生错误时返回统一格式：

```json
{
  "error": "错误描述信息"
}
```

**HTTP 状态码**:
- `200` - 成功
- `400` - 请求参数错误
- `404` - 资源未找到
- `500` - 服务器内部错误

---

## 使用示例

### cURL 示例

创建一次性任务：
```bash
curl -X POST http://localhost:3000/api/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "name": "测试任务",
    "url": "https://httpbin.org/post",
    "type": "once"
  }'
```

创建 Cron 任务（每天凌晨 2 点执行）：
```bash
curl -X POST http://localhost:3000/api/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "name": "每日备份",
    "url": "https://api.example.com/backup",
    "type": "cron",
    "cronExpression": "0 0 2 * * *",
    "timeout": 300000,
    "retryCount": 3
  }'
```

获取任务列表：
```bash
curl http://localhost:3000/api/tasks?page=1&pageSize=10
```

暂停任务：
```bash
curl -X POST http://localhost:3000/api/tasks/550e8400-e29b-41d4-a716-446655440000/pause
```

获取执行统计：
```bash
curl "http://localhost:3000/api/executions/stats?startTime=2025-11-01T00:00:00Z&endTime=2025-11-02T00:00:00Z"
```
