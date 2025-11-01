# 执行日志显示问题修复

## 问题描述

用户报告执行日志页面存在两个问题：
1. 任务名称显示为 "undefined" 而不是实际的任务名称
2. 失败任务没有显示错误原因

## 根本原因

1. **任务名称问题**：`TaskResult` 接口中只存储了 `taskId`，没有存储 `taskName`。前端UI期望从执行日志中直接获取任务名称，但数据库中没有存储这个字段。

2. **错误信息问题**：前端UI使用了 `execution.status` 而不是 `execution.success` 来判断执行状态，导致状态显示不正确。

## 解决方案

### 1. 更新 TaskResult 接口

在 `src/core/interfaces.ts` 中为 `TaskResult` 接口添加 `taskName` 字段：

```typescript
export interface TaskResult {
  taskId: string;
  taskName: string; // 新增：任务名称，方便在日志中显示
  success: boolean;
  startTime: number;
  endTime: number;
  duration: number;
  error?: string;
  response?: string;
  workerId: string;
}
```

### 2. 更新调度器保存执行结果

在 `src/core/decentralized_scheduler.ts` 中，所有创建 `TaskResult` 的地方都添加 `taskName` 字段：

```typescript
const taskResult: TaskResult = {
  taskId: task.id,
  taskName: task.name, // 添加任务名称
  success: result.success,
  startTime: result.startTime,
  endTime: result.endTime,
  duration: result.duration,
  error: result.error,
  response: result.response,
  workerId: this.workerId
};
```

共修改了以下3个位置：
- `executeTask()` 方法中的正常执行结果
- `executeTask()` 方法中的排队结果
- `executeTask()` 方法的 catch 块中的错误结果

### 3. 更新 SQLite 执行日志仓库

在 `src/persistence/sqlite_execution_repository.ts` 中：

#### 3.1 更新数据库表结构

```typescript
CREATE TABLE IF NOT EXISTS executions (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  task_id TEXT NOT NULL,
  task_name TEXT NOT NULL,  -- 新增字段
  success INTEGER NOT NULL,
  start_time INTEGER NOT NULL,
  end_time INTEGER NOT NULL,
  duration INTEGER NOT NULL,
  error TEXT,
  response TEXT,
  worker_id TEXT NOT NULL
)
```

#### 3.2 更新数据转换方法

```typescript
private taskResultToRow(execution: TaskResult): any {
  return {
    task_id: execution.taskId,
    task_name: execution.taskName, // 新增
    success: execution.success ? 1 : 0,
    // ... 其他字段
  };
}

private rowToTaskResult(row: any): TaskResult {
  return {
    taskId: row.task_id,
    taskName: row.task_name, // 新增
    success: row.success === 1,
    // ... 其他字段
  };
}
```

#### 3.3 更新 SQL 插入语句

```typescript
INSERT INTO executions (
  task_id, task_name, success, start_time, end_time, duration, error, response, worker_id
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
```

### 4. 更新前端 UI

在 `src/ui/index.html` 中：

#### 4.1 修复表格显示

```javascript
${executions.map(execution => `
  <tr class="hover:bg-gray-50 transition-colors">
    <td class="px-6 py-4 whitespace-nowrap text-sm font-medium text-gray-900">
      ${execution.taskName || 'undefined'}  <!-- 使用 taskName -->
    </td>
    <td class="px-6 py-4 whitespace-nowrap">
      <span class="px-2 inline-flex text-xs leading-5 font-semibold rounded-full ${execution.success ? 'bg-green-100 text-green-800' : 'bg-red-100 text-red-800'}">
        ${execution.success ? '成功' : '失败'}  <!-- 使用 success 而不是 status -->
      </span>
    </td>
    <!-- ... 其他列 -->
  </tr>
`).join('')}
```

#### 4.2 更新详情模态框

```javascript
function showExecutionDetailsModal(execution) {
  // ...
  <div class="mb-4">
    <p class="text-sm font-medium text-gray-500 mb-1">任务名称</p>
    <p class="text-sm text-gray-900">${execution.taskName || 'undefined'}</p>
  </div>
  
  <div class="mb-4">
    <p class="text-sm font-medium text-gray-500 mb-1">执行状态</p>
    <span class="px-2 inline-flex text-xs leading-5 font-semibold rounded-full ${execution.success ? 'bg-green-100 text-green-800' : 'bg-red-100 text-red-800'}">
      ${execution.success ? '成功' : '失败'}
    </span>
  </div>
  
  ${execution.response ? `
  <div class="mb-4">
    <p class="text-sm font-medium text-gray-500 mb-1">响应内容</p>
    <pre class="bg-gray-50 p-3 rounded-md text-xs text-gray-800 overflow-x-auto whitespace-pre-wrap">${execution.response}</pre>
  </div>
  ` : ''}
  
  ${execution.error ? `
  <div class="mb-4">
    <p class="text-sm font-medium text-red-600 mb-1">错误信息</p>
    <pre class="bg-red-50 p-3 rounded-md text-xs text-red-800 overflow-x-auto whitespace-pre-wrap">${execution.error}</pre>
  </div>
  ` : ''}
  // ...
}
```

## 修改的文件列表

1. `src/core/interfaces.ts` - 更新 `TaskResult` 接口
2. `src/core/decentralized_scheduler.ts` - 在所有创建 TaskResult 的地方添加 taskName
3. `src/persistence/sqlite_execution_repository.ts` - 更新数据库表结构和数据转换
4. `src/ui/index.html` - 修复前端显示逻辑

## 数据库迁移

由于表结构发生变化（新增 `task_name` 字段），需要：

### 方案 1：删除旧数据库（推荐用于开发环境）

```bash
rm -f ./data/executions.sqlite
```

重启应用后会自动创建新的数据库表结构。

### 方案 2：迁移现有数据（生产环境）

```sql
-- 1. 创建新表
CREATE TABLE executions_new (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  task_id TEXT NOT NULL,
  task_name TEXT NOT NULL,
  success INTEGER NOT NULL,
  start_time INTEGER NOT NULL,
  end_time INTEGER NOT NULL,
  duration INTEGER NOT NULL,
  error TEXT,
  response TEXT,
  worker_id TEXT NOT NULL
);

-- 2. 迁移数据（task_name 设置为默认值）
INSERT INTO executions_new (
  id, task_id, task_name, success, start_time, end_time, 
  duration, error, response, worker_id
)
SELECT 
  id, task_id, 'Unknown Task', success, start_time, end_time, 
  duration, error, response, worker_id
FROM executions;

-- 3. 删除旧表
DROP TABLE executions;

-- 4. 重命名新表
ALTER TABLE executions_new RENAME TO executions;

-- 5. 重建索引
CREATE INDEX idx_executions_task_id ON executions(task_id);
CREATE INDEX idx_executions_start_time ON executions(start_time DESC);
CREATE INDEX idx_executions_success ON executions(success);
CREATE INDEX idx_executions_worker_id ON executions(worker_id);
```

## 测试验证

### 测试步骤

1. 启动应用：
   ```bash
   bun run start.ts --port 4000
   ```

2. 创建测试任务（通过 API 或 Web UI）：
   - 成功任务：访问 https://www.baidu.com
   - 失败任务：访问无效域名

3. 检查执行日志页面：
   - 任务名称应正确显示（不再是 "undefined"）
   - 失败任务应显示具体错误信息
   - 成功任务应显示响应内容

### 预期结果

- ✅ 所有执行日志的任务名称正确显示
- ✅ 失败任务显示详细的错误信息（如 DNS 解析失败、连接超时等）
- ✅ 成功任务显示响应内容
- ✅ 详情模态框正确显示所有信息

## 影响范围

- 影响所有新创建的执行日志记录
- 需要清空或迁移现有执行日志数据库
- API 响应格式保持兼容（新增字段不影响现有消费者）

## 回滚方案

如需回滚：
1. 恢复 4 个文件的修改
2. 删除新数据库文件
3. 重启应用

## 附加改进

此次修复还包括以下改进：
- 在详情模态框中新增"工作节点"信息显示
- 使用 `whitespace-pre-wrap` 确保错误信息和响应内容的换行正确显示
- 优化了错误信息的显示样式（红色背景突出显示）
