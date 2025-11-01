import { createTestServer, mockRequest, generateTestTaskData, cleanupTestData } from '../test_utils';
import type { TaskResult } from '../../src/core/interfaces';

// 执行日志API单元测试
describe('执行日志API测试', () => {
  let server: any;
  let scheduler: any;
  let repository: any;
  let logger: any;
  let executionRepository: any;

  // 在每个测试前创建新的测试服务器和清空数据
  beforeEach(async () => {
    const testServer = await createTestServer();
    server = testServer.server;
    scheduler = testServer.scheduler;
    repository = testServer.repository;
    logger = testServer.logger;
    executionRepository = testServer.executionRepository;
  });

  // 在每个测试后清理数据
  afterEach(async () => {
    await cleanupTestData(repository, logger, executionRepository);
  });

  // 测试获取所有执行日志接口
  describe('GET /executions', () => {
    it('应该返回所有执行日志的列表', async () => {
      // 创建测试任务
      const task = generateTestTaskData({ name: 'Test Task' });
      const taskId = await scheduler.addTask(task);

      // 创建模拟执行日志
      const execution1: TaskResult = {
        id: `${taskId}-${Date.now()}`,
        taskId,
        taskName: 'Test Task',
        startTime: Date.now() - 10000,
        endTime: Date.now() - 9000,
        status: 'success',
        output: '{"result":"success"}',
        error: null,
        executionTime: 1000,
        workerId: 'test-worker'
      };

      const execution2: TaskResult = {
        id: `${taskId}-${Date.now() + 1}`,
        taskId,
        taskName: 'Test Task',
        startTime: Date.now() - 8000,
        endTime: Date.now() - 7500,
        status: 'failed',
        output: '',
        error: 'Test error',
        executionTime: 500,
        workerId: 'test-worker'
      };

      if (executionRepository) {
        await executionRepository.saveExecution(execution1);
        await executionRepository.saveExecution(execution2);
      }

      // 发送请求
      const response = await mockRequest(server, {
        method: 'GET',
        url: '/executions'
      });

      // 验证响应
      expect(response.status).toBe(200);
      expect(response.body.success).toBe(true);
      expect(Array.isArray(response.body.data)).toBe(true);
      expect(response.body.total).toBeGreaterThanOrEqual(2);

      // 验证日志数据
      const executionIds = response.body.data.map((execution: any) => execution.id);
      expect(executionIds).toContain(execution1.id);
      expect(executionIds).toContain(execution2.id);
    });

    it('应该支持按任务ID过滤执行日志', async () => {
      // 创建测试任务
      const task1 = generateTestTaskData({ name: 'Task 1' });
      const task2 = generateTestTaskData({ name: 'Task 2' });
      const taskId1 = await scheduler.addTask(task1);
      const taskId2 = await scheduler.addTask(task2);

      // 创建模拟执行日志
      if (executionRepository) {
        // Task 1 的执行日志
        await executionRepository.saveExecution({
          id: `${taskId1}-${Date.now()}`,
          taskId: taskId1,
          taskName: 'Task 1',
          startTime: Date.now() - 10000,
          endTime: Date.now() - 9000,
          status: 'success',
          output: '{"result":"success"}',
          error: null,
          executionTime: 1000,
          workerId: 'test-worker'
        });

        // Task 2 的执行日志
        await executionRepository.saveExecution({
          id: `${taskId2}-${Date.now() + 1}`,
          taskId: taskId2,
          taskName: 'Task 2',
          startTime: Date.now() - 8000,
          endTime: Date.now() - 7500,
          status: 'success',
          output: '{"result":"success"}',
          error: null,
          executionTime: 500,
          workerId: 'test-worker'
        });
      }

      // 过滤Task 1的执行日志
      const task1Response = await mockRequest(server, {
        method: 'GET',
        url: '/executions',
        params: { taskId: taskId1 }
      });

      expect(task1Response.status).toBe(200);
      expect(task1Response.body.success).toBe(true);
      expect(task1Response.body.data).toHaveLength(1);
      expect(task1Response.body.data[0].taskId).toBe(taskId1);

      // 过滤Task 2的执行日志
      const task2Response = await mockRequest(server, {
        method: 'GET',
        url: '/executions',
        params: { taskId: taskId2 }
      });

      expect(task2Response.status).toBe(200);
      expect(task2Response.body.success).toBe(true);
      expect(task2Response.body.data).toHaveLength(1);
      expect(task2Response.body.data[0].taskId).toBe(taskId2);
    });

    it('应该支持分页功能', async () => {
      // 创建测试任务
      const task = generateTestTaskData({ name: 'Pagination Task' });
      const taskId = await scheduler.addTask(task);

      // 创建多个模拟执行日志
      if (executionRepository) {
        for (let i = 0; i < 10; i++) {
          await executionRepository.saveExecution({
            id: `${taskId}-${Date.now() + i}`,
            taskId,
            taskName: 'Pagination Task',
            startTime: Date.now() - (i + 1) * 1000,
            endTime: Date.now() - i * 1000,
            status: 'success',
            output: `{"page":${i}}`,
            error: null,
            executionTime: 1000,
            workerId: 'test-worker'
          });
        }
      }

      // 测试分页参数
      const page1Response = await mockRequest(server, {
        method: 'GET',
        url: '/executions',
        params: { limit: 5, offset: 0 }
      });

      expect(page1Response.status).toBe(200);
      expect(page1Response.body.success).toBe(true);
      expect(page1Response.body.data).toHaveLength(5);
      expect(page1Response.body.limit).toBe(5);
      expect(page1Response.body.offset).toBe(0);

      const page2Response = await mockRequest(server, {
        method: 'GET',
        url: '/executions',
        params: { limit: 5, offset: 5 }
      });

      expect(page2Response.status).toBe(200);
      expect(page2Response.body.success).toBe(true);
      expect(page2Response.body.data).toHaveLength(5);
      expect(page2Response.body.limit).toBe(5);
      expect(page2Response.body.offset).toBe(5);
    });

    it('当没有执行日志时应该返回空列表', async () => {
      // 发送请求
      const response = await mockRequest(server, {
        method: 'GET',
        url: '/executions'
      });

      expect(response.status).toBe(200);
      expect(response.body.success).toBe(true);
      expect(Array.isArray(response.body.data)).toBe(true);
      expect(response.body.data).toHaveLength(0);
      expect(response.body.total).toBe(0);
    });
  });

  // 测试获取单条执行日志详情接口
  describe('GET /executions/:id', () => {
    it('应该返回指定ID的执行日志详情', async () => {
      // 创建测试任务
      const task = generateTestTaskData({ name: 'Detail Task' });
      const taskId = await scheduler.addTask(task);

      // 创建模拟执行日志
      const execution: TaskResult = {
        id: `${taskId}-${Date.now()}`,
        taskId,
        taskName: 'Detail Task',
        startTime: Date.now() - 10000,
        endTime: Date.now() - 9000,
        status: 'success',
        output: '{"result":"success"}',
        error: null,
        executionTime: 1000,
        workerId: 'test-worker'
      };

      if (executionRepository) {
        await executionRepository.saveExecution(execution);
      }

      // 发送请求
      const response = await mockRequest(server, {
        method: 'GET',
        url: `/executions/${execution.id}`
      });

      // 验证响应
      expect(response.status).toBe(200);
      expect(response.body.success).toBe(true);
      expect(response.body.data).toEqual(execution);
    });

    it('当执行日志不存在时应该返回404', async () => {
      // 发送请求获取不存在的执行日志
      const response = await mockRequest(server, {
        method: 'GET',
        url: '/executions/non-existent-id'
      });

      expect(response.status).toBe(404);
      expect(response.body.success).toBe(false);
      expect(response.body.error).toContain('not found');
    });
  });

  // 测试获取最新执行日志接口
  describe('GET /executions/latest', () => {
    it('应该返回最新的执行日志列表', async () => {
      // 创建测试任务
      const task = generateTestTaskData({ name: 'Latest Task' });
      const taskId = await scheduler.addTask(task);

      // 创建多个模拟执行日志
      if (executionRepository) {
        for (let i = 0; i < 3; i++) {
          await executionRepository.saveExecution({
            id: `${taskId}-${Date.now() + i}`,
            taskId,
            taskName: 'Latest Task',
            startTime: Date.now() - (i + 1) * 10000,
            endTime: Date.now() - (i * 10000 + 1000),
            status: 'success',
            output: `{"execution":${i}}`,
            error: null,
            executionTime: 1000,
            workerId: 'test-worker'
          });
        }
      }

      // 发送请求
      const response = await mockRequest(server, {
        method: 'GET',
        url: '/executions/latest',
        params: { limit: 2 }
      });

      // 验证响应
      expect(response.status).toBe(200);
      expect(response.body.success).toBe(true);
      expect(Array.isArray(response.body.data)).toBe(true);
      expect(response.body.data).toHaveLength(2);

      // 验证最新的执行日志在最前面
      const firstExecutionTime = response.body.data[0].startTime;
      const secondExecutionTime = response.body.data[1].startTime;
      expect(firstExecutionTime).toBeGreaterThan(secondExecutionTime);
    });

    it('当没有执行日志时应该返回空列表', async () => {
      // 发送请求
      const response = await mockRequest(server, {
        method: 'GET',
        url: '/executions/latest'
      });

      expect(response.status).toBe(200);
      expect(response.body.success).toBe(true);
      expect(Array.isArray(response.body.data)).toBe(true);
      expect(response.body.data).toHaveLength(0);
    });
  });
});