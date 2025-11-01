import type { Task } from '../src/core/interfaces';
import type { Elysia } from 'elysia';
import { MockTaskScheduler, MockClusterManager, MockLogger, MockTaskRepository, MockExecutionRepository } from './mocks';
import { expect } from 'bun:test';

// 模拟HTTP请求
interface HttpRequestOptions {
  method: 'GET' | 'POST' | 'PUT' | 'DELETE';
  url: string;
  body?: any;
  params?: Record<string, string>;
  headers?: Record<string, string>;
}

// 创建测试服务器
interface CreateTestServerOptions {
  scheduler?: MockTaskScheduler;
  clusterManager?: MockClusterManager;
  logger?: MockLogger;
  repository?: MockTaskRepository;
  executionRepository?: MockExecutionRepository;
}

// 封装HTTP请求结果
interface HttpResponse {
  status: number;
  body: any;
  headers?: Record<string, string>;
}

// 创建测试服务器实例
export async function createTestServer(options: CreateTestServerOptions = {}): Promise<{
  server: Elysia;
  scheduler: MockTaskScheduler;
  clusterManager: MockClusterManager;
  logger: MockLogger;
  repository: MockTaskRepository;
  executionRepository: MockExecutionRepository;
}> {
  const { createApiServer } = await import('../src/api/server');

  // 使用提供的实例或创建新的实例
  const repository = options.repository || new MockTaskRepository();
  const executionRepository = options.executionRepository || new MockExecutionRepository();
  const scheduler = options.scheduler || new MockTaskScheduler(repository);
  const clusterManager = options.clusterManager || new MockClusterManager();
  const logger = options.logger || new MockLogger();

  // 注册工作节点
  await clusterManager.registerWorker({
    id: 'test-worker',
    status: 'online',
    lastHeartbeat: Date.now(),
    load: 0,
    tasksRunning: 0,
    tasksQueued: 0
  });

  // 创建并返回服务器，传入executionRepository
  const server = createApiServer(scheduler, clusterManager, logger, executionRepository);

  return { server, scheduler, clusterManager, logger, repository, executionRepository };
}

// 模拟HTTP请求到测试服务器
export async function mockRequest(
  server: Elysia,
  options: HttpRequestOptions
): Promise<HttpResponse> {
  // 解析URL
  const url = new URL(options.url, 'http://localhost');
  
  // 添加URL参数
  if (options.params) {
    Object.entries(options.params).forEach(([key, value]) => {
      url.searchParams.append(key, value);
    });
  }
  
  // 构建请求对象
  const request = new Request(url.toString(), {
    method: options.method,
    headers: {
      'Content-Type': 'application/json',
      ...options.headers
    },
    body: options.body ? JSON.stringify(options.body) : undefined
  });
  
  // 发送请求并获取响应
  const response = await server.handle(request);
  
  // 解析响应体
  let body = null;
  // 对于204 No Content响应，直接返回null
  if (response.status === 204) {
    body = null;
  } else {
    const contentType = response.headers.get('Content-Type');
    if (contentType && contentType.includes('application/json')) {
      body = await response.json().catch(() => null);
    } else {
      body = await response.text().catch(() => null);
    }
  }
  
  // 转换headers为对象
  const headers: Record<string, string> = {};
  response.headers.forEach((value, key) => {
    headers[key] = value;
  });
  
  return {
    status: response.status,
    body,
    headers
  };
}

// 生成测试任务数据的辅助函数
export function generateTestTaskData(overrides: Partial<Omit<Task, 'id' | 'createdAt' | 'updatedAt' | 'executionCount' | 'nextRunAt'>> = {}): Omit<Task, 'id' | 'createdAt' | 'updatedAt' | 'executionCount' | 'nextRunAt'> {
  return {
    name: 'Test Task',
    url: 'http://example.com/test',
    type: 'once',
    params: { test: 'value' },
    timeout: 30000,
    retryCount: 3,
    retryInterval: 1000,
    status: 'active',
    ...overrides
  };
}

// 生成不同类型的测试任务
export function generateTaskByType(type: Task['type'], overrides: Partial<Omit<Task, 'id' | 'createdAt' | 'updatedAt' | 'executionCount' | 'nextRunAt'>> = {}): Omit<Task, 'id' | 'createdAt' | 'updatedAt' | 'executionCount' | 'nextRunAt'> {
  const baseTask = generateTestTaskData({ type, ...overrides });
  
  switch (type) {
    case 'once':
      return baseTask;
    case 'delayed':
      return { ...baseTask, delay: 5000 };
    case 'periodic':
      return { ...baseTask, interval: 60000 };
    case 'cron':
      return { ...baseTask, cronExpression: '* * * * *' };
    default:
      return baseTask;
  }
}

// 生成用于验证的期望响应
export function generateExpectedTaskResponse(task: Task): any {
  return {
    id: task.id,
    name: task.name,
    url: task.url,
    type: task.type,
    cronExpression: task.cronExpression,
    interval: task.interval,
    delay: task.delay,
    params: task.params,
    timeout: task.timeout,
    retryCount: task.retryCount,
    retryInterval: task.retryInterval,
    status: task.status,
    executionCount: task.executionCount,
    lastRunAt: task.lastRunAt ? new Date(task.lastRunAt).toISOString() : null,
    nextRunAt: task.nextRunAt ? new Date(task.nextRunAt).toISOString() : null,
    createdAt: new Date(task.createdAt).toISOString(),
    updatedAt: new Date(task.updatedAt).toISOString()
  };
}

// 等待指定的毫秒数
export function wait(ms: number): Promise<void> {
  return new Promise(resolve => setTimeout(resolve, ms));
}

// 清理测试数据
export async function cleanupTestData(
  repository?: MockTaskRepository,
  logger?: MockLogger,
  executionRepository?: MockExecutionRepository
): Promise<void> {
  if (repository) {
    // 清除所有任务
    const allTasks = await repository.getAllTasks();
    await repository.deleteTasks(allTasks.map(task => task.id));
  }

  if (executionRepository) {
    // 清除所有执行记录
    executionRepository.clear();
  }

  if (logger) {
    logger.clearLogs();
  }
}

// 断言辅助函数
export function expectResponse(
  response: HttpResponse,
  expectedStatus: number,
  expectedBody?: any
): void {
  expect(response.status).toBe(expectedStatus);
  
  if (expectedBody !== undefined) {
    expect(response.body).toEqual(expectedBody);
  }
}

// 断言任务响应格式正确
export function expectTaskResponseValid(taskResponse: any): void {
  expect(taskResponse).toHaveProperty('id');
  expect(taskResponse).toHaveProperty('name');
  expect(taskResponse).toHaveProperty('url');
  expect(taskResponse).toHaveProperty('type');
  expect(taskResponse).toHaveProperty('status');
  expect(taskResponse).toHaveProperty('createdAt');
  expect(taskResponse).toHaveProperty('updatedAt');
  
  // 验证时间格式是否为ISO字符串
  expect(() => new Date(taskResponse.createdAt)).not.toThrow();
  expect(() => new Date(taskResponse.updatedAt)).not.toThrow();
}

// 批量测试不同类型的任务
export async function runTaskTypeTests(
  server: Elysia,
  taskTypes: Task['type'][] = ['once', 'delayed', 'periodic', 'cron']
): Promise<void> {
  for (const type of taskTypes) {
    const taskData = generateTaskByType(type);
    
    // 创建任务
    const createResponse = await mockRequest(server, {
      method: 'POST',
      url: '/tasks',
      body: taskData
    });
    
    expect(createResponse.status).toBe(201);
    expectTaskResponseValid(createResponse.body);
    expect(createResponse.body.type).toBe(type);
    
    // 验证特定类型的字段
    if (type === 'delayed') {
      expect(createResponse.body.delay).toBe(taskData.delay);
    } else if (type === 'periodic') {
      expect(createResponse.body.interval).toBe(taskData.interval);
    } else if (type === 'cron') {
      expect(createResponse.body.cronExpression).toBe(taskData.cronExpression);
    }
  }
}