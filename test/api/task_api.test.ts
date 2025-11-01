import { describe, it, expect, beforeEach, afterEach } from 'bun:test';
import { createTestServer, mockRequest, generateTestTaskData, generateExpectedTaskResponse, cleanupTestData, runTaskTypeTests, expectResponse, expectTaskResponseValid } from '../test_utils';
import type { Task } from '../../src/core/interfaces';

// 任务API单元测试
describe('任务管理API测试', () => {
  let server: any;
  let scheduler: any;
  let repository: any;
  let logger: any;

  // 在每个测试前创建新的测试服务器和清空数据
  beforeEach(async () => {
    const testServer = await createTestServer();
    server = testServer.server;
    scheduler = testServer.scheduler;
    repository = testServer.repository;
    logger = testServer.logger;
  });

  // 在每个测试后清理数据
  afterEach(async () => {
    await cleanupTestData(repository, logger);
  });

  // 测试获取所有任务接口
  describe('GET /tasks', () => {
    it('应该返回所有任务的列表', async () => {
      // 创建测试任务
      const task1 = generateTestTaskData({ name: 'Task 1' });
      const task2 = generateTestTaskData({ name: 'Task 2', status: 'paused' });
      
      const taskId1 = await scheduler.addTask(task1);
      const taskId2 = await scheduler.addTask(task2);

      // 发送请求
      const response = await mockRequest(server, {
        method: 'GET',
        url: '/tasks'
      });

      // 验证响应
      expect(response.status).toBe(200);
      expect(Array.isArray(response.body)).toBe(true);
      expect(response.body).toHaveLength(2);
      
      // 验证任务数据
      const taskIds = response.body.map((task: any) => task.id);
      expect(taskIds).toContain(taskId1);
      expect(taskIds).toContain(taskId2);
    });

    it('应该支持按状态过滤任务', async () => {
      // 创建不同状态的任务
      const activeTask = generateTestTaskData({ name: 'Active Task' });
      const pausedTask = generateTestTaskData({ name: 'Paused Task', status: 'paused' });
      
      await scheduler.addTask(activeTask);
      await scheduler.addTask(pausedTask);

      // 过滤active状态的任务
      const activeResponse = await mockRequest(server, {
        method: 'GET',
        url: '/tasks',
        params: { status: 'active' }
      });
      
      expect(activeResponse.status).toBe(200);
      expect(activeResponse.body).toHaveLength(1);
      expect(activeResponse.body[0].status).toBe('active');

      // 过滤paused状态的任务
      const pausedResponse = await mockRequest(server, {
        method: 'GET',
        url: '/tasks',
        params: { status: 'paused' }
      });
      
      expect(pausedResponse.status).toBe(200);
      expect(pausedResponse.body).toHaveLength(1);
      expect(pausedResponse.body[0].status).toBe('paused');
    });

    it('当没有任务时应该返回空数组', async () => {
      // 确保仓库为空
      const response = await mockRequest(server, {
        method: 'GET',
        url: '/tasks'
      });

      expect(response.status).toBe(200);
      expect(Array.isArray(response.body)).toBe(true);
      expect(response.body).toHaveLength(0);
    });

    it('应该正确处理无效的状态参数', async () => {
      // 创建一些测试任务
      const task = generateTestTaskData();
      await scheduler.addTask(task);

      // 使用无效的状态参数
      const response = await mockRequest(server, {
        method: 'GET',
        url: '/tasks',
        params: { status: 'invalid_status' }
      });

      // 应该返回所有任务而不是出错
      expect(response.status).toBe(200);
      expect(Array.isArray(response.body)).toBe(true);
      expect(response.body.length).toBeGreaterThanOrEqual(1);
    });
  });

  // 测试获取单个任务接口
  describe('GET /tasks/:id', () => {
    it('应该返回指定ID的任务详情', async () => {
      // 创建测试任务
      const taskData = generateTestTaskData({ name: 'Specific Task' });
      const taskId = await scheduler.addTask(taskData);
      const task = await scheduler.getTask(taskId);

      // 发送请求
      const response = await mockRequest(server, {
        method: 'GET',
        url: `/tasks/${taskId}`
      });

      // 验证响应
      expect(response.status).toBe(200);
      expectTaskResponseValid(response.body);
      expect(response.body.id).toBe(taskId);
      expect(response.body.name).toBe('Specific Task');
    });

    it('当任务不存在时应该返回404错误', async () => {
      // 使用不存在的任务ID
      const nonExistentId = 'non-existent-task-id';
      
      const response = await mockRequest(server, {
        method: 'GET',
        url: `/tasks/${nonExistentId}`
      });

      expect(response.status).toBe(404);
      expect(response.body).toEqual({ error: 'Task not found' });
    });

    it('应该正确处理格式无效的任务ID', async () => {
      // 使用格式无效的任务ID
      const invalidId = 'invalid-id-format';
      
      const response = await mockRequest(server, {
        method: 'GET',
        url: `/tasks/${invalidId}`
      });

      // 应该返回404而不是500错误
      expect(response.status).toBe(404);
      expect(response.body).toEqual({ error: 'Task not found' });
    });
  });

  // 测试创建任务接口
  describe('POST /tasks', () => {
    it('应该成功创建新任务', async () => {
      // 准备任务数据
      const taskData = generateTestTaskData({
        name: 'New Task',
        url: 'http://example.com/new-task'
      });

      // 发送请求
      const response = await mockRequest(server, {
        method: 'POST',
        url: '/tasks',
        body: taskData
      });

      // 验证响应
      expect(response.status).toBe(201);
      expectTaskResponseValid(response.body);
      expect(response.body.name).toBe('New Task');
      expect(response.body.url).toBe('http://example.com/new-task');
      expect(response.body.status).toBe('active');

      // 验证任务已保存
      const createdTask = await scheduler.getTask(response.body.id);
      expect(createdTask).toBeTruthy();
    });

    it('应该成功创建所有类型的任务', async () => {
      await runTaskTypeTests(server);
    });

    it('当缺少必要字段时应该返回422错误', async () => {
      // 缺少name和url
      const invalidTaskData = {
        type: 'once'
      };

      const response = await mockRequest(server, {
        method: 'POST',
        url: '/tasks',
        body: invalidTaskData
      });

      expect(response.status).toBe(422);
    });

    it('当提供无效的cron表达式时应该返回400错误', async () => {
      const invalidCronTask = generateTestTaskData({
        type: 'cron',
        cronExpression: 'invalid-cron-expression'
      });

      const response = await mockRequest(server, {
        method: 'POST',
        url: '/tasks',
        body: invalidCronTask
      });

      expect(response.status).toBe(400);
      expect(response.body.error).toContain('Invalid cron expression');
    });

    it('当提供无效的任务类型时应该返回422错误', async () => {
      // @ts-ignore - 故意使用无效的任务类型
      const invalidTypeTask = generateTestTaskData({
        type: 'invalid_type'
      });

      const response = await mockRequest(server, {
        method: 'POST',
        url: '/tasks',
        body: invalidTypeTask
      });

      expect(response.status).toBe(422);
    });

    it('应该成功创建带有所有可选字段的任务', async () => {
      const completeTaskData = {
        name: 'Complete Task',
        url: 'http://example.com/complete',
        type: 'periodic',
        interval: 60000,
        params: {
          param1: 'value1',
          param2: 'value2'
        },
        timeout: 30000,
        retryCount: 5,
        retryInterval: 2000,
        description: 'A complete task with all fields'
      };

      const response = await mockRequest(server, {
        method: 'POST',
        url: '/tasks',
        body: completeTaskData
      });

      expect(response.status).toBe(201);
      expectTaskResponseValid(response.body);
      
      // 验证所有字段都被正确保存
      expect(response.body.interval).toBe(60000);
      expect(response.body.params).toEqual(completeTaskData.params);
      expect(response.body.timeout).toBe(30000);
      expect(response.body.retryCount).toBe(5);
      expect(response.body.retryInterval).toBe(2000);
      expect(response.body.description).toBe('A complete task with all fields');
    });
  });

  // 测试更新任务接口
  describe('PUT /tasks/:id', () => {
    it('应该成功更新任务信息', async () => {
      // 创建测试任务
      const originalTaskData = generateTestTaskData({ name: 'Original Task' });
      const taskId = await scheduler.addTask(originalTaskData);

      // 准备更新数据
      const updateData = {
        name: 'Updated Task',
        url: 'http://example.com/updated',
        status: 'paused'
      };

      // 发送请求
      const response = await mockRequest(server, {
        method: 'PUT',
        url: `/tasks/${taskId}`,
        body: updateData
      });

      // 验证响应
      expect(response.status).toBe(200);
      expectTaskResponseValid(response.body);
      expect(response.body.name).toBe('Updated Task');
      expect(response.body.url).toBe('http://example.com/updated');
      expect(response.body.status).toBe('paused');

      // 验证任务已更新
      const updatedTask = await scheduler.getTask(taskId);
      expect(updatedTask?.name).toBe('Updated Task');
      expect(updatedTask?.url).toBe('http://example.com/updated');
      expect(updatedTask?.status).toBe('paused');
    });

    it('应该成功更新任务的部分字段', async () => {
      // 创建测试任务
      const originalTaskData = generateTestTaskData({
        name: 'Partial Update Task',
        url: 'http://example.com/original'
      });
      const taskId = await scheduler.addTask(originalTaskData);
      const originalTask = await scheduler.getTask(taskId);

      // 只更新名称
      const partialUpdateData = {
        name: 'Partially Updated Task'
      };

      // 发送请求
      const response = await mockRequest(server, {
        method: 'PUT',
        url: `/tasks/${taskId}`,
        body: partialUpdateData
      });

      // 验证响应
      expect(response.status).toBe(200);
      expect(response.body.name).toBe('Partially Updated Task');
      expect(response.body.url).toBe('http://example.com/original'); // 未更新的字段保持不变

      // 验证只有指定字段被更新
      const updatedTask = await scheduler.getTask(taskId);
      expect(updatedTask?.name).toBe('Partially Updated Task');
      expect(updatedTask?.url).toBe(originalTask?.url);
      expect(updatedTask?.type).toBe(originalTask?.type);
    });

    it('当任务不存在时应该返回404错误', async () => {
      const nonExistentId = 'non-existent-task-id';
      const updateData = { name: 'This should not matter' };

      const response = await mockRequest(server, {
        method: 'PUT',
        url: `/tasks/${nonExistentId}`,
        body: updateData
      });

      expect(response.status).toBe(404);
      expect(response.body).toEqual({ error: 'Task not found' });
    });

    it('当提供无效的数据时应该返回400错误', async () => {
      // 创建测试任务
      const taskData = generateTestTaskData();
      const taskId = await scheduler.addTask(taskData);

      // 提供无效的cron表达式
      const invalidUpdateData = {
        type: 'cron',
        cronExpression: 'invalid-cron'
      };

      const response = await mockRequest(server, {
        method: 'PUT',
        url: `/tasks/${taskId}`,
        body: invalidUpdateData
      });

      expect(response.status).toBe(400);
      expect(response.body.error).toContain('Invalid cron expression');
    });

    it('应该正确处理空的更新数据', async () => {
      // 创建测试任务
      const taskData = generateTestTaskData({ name: 'Empty Update Test' });
      const taskId = await scheduler.addTask(taskData);

      // 发送空的更新数据
      const response = await mockRequest(server, {
        method: 'PUT',
        url: `/tasks/${taskId}`,
        body: {}
      });

      // 应该成功但不做任何更改
      expect(response.status).toBe(200);
      expect(response.body.name).toBe('Empty Update Test');
    });
  });

  // 测试删除任务接口
  describe('DELETE /tasks/:id', () => {
    it('应该成功删除任务', async () => {
      // 创建测试任务
      const taskData = generateTestTaskData({ name: 'Task to Delete' });
      const taskId = await scheduler.addTask(taskData);

      // 发送请求
      const response = await mockRequest(server, {
        method: 'DELETE',
        url: `/tasks/${taskId}`
      });

      // 验证响应
      expect(response.status).toBe(204);
      expect(response.body).toBeNull();

      // 验证任务已删除
      const deletedTask = await scheduler.getTask(taskId);
      expect(deletedTask).toBeNull();
    });

    it('当任务不存在时应该返回404错误', async () => {
      const nonExistentId = 'non-existent-task-id';

      const response = await mockRequest(server, {
        method: 'DELETE',
        url: `/tasks/${nonExistentId}`
      });

      expect(response.status).toBe(404);
      expect(response.body).toEqual({ error: 'Task not found' });
    });

    it('应该正确处理格式无效的任务ID', async () => {
      const invalidId = 'invalid-id-format';

      const response = await mockRequest(server, {
        method: 'DELETE',
        url: `/tasks/${invalidId}`
      });

      expect(response.status).toBe(404);
      expect(response.body).toEqual({ error: 'Task not found' });
    });
  });

  // 测试暂停任务接口
  describe('POST /tasks/:id/pause', () => {
    it('应该成功暂停任务', async () => {
      // 创建测试任务（默认是active状态）
      const taskData = generateTestTaskData({ name: 'Task to Pause' });
      const taskId = await scheduler.addTask(taskData);

      // 发送请求
      const response = await mockRequest(server, {
        method: 'POST',
        url: `/tasks/${taskId}/pause`
      });

      // 验证响应
      expect(response.status).toBe(200);
      expectTaskResponseValid(response.body);
      expect(response.body.status).toBe('paused');

      // 验证任务已暂停
      const pausedTask = await scheduler.getTask(taskId);
      expect(pausedTask?.status).toBe('paused');
    });

    it('当任务不存在时应该返回404错误', async () => {
      const nonExistentId = 'non-existent-task-id';

      const response = await mockRequest(server, {
        method: 'POST',
        url: `/tasks/${nonExistentId}/pause`
      });

      expect(response.status).toBe(404);
      expect(response.body).toEqual({ error: 'Task not found' });
    });

    it('应该可以暂停已经暂停的任务（幂等操作）', async () => {
      // 创建一个已暂停的任务
      const taskData = generateTestTaskData({ name: 'Already Paused Task', status: 'paused' });
      const taskId = await scheduler.addTask(taskData);

      // 再次尝试暂停
      const response = await mockRequest(server, {
        method: 'POST',
        url: `/tasks/${taskId}/pause`
      });

      // 应该成功但状态保持不变
      expect(response.status).toBe(200);
      expect(response.body.status).toBe('paused');
    });
  });

  // 测试恢复任务接口
  describe('POST /tasks/:id/resume', () => {
    it('应该成功恢复任务', async () => {
      // 创建一个暂停的任务
      const taskData = generateTestTaskData({ name: 'Task to Resume', status: 'paused' });
      const taskId = await scheduler.addTask(taskData);

      // 发送请求
      const response = await mockRequest(server, {
        method: 'POST',
        url: `/tasks/${taskId}/resume`
      });

      // 验证响应
      expect(response.status).toBe(200);
      expectTaskResponseValid(response.body);
      expect(response.body.status).toBe('active');

      // 验证任务已恢复
      const resumedTask = await scheduler.getTask(taskId);
      expect(resumedTask?.status).toBe('active');
    });

    it('当任务不存在时应该返回404错误', async () => {
      const nonExistentId = 'non-existent-task-id';

      const response = await mockRequest(server, {
        method: 'POST',
        url: `/tasks/${nonExistentId}/resume`
      });

      expect(response.status).toBe(404);
      expect(response.body).toEqual({ error: 'Task not found' });
    });

    it('应该可以恢复已经激活的任务（幂等操作）', async () => {
      // 创建一个已激活的任务
      const taskData = generateTestTaskData({ name: 'Already Active Task' });
      const taskId = await scheduler.addTask(taskData);

      // 再次尝试恢复
      const response = await mockRequest(server, {
        method: 'POST',
        url: `/tasks/${taskId}/resume`
      });

      // 应该成功但状态保持不变
      expect(response.status).toBe(200);
      expect(response.body.status).toBe('active');
    });
  });

  // 测试触发任务执行接口
  describe('POST /tasks/:id/trigger', () => {
    it('应该成功触发任务执行', async () => {
      // 创建测试任务
      const taskData = generateTestTaskData({ name: 'Task to Trigger' });
      const taskId = await scheduler.addTask(taskData);

      // 发送请求
      const response = await mockRequest(server, {
        method: 'POST',
        url: `/tasks/${taskId}/trigger`
      });

      // 验证响应
      expect(response.status).toBe(200);
      expect(response.body).toHaveProperty('message', 'Task triggered successfully');
      expect(response.body).toHaveProperty('triggerTaskId');
      
      // 验证触发任务已创建
      const triggerTaskId = response.body.triggerTaskId;
      const triggerTask = await scheduler.getTask(triggerTaskId);
      expect(triggerTask).toBeTruthy();
      expect(triggerTask?.name).toContain('Trigger for Task to Trigger');
    });

    it('当任务不存在时应该返回404错误', async () => {
      const nonExistentId = 'non-existent-task-id';

      const response = await mockRequest(server, {
        method: 'POST',
        url: `/tasks/${nonExistentId}/trigger`
      });

      expect(response.status).toBe(404);
      expect(response.body).toEqual({ error: 'Task not found' });
    });

    it('应该正确处理触发暂停的任务', async () => {
      // 创建一个暂停的任务
      const taskData = generateTestTaskData({ name: 'Paused Task to Trigger', status: 'paused' });
      const taskId = await scheduler.addTask(taskData);

      // 尝试触发执行
      const response = await mockRequest(server, {
        method: 'POST',
        url: `/tasks/${taskId}/trigger`
      });

      // 应该成功，因为触发创建了一个新的一次性任务
      expect(response.status).toBe(200);
      expect(response.body).toHaveProperty('message', 'Task triggered successfully');
      expect(response.body).toHaveProperty('triggerTaskId');
    });
  });

  // 测试批量操作任务接口
  describe('POST /tasks/batch', () => {
    it('应该成功批量暂停任务', async () => {
      // 创建多个任务
      const task1 = generateTestTaskData({ name: 'Batch Task 1' });
      const task2 = generateTestTaskData({ name: 'Batch Task 2' });
      
      const taskId1 = await scheduler.addTask(task1);
      const taskId2 = await scheduler.addTask(task2);

      // 发送批量暂停请求
      const response = await mockRequest(server, {
        method: 'POST',
        url: '/tasks/batch',
        body: {
          action: 'pause',
          taskIds: [taskId1, taskId2]
        }
      });

      // 验证响应
      expect(response.status).toBe(200);
      expect(response.body.total).toBe(2);
      expect(response.body.success).toBe(2);
      expect(response.body.results).toHaveLength(2);
      
      // 验证每个任务都被暂停
      response.body.results.forEach((result: any) => {
        expect(result.success).toBe(true);
        expect(result.message).toBe('Task paused');
      });

      // 验证实际状态
      const updatedTask1 = await scheduler.getTask(taskId1);
      const updatedTask2 = await scheduler.getTask(taskId2);
      expect(updatedTask1?.status).toBe('paused');
      expect(updatedTask2?.status).toBe('paused');
    });

    it('应该成功批量恢复任务', async () => {
      // 创建多个暂停的任务
      const task1 = generateTestTaskData({ name: 'Batch Resume Task 1', status: 'paused' });
      const task2 = generateTestTaskData({ name: 'Batch Resume Task 2', status: 'paused' });
      
      const taskId1 = await scheduler.addTask(task1);
      const taskId2 = await scheduler.addTask(task2);

      // 发送批量恢复请求
      const response = await mockRequest(server, {
        method: 'POST',
        url: '/tasks/batch',
        body: {
          action: 'resume',
          taskIds: [taskId1, taskId2]
        }
      });

      // 验证响应
      expect(response.status).toBe(200);
      expect(response.body.total).toBe(2);
      expect(response.body.success).toBe(2);

      // 验证实际状态
      const updatedTask1 = await scheduler.getTask(taskId1);
      const updatedTask2 = await scheduler.getTask(taskId2);
      expect(updatedTask1?.status).toBe('active');
      expect(updatedTask2?.status).toBe('active');
    });

    it('应该成功批量删除任务', async () => {
      // 创建多个任务
      const task1 = generateTestTaskData({ name: 'Batch Delete Task 1' });
      const task2 = generateTestTaskData({ name: 'Batch Delete Task 2' });
      
      const taskId1 = await scheduler.addTask(task1);
      const taskId2 = await scheduler.addTask(task2);

      // 发送批量删除请求
      const response = await mockRequest(server, {
        method: 'POST',
        url: '/tasks/batch',
        body: {
          action: 'delete',
          taskIds: [taskId1, taskId2]
        }
      });

      // 验证响应
      expect(response.status).toBe(200);
      expect(response.body.total).toBe(2);
      expect(response.body.success).toBe(2);

      // 验证任务已删除
      const deletedTask1 = await scheduler.getTask(taskId1);
      const deletedTask2 = await scheduler.getTask(taskId2);
      expect(deletedTask1).toBeNull();
      expect(deletedTask2).toBeNull();
    });

    it('应该正确处理包含不存在任务的批量操作', async () => {
      // 创建一个任务
      const taskData = generateTestTaskData({ name: 'Existing Task' });
      const existingTaskId = await scheduler.addTask(taskData);
      
      // 添加一个不存在的任务ID
      const nonExistentId = 'non-existent-task-id';

      // 发送批量操作请求
      const response = await mockRequest(server, {
        method: 'POST',
        url: '/tasks/batch',
        body: {
          action: 'pause',
          taskIds: [existingTaskId, nonExistentId]
        }
      });

      // 验证响应
      expect(response.status).toBe(200);
      expect(response.body.total).toBe(2);
      expect(response.body.success).toBe(1);
      
      // 验证每个任务的结果
      const results = response.body.results;
      expect(results).toHaveLength(2);
      
      const existingTaskResult = results.find((r: any) => r.taskId === existingTaskId);
      const nonExistentTaskResult = results.find((r: any) => r.taskId === nonExistentId);
      
      expect(existingTaskResult.success).toBe(true);
      expect(nonExistentTaskResult.success).toBe(false);
      expect(nonExistentTaskResult.message).toBe('Task not found');
    });

    it('当提供无效的操作类型时应该返回适当的错误', async () => {
      // 创建一个任务
      const taskData = generateTestTaskData();
      const taskId = await scheduler.addTask(taskData);

      // 发送带有无效操作的请求
      const response = await mockRequest(server, {
        method: 'POST',
        url: '/tasks/batch',
        body: {
          // @ts-ignore - 故意使用无效的操作
          action: 'invalid_action',
          taskIds: [taskId]
        }
      });

      // 验证响应
      expect(response.status).toBe(200); // 应该成功处理请求
      expect(response.body.total).toBe(1);
      expect(response.body.success).toBe(0);
      expect(response.body.results[0].message).toBe('Unknown action');
    });

    it('当提供空的任务ID列表时应该返回空结果', async () => {
      // 发送带有空任务ID列表的请求
      const response = await mockRequest(server, {
        method: 'POST',
        url: '/tasks/batch',
        body: {
          action: 'pause',
          taskIds: []
        }
      });

      // 验证响应
      expect(response.status).toBe(200);
      expect(response.body.total).toBe(0);
      expect(response.body.success).toBe(0);
      expect(response.body.results).toHaveLength(0);
    });
  });

  // 测试错误处理和边界情况
  describe('错误处理和边界情况', () => {
    it('应该正确处理服务器内部错误', async () => {
      // 创建一个任务
      const taskData = generateTestTaskData();
      const taskId = await scheduler.addTask(taskData);

      // 模拟scheduler.getTask方法抛出错误
      const originalGetTask = scheduler.getTask;
      scheduler.getTask = async () => {
        throw new Error('Mocked internal error');
      };

      // 发送请求
      const response = await mockRequest(server, {
        method: 'GET',
        url: `/tasks/${taskId}`
      });

      // 验证响应
      expect(response.status).toBe(500);
      expect(response.body).toHaveProperty('error');

      // 恢复原始方法
      scheduler.getTask = originalGetTask;
    });

    it('应该正确处理JSON解析错误', async () => {
      // 发送无效的JSON数据
      const url = new URL('/tasks', 'http://localhost');
      const request = new Request(url, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json'
        },
        body: 'invalid-json-data'
      });

      const response = await server.handle(request);
      
      expect(response.status).toBe(400);
      // 注意：实际的错误消息可能会根据Elysia的实现有所不同
    });

    it('应该正确处理超大请求体', async () => {
      // 创建一个非常大的任务数据对象
      const largeTaskData = generateTestTaskData();
      // 添加一个非常大的参数
      largeTaskData.params = {
        largeParam: 'x'.repeat(100000) // 100KB的参数
      };

      // 发送请求
      const response = await mockRequest(server, {
        method: 'POST',
        url: '/tasks',
        body: largeTaskData
      });

      // 应该能处理大请求体
      expect(response.status).toBe(201);
      expectTaskResponseValid(response.body);
    });

    it('应该正确处理大量并发请求', async () => {
      // 准备10个并发请求
      const requests = [];
      for (let i = 0; i < 10; i++) {
        const taskData = generateTestTaskData({ name: `Concurrent Task ${i}` });
        requests.push(
          mockRequest(server, {
            method: 'POST',
            url: '/tasks',
            body: taskData
          })
        );
      }

      // 并发发送所有请求
      const responses = await Promise.all(requests);

      // 验证所有请求都成功
      responses.forEach((response, index) => {
        expect(response.status).toBe(201);
        expectTaskResponseValid(response.body);
        expect(response.body.name).toBe(`Concurrent Task ${index}`);
      });

      // 验证所有任务都被创建
      const allTasks = await scheduler.getAllTasks();
      expect(allTasks.length).toBe(10);
    });
  });
});