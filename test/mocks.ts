import type { TaskRepository } from '../src/persistence/task_repository';
import type { ExecutionRepository } from '../src/persistence/execution_repository';
import type { Task, TaskScheduler, WorkerNode, ClusterManager, Logger, TaskResult } from '../src/core/interfaces';
import { v4 as uuidv4 } from 'uuid';
import { generateTestTaskData } from './test_utils';
import { mock } from 'bun:test';

// 重新导出测试工具函数
export { generateTestTaskData };

// Mock ExecutionRepository实现
export class MockExecutionRepository implements ExecutionRepository {
  private executions: Map<string, TaskResult> = new Map();

  async saveExecution(execution: TaskResult): Promise<void> {
    this.executions.set(execution.id, execution);
  }

  async getExecutions(taskId?: string, limit: number = 100, offset: number = 0): Promise<TaskResult[]> {
    let executions = Array.from(this.executions.values());

    // 如果指定了任务ID，筛选特定任务的执行结果
    if (taskId) {
      executions = executions.filter(execution => execution.taskId === taskId);
    }

    // 按开始时间倒序排序（最新的在前）
    executions.sort((a, b) => b.startTime - a.startTime);

    // 应用分页
    return executions.slice(offset, offset + limit);
  }

  async getExecutionById(executionId: string): Promise<TaskResult | null> {
    return this.executions.get(executionId) || null;
  }

  async getLatestExecutions(limit: number = 50): Promise<TaskResult[]> {
    let executions = Array.from(this.executions.values());
    // 按开始时间倒序排序（最新的在前）
    executions.sort((a, b) => b.startTime - a.startTime);
    // 返回最新的几条记录
    return executions.slice(0, limit);
  }

  async deleteExecutionsByTaskId(taskId: string): Promise<void> {
    const keysToDelete: string[] = [];

    for (const [key, execution] of this.executions.entries()) {
      if (execution.taskId === taskId) {
        keysToDelete.push(key);
      }
    }

    for (const key of keysToDelete) {
      this.executions.delete(key);
    }
  }

  // 清空所有执行记录（测试用）
  clear(): void {
    this.executions.clear();
  }
}

// Mock TaskRepository实现
export class MockTaskRepository implements TaskRepository {
  private tasks: Map<string, Task> = new Map();

  async addTask(taskData: Omit<Task, 'id' | 'createdAt' | 'updatedAt' | 'executionCount' | 'nextRunAt'>): Promise<string> {
    const now = Date.now();
    const task: Task = {
      id: uuidv4(),
      ...taskData,
      createdAt: now,
      updatedAt: now,
      nextRunAt: now,
      executionCount: 0,
      status: taskData.status || 'active'
    };
    
    this.tasks.set(task.id, task);
    return task.id;
  }

  async saveTask(task: Task): Promise<void> {
    this.tasks.set(task.id, task);
  }

  async getTaskById(taskId: string): Promise<Task | null> {
    return this.tasks.get(taskId) || null;
  }

  async getTask(taskId: string): Promise<Task | null> {
    return this.tasks.get(taskId) || null;
  }

  async getAllTasks(status?: 'active' | 'paused'): Promise<Task[]> {
    const tasks = Array.from(this.tasks.values());
    if (status) {
      return tasks.filter(task => task.status === status);
    }
    return tasks;
  }

  async updateTask(task: Task): Promise<void> {
    if (this.tasks.has(task.id)) {
      this.tasks.set(task.id, task);
    }
  }

  async deleteTask(taskId: string): Promise<void> {
    this.tasks.delete(taskId);
  }

  async saveTasks(tasks: Task[]): Promise<void> {
    for (const task of tasks) {
      await this.saveTask(task);
    }
  }

  async deleteTasks(taskIds: string[]): Promise<void> {
    for (const taskId of taskIds) {
      await this.deleteTask(taskId);
    }
  }

  async getTasksByStatus(status: 'active' | 'paused'): Promise<Task[]> {
    return Array.from(this.tasks.values()).filter(task => task.status === status);
  }

  async getTasksByNextRunAt(beforeTime: number): Promise<Task[]> {
    return Array.from(this.tasks.values()).filter(task => task.nextRunAt <= beforeTime);
  }

  async countTasks(): Promise<number> {
    return this.tasks.size;
  }

  async countTasksByStatus(status: 'active' | 'paused'): Promise<number> {
    const tasks = await this.getTasksByStatus(status);
    return tasks.length;
  }

  // 清空所有任务（测试用）
  clear(): void {
    this.tasks.clear();
  }
}

// Mock TaskScheduler实现
export class MockTaskScheduler implements TaskScheduler {
  private repository: MockTaskRepository;
  
  constructor(repository?: MockTaskRepository) {
    this.repository = repository || new MockTaskRepository();
  }

  async addTask(taskData: Omit<Task, 'id' | 'createdAt' | 'updatedAt' | 'executionCount' | 'nextRunAt'>): Promise<string> {
    const now = Date.now();
    const task: Task = {
      id: uuidv4(),
      ...taskData,
      createdAt: now,
      updatedAt: now,
      nextRunAt: now,
      executionCount: 0,
      status: taskData.status || 'active'
    };
    
    await this.repository.saveTask(task);
    return task.id;
  }

  async updateTask(taskId: string, taskData: Partial<Task>): Promise<boolean> {
    const task = await this.repository.getTaskById(taskId);
    if (!task) return false;
    
    const updatedTask = {
      ...task,
      ...taskData,
      updatedAt: Date.now()
    };
    
    await this.repository.updateTask(updatedTask);
    return true;
  }

  async deleteTask(taskId: string): Promise<boolean> {
    const task = await this.repository.getTaskById(taskId);
    if (!task) return false;
    
    await this.repository.deleteTask(taskId);
    return true;
  }

  async getTask(taskId: string): Promise<Task | null> {
    return this.repository.getTaskById(taskId);
  }

  async getAllTasks(status?: 'active' | 'paused'): Promise<Task[]> {
    return this.repository.getAllTasks(status);
  }

  async pauseTask(taskId: string): Promise<boolean> {
    return this.updateTask(taskId, { status: 'paused' });
  }

  async resumeTask(taskId: string): Promise<boolean> {
    return this.updateTask(taskId, { status: 'active' });
  }

  async start(): Promise<void> {
    // 模拟启动
  }

  async stop(): Promise<void> {
    // 模拟停止
  }
}

// Mock ClusterManager实现
export class MockClusterManager implements ClusterManager {
  private workers: Map<string, WorkerNode> = new Map();
  private leaderNodeId: string | null = null;
  
  // 将方法设置为spy函数，以便测试可以验证它们是否被调用
  registerWorker = mock(async (worker: WorkerNode): Promise<void> => {
    this.workers.set(worker.id, worker);
    if (!this.leaderNodeId) {
      this.leaderNodeId = worker.id;
    }
  });
  
  unregisterWorker = mock(async (workerId: string): Promise<void> => {
    this.workers.delete(workerId);
    if (this.leaderNodeId === workerId) {
      const firstWorker = Array.from(this.workers.values())[0];
      this.leaderNodeId = firstWorker?.id || null;
    }
  });
  
  updateWorkerStatus = mock(async (workerId: string, status: Partial<WorkerNode>): Promise<void> => {
    const worker = this.workers.get(workerId);
    if (worker) {
      this.workers.set(workerId, { ...worker, ...status });
    }
  });
  
  getWorkers = mock(async (): Promise<WorkerNode[]> => {
    return Array.from(this.workers.values());
  });
  
  getAvailableWorkers = mock(async (): Promise<WorkerNode[]> => {
    return Array.from(this.workers.values()).filter(worker => worker.status === 'online');
  });
  
  assignTask = mock(async (taskId: string): Promise<string | null> => {
    const availableWorkers = await this.getAvailableWorkers();
    if (availableWorkers.length === 0) return null;
    
    // 简单的负载均衡
    return availableWorkers.reduce((prev, curr) => 
      prev.load < curr.load ? prev : curr
    ).id;
  });
  
  sendHeartbeat = mock(async (): Promise<void> => {
    // 模拟发送心跳
  });
  
  // 额外的方法用于测试
  isLeader(): boolean {
    return true; // 模拟始终是领导者
  }
  
  getLeaderNodeId(): string | null {
    return this.leaderNodeId;
  }
  
  async getClusterStats(): Promise<any> {
    const availableWorkers = await this.getAvailableWorkers();
    return {
      totalNodes: this.workers.size,
      onlineNodes: availableWorkers.length,
      totalTasks: 0,
      activeTasks: 0
    };
  }
  
  async getAllWorkers(): Promise<any[]> {
    return Array.from(this.workers.values()).map(worker => ({
      ...worker,
      lastHeartbeat: new Date(worker.lastHeartbeat).toISOString()
    }));
  }
}

// Mock Logger实现
export class MockLogger implements Logger {
  private logs: Array<{ level: string; message: string; metadata?: Record<string, any> }> = [];
  
  log(level: string, message: string, metadata?: Record<string, any>): void {
    this.logs.push({ level, message, metadata });
  }
  
  // 用于测试的辅助方法
  getLogs(): typeof this.logs {
    return this.logs;
  }
  
  clearLogs(): void {
    this.logs = [];
  }
  
  destroy(): void {
    // 模拟销毁
  }
  
  setLevel(level: string): void {
    // 模拟设置日志级别
  }
}

// Mock DistributedLock实现
export class MockDistributedLock {
  private locks: Map<string, { owner: string; expiry: number }> = new Map();
  
  acquire = mock(async (key: string, ttl: number = 30000): Promise<string | null> => {
    // 检查锁是否已存在且未过期
    const existing = this.locks.get(key);
    const now = Date.now();
    
    if (existing && existing.expiry > now) {
      return null; // 锁已被占用
    }
    
    // 创建新锁
    const lockId = `lock-${Date.now()}-${Math.random()}`;
    this.locks.set(key, {
      owner: lockId,
      expiry: now + ttl
    });
    
    return lockId;
  });
  
  release = mock(async (key: string, lockId: string): Promise<boolean> => {
    const lock = this.locks.get(key);
    if (!lock) {
      return false; // 锁不存在
    }
    
    if (lock.owner !== lockId) {
      return false; // 不是锁的持有者
    }
    
    this.locks.delete(key);
    return true;
  });
  
  extend = mock(async (key: string, lockId: string, ttl: number = 30000): Promise<boolean> => {
    const lock = this.locks.get(key);
    if (!lock) {
      return false; // 锁不存在
    }
    
    if (lock.owner !== lockId) {
      return false; // 不是锁的持有者
    }
    
    lock.expiry = Date.now() + ttl;
    return true;
  });
  
  // 清理所有锁（测试用）
  clear(): void {
    this.locks.clear();
  }
}

// Mock HTTP请求响应
export interface MockResponse {
  status: number;
  body: any;
  headers?: Record<string, string>;
}



// 保留原有函数名称以兼容现有代码
export function generateTestTask(overrides: Partial<Task> = {}): Omit<Task, 'id' | 'createdAt' | 'updatedAt' | 'executionCount' | 'nextRunAt'> {
  return generateTestTaskData(overrides);
}