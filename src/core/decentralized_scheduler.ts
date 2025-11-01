import type { TaskScheduler, Task, WorkerNode, ClusterManager, Logger, TaskResult } from './interfaces';
import type { TaskRepository } from '../persistence/task_repository';
import type { ExecutionRepository } from '../persistence/execution_repository';
import type { DistributedLock } from '../common/distributed_lock';
import { getNextCronExecutionTime, isValidCronExpression } from '../common/cron_parser';
import { v4 as uuidv4 } from 'uuid';

// 去中心化调度器实现
export class DecentralizedTaskScheduler implements TaskScheduler {
  private repository: TaskRepository;
  private lock: DistributedLock;
  private logger: Logger;
  private clusterManager: ClusterManager;
  private executionRepository?: ExecutionRepository;
  private tasks: Map<string, Task> = new Map();
  private isRunning = false;
  private scanInterval: NodeJS.Timeout | null = null;
  private heartbeatInterval: NodeJS.Timeout | null = null;
  private workerId: string = `worker-${uuidv4().substring(0, 8)}`;
  private maxConcurrentTasks = 1000;
  private runningTasks: Set<string> = new Set();
  private queuedTasks: string[] = [];

  constructor(
    repository: TaskRepository,
    lock: DistributedLock,
    logger: Logger,
    clusterManager: ClusterManager,
    executionRepository?: ExecutionRepository
  ) {
    this.repository = repository;
    this.lock = lock;
    this.logger = logger;
    this.clusterManager = clusterManager;
    this.executionRepository = executionRepository;
  }

  async start(): Promise<void> {
    if (this.isRunning) {
      return;
    }

    this.isRunning = true;
    
    // 加载所有任务
    await this.loadTasks();
    
    // 注册为工作节点
    await this.clusterManager.registerWorker({
      id: this.workerId,
      status: 'online',
      lastHeartbeat: Date.now(),
      load: 0,
      tasksRunning: 0,
      tasksQueued: 0
    });
    
    // 启动任务扫描
    this.scanInterval = setInterval(() => this.scanTasks(), 10); // 10ms扫描一次，确保延迟低于10ms
    
    // 启动心跳
    this.heartbeatInterval = setInterval(() => this.sendHeartbeat(), 5000); // 每5秒发送一次心跳
    
    this.logger.log('info', 'Decentralized task scheduler started', { workerId: this.workerId });
  }

  async stop(): Promise<void> {
    if (!this.isRunning) {
      return;
    }

    this.isRunning = false;
    
    // 清理定时器
    if (this.scanInterval) {
      clearInterval(this.scanInterval);
      this.scanInterval = null;
    }
    
    if (this.heartbeatInterval) {
      clearInterval(this.heartbeatInterval);
      this.heartbeatInterval = null;
    }
    
    // 取消注册工作节点
    await this.clusterManager.unregisterWorker(this.workerId);
    
    this.logger.log('info', 'Decentralized task scheduler stopped', { workerId: this.workerId });
  }

  private async loadTasks(): Promise<void> {
    try {
      const tasks = await this.repository.getAllTasks('active');
      for (const task of tasks) {
        this.tasks.set(task.id, task);
      }
      this.logger.log('info', `Loaded ${tasks.length} active tasks`);
    } catch (err) {
      this.logger.log('error', 'Failed to load tasks', { error: err instanceof Error ? err.message : String(err) });
      throw err;
    }
  }

  private async sendHeartbeat(): Promise<void> {
    try {
      await this.clusterManager.updateWorkerStatus(this.workerId, {
        lastHeartbeat: Date.now(),
        status: 'online',
        load: this.calculateLoad(),
        tasksRunning: this.runningTasks.size,
        tasksQueued: this.queuedTasks.length
      });
    } catch (err) {
      this.logger.log('error', 'Failed to send heartbeat', { error: err instanceof Error ? err.message : String(err) });
    }
  }

  private calculateLoad(): number {
    const totalCapacity = this.maxConcurrentTasks;
    const currentLoad = this.runningTasks.size + this.queuedTasks.length;
    return Math.min(100, Math.floor((currentLoad / totalCapacity) * 100));
  }

  private async scanTasks(): Promise<void> {
    if (!this.isRunning) {
      return;
    }

    try {
      const now = Date.now();
      // 查找需要执行的任务
      const dueTasks = Array.from(this.tasks.values())
        .filter(task => task.nextRunAt <= now && task.status === 'active')
        .slice(0, this.maxConcurrentTasks - this.runningTasks.size); // 只获取能执行的数量

      // 尝试执行任务
      for (const task of dueTasks) {
        if (this.runningTasks.size >= this.maxConcurrentTasks) {
          break;
        }

        // 使用分布式锁确保任务只在一个节点上执行
        const lockId = await this.lock.acquire(`task:${task.id}`, 30000);
        if (lockId) {
          try {
            // 再次检查任务状态（双重检查锁定模式）
            const latestTask = await this.repository.getTaskById(task.id);
            if (!latestTask || latestTask.status !== 'active' || latestTask.nextRunAt > now) {
              await this.lock.release(lockId);
              continue;
            }

            // 执行任务
            await this.executeTask(latestTask, lockId);
          } catch (err) {
            this.logger.log('error', 'Failed to prepare task execution', { 
              taskId: task.id, 
              error: err instanceof Error ? err.message : String(err) 
            });
            await this.lock.release(lockId).catch(releaseErr => {
              this.logger.log('error', 'Failed to release lock after error', { 
                taskId: task.id, 
                error: releaseErr instanceof Error ? releaseErr.message : String(releaseErr) 
              });
            });
          }
        }
      }
    } catch (err) {
      this.logger.log('error', 'Failed to scan tasks', { error: err instanceof Error ? err.message : String(err) });
    }
  }

  private async executeTask(task: Task, lockId?: string): Promise<TaskResult> {
    // 检查是否可以执行更多任务
    if (this.runningTasks.size >= this.maxConcurrentTasks) {
      this.queuedTasks.push(task.id);
      // 返回一个表示任务已排队的结果
      return {
        taskId: task.id,
        taskName: task.name, // 添加任务名称
        success: false,
        startTime: Date.now(),
        endTime: Date.now(),
        duration: 0,
        error: 'Task queued due to concurrency limit',
        workerId: this.workerId
      };
    }

    this.runningTasks.add(task.id);
    let retryCount = 0;
    let finalResult: TaskResult;

    const execute = async (): Promise<TaskResult> => {
      const startTime = Date.now();
      let success = false;
      let error: string | undefined;
      let response: string | undefined;

      try {
        // 构建请求URL
        let url = task.url;
        if (task.params) {
          const params = new URLSearchParams(task.params);
          url += (url.includes('?') ? '&' : '?') + params.toString();
        }

        // 使用 Bun 内置 fetch API 发送HTTP GET请求
        const timeout = task.timeout || 30000; // 默认30秒超时
        const controller = new AbortController();
        const timeoutId = setTimeout(() => controller.abort(), timeout);

        try {
          const res = await fetch(url, {
            method: 'GET',
            signal: controller.signal
          });

          clearTimeout(timeoutId);
          const body = await res.text();

          if (res.ok) {
            success = true;
            response = body;
          } else {
            success = false;
            error = `HTTP error: ${res.status} ${res.statusText}`;
          }
        } finally {
          clearTimeout(timeoutId);
        }
      } catch (err) {
        success = false;
        if (err instanceof Error) {
          error = err.name === 'AbortError' ? 'Request timeout' : err.message;
        } else {
          error = String(err);
        }
      }

      const endTime = Date.now();
      return {
        taskId: task.id,
        taskName: task.name, // 添加任务名称
        success,
        startTime,
        endTime,
        duration: endTime - startTime,
        error,
        response,
        workerId: this.workerId
      };
    };

    try {
      // 执行任务并处理重试
      let result: TaskResult;
      do {
        result = await execute();
        
        if (!result.success && task.retryCount && retryCount < task.retryCount) {
          retryCount++;
          this.logger.log('warn', 'Task failed, retrying', {
            taskId: task.id,
            attempt: retryCount,
            maxAttempts: task.retryCount,
            error: result.error
          });
          // 等待重试间隔
          await new Promise(resolve => setTimeout(resolve, task.retryInterval || 1000));
        } else {
          break;
        }
      } while (true);
      
      finalResult = result;

      // 记录任务执行结果
      this.logger.log(result.success ? 'info' : 'error', 'Task executed', {
        taskId: task.id,
        success: result.success,
        duration: result.duration,
        error: result.error,
        attempts: retryCount + 1
      });

      // 更新任务信息
      task.lastRunAt = result.startTime;
      task.executionCount++;

      // 计算下一次执行时间
      if (task.type === 'once') {
        task.status = 'paused'; // 单次任务执行后暂停
      } else if (task.type === 'delayed') {
        // 延迟任务只执行一次
        task.status = 'paused';
      } else if (task.type === 'periodic' && task.interval) {
        task.nextRunAt = Date.now() + task.interval;
      } else if (task.type === 'cron' && task.cronExpression) {
        task.nextRunAt = getNextCronExecutionTime(task.cronExpression, Date.now());
      }

      task.updatedAt = Date.now();
      
      // 保存任务更新
      await this.repository.updateTask(task);

      // 保存执行结果到执行日志
      if (this.executionRepository) {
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
        await this.executionRepository.saveExecution(taskResult);
      }
    } catch (err) {
      this.logger.log('error', 'Failed to execute task', {
        taskId: task.id,
        error: err instanceof Error ? err.message : String(err)
      });
      
      // 创建一个错误结果
      finalResult = {
        taskId: task.id,
        taskName: task.name, // 添加任务名称
        success: false,
        startTime: Date.now(),
        endTime: Date.now(),
        duration: 0,
        error: err instanceof Error ? err.message : String(err),
        workerId: this.workerId
      };
    } finally {
      // 释放锁（如果提供了锁ID）
      if (lockId) {
        await this.lock.release(lockId).catch(releaseErr => {
          this.logger.log('error', 'Failed to release lock after task execution', {
            taskId: task.id,
            error: releaseErr instanceof Error ? releaseErr.message : String(releaseErr)
          });
        });
      }

      // 从运行中任务集合中移除
      this.runningTasks.delete(task.id);

      // 处理队列中的任务
      if (this.queuedTasks.length > 0) {
        const nextTaskId = this.queuedTasks.shift();
        if (nextTaskId) {
          const nextTask = await this.repository.getTaskById(nextTaskId);
          if (nextTask) {
            // 不等待执行结果，避免死锁
            this.executeTask(nextTask).catch(err => {
              this.logger.log('error', 'Failed to execute queued task', {
                taskId: nextTaskId,
                error: err instanceof Error ? err.message : String(err)
              });
            });
          }
        }
      }
    }
    
    return finalResult;
  }

  private async updateWorkerStatus(): Promise<void> {
    try {
      await this.clusterManager.updateWorkerStatus(this.workerId, {
        load: this.calculateLoad(),
        tasksRunning: this.runningTasks.size,
        tasksQueued: this.queuedTasks.length
      });
    } catch (err) {
      this.logger.log('warn', 'Failed to update worker status', { error: err instanceof Error ? err.message : String(err) });
    }
  }

  async addTask(taskData: Omit<Task, 'id' | 'createdAt' | 'updatedAt' | 'executionCount' | 'nextRunAt'>): Promise<string> {
    // 验证任务数据
    if (!taskData.name || !taskData.url) {
      throw new Error('Task name and URL are required');
    }

    // 验证任务类型
    if (!['once', 'delayed', 'periodic', 'cron'].includes(taskData.type)) {
      throw new Error('Unsupported task type');
    }

    // 验证cron表达式
    if (taskData.type === 'cron' && taskData.cronExpression) {
      if (!isValidCronExpression(taskData.cronExpression)) {
        throw new Error('Invalid cron expression');
      }
    }

    // 验证间隔时间
    if (taskData.type === 'periodic' && (!taskData.interval || taskData.interval <= 0)) {
      throw new Error('Interval must be greater than 0 for periodic tasks');
    }

    // 验证延迟时间
    if (taskData.type === 'delayed' && (!taskData.delay || taskData.delay < 0)) {
      throw new Error('Delay must be non-negative for delayed tasks');
    }

    // 创建新任务
    const now = Date.now();
    let nextRunAt: number;

    switch (taskData.type) {
      case 'once':
        nextRunAt = now;
        break;
      case 'delayed':
        nextRunAt = now + (taskData.delay || 0);
        break;
      case 'periodic':
        nextRunAt = now;
        break;
      case 'cron':
        nextRunAt = getNextCronExecutionTime(taskData.cronExpression || '* * * * *');
        break;
      default:
        nextRunAt = now;
    }

    const task: Task = {
      id: uuidv4(),
      ...taskData,
      createdAt: now,
      updatedAt: now,
      nextRunAt,
      executionCount: 0,
      status: 'active' // 默认激活状态
    };

    // 保存任务
    await this.repository.saveTask(task);
    this.tasks.set(task.id, task);

    this.logger.log('info', 'Task added', { taskId: task.id, taskName: task.name });
    return task.id;
  }

  async updateTask(taskId: string, taskData: Partial<Task>): Promise<boolean> {
    try {
      // 获取现有任务
      const task = await this.repository.getTaskById(taskId);
      
      // 检查任务是否存在
      if (!task) {
        return false;
      }
      
      // 验证更新的数据
      if (taskData.type === 'cron' && taskData.cronExpression) {
        if (!isValidCronExpression(taskData.cronExpression)) {
          throw new Error('Invalid cron expression');
        }
      }
      
      // 验证参数格式
      if (taskData.params !== undefined && taskData.params !== null && typeof taskData.params !== 'object') {
        throw new Error('Params must be an object');
      }

      // 合并更新数据
      const updatedTask = {
        ...task,
        ...taskData,
        updatedAt: Date.now()
      };

      // 重新计算下次执行时间（如果需要）
      if (taskData.type || taskData.cronExpression || taskData.interval || taskData.delay) {
        let nextRunAt: number;
        const now = Date.now();

        switch (updatedTask.type) {
          case 'once':
            nextRunAt = now;
            break;
          case 'delayed':
            nextRunAt = now + (updatedTask.delay || 0);
            break;
          case 'periodic':
            nextRunAt = now;
            break;
          case 'cron':
            nextRunAt = getNextCronExecutionTime(updatedTask.cronExpression || '* * * * *');
            break;
          default:
            nextRunAt = now;
        }

        updatedTask.nextRunAt = nextRunAt;
      }

      // 保存更新后的任务
      await this.repository.updateTask(updatedTask);
      this.tasks.set(taskId, updatedTask);

      this.logger.log('info', 'Task updated', { taskId: taskId });
      return true;
    } catch (error) {
      if (error instanceof Error && error.message === 'Task not found') {
        return false;
      }
      throw error;
    }
  }

  async deleteTask(taskId: string): Promise<boolean> {
    try {
      // 检查任务是否存在
      const task = await this.repository.getTaskById(taskId);
      if (!task) {
        return false;
      }

      // 删除任务
      await this.repository.deleteTask(taskId);
      this.tasks.delete(taskId);

      // 从队列中移除
      const queueIndex = this.queuedTasks.indexOf(taskId);
      if (queueIndex !== -1) {
        this.queuedTasks.splice(queueIndex, 1);
      }

      this.logger.log('info', 'Task deleted', { taskId: taskId });
      return true;
    } catch (error) {
      if (error instanceof Error && error.message === 'Task not found') {
        return false;
      }
      throw error;
    }
  }

  async getTask(taskId: string): Promise<Task | null> {
    try {
      return await this.repository.getTaskById(taskId);
    } catch (error) {
      if (error instanceof Error && error.message === 'Task not found') {
        return null;
      }
      throw error;
    }
  }

  async getAllTasks(status?: 'active' | 'paused'): Promise<Task[]> {
    return this.repository.getAllTasks(status);
  }

  async pauseTask(taskId: string): Promise<boolean> {
    const task = await this.repository.getTaskById(taskId);
    if (!task) {
      throw new Error('Task not found');
    }
    
    return await this.updateTask(taskId, { status: 'paused' });
  }

  async resumeTask(taskId: string): Promise<boolean> {
    const task = await this.repository.getTaskById(taskId);
    if (!task) {
      throw new Error('Task not found');
    }

    // 重新计算下次执行时间
    let nextRunAt: number;
    const now = Date.now();

    switch (task.type) {
      case 'once':
        nextRunAt = now;
        break;
      case 'delayed':
        nextRunAt = now + (task.delay || 0);
        break;
      case 'periodic':
        nextRunAt = now;
        break;
      case 'cron':
        nextRunAt = getNextCronExecutionTime(task.cronExpression || '* * * * *');
        break;
      default:
        nextRunAt = now;
    }

    return this.updateTask(taskId, { status: 'active', nextRunAt });
  }

  // 设置最大并发任务数
  setMaxConcurrentTasks(max: number): void {
    this.maxConcurrentTasks = max;
    this.logger.log('info', 'Max concurrent tasks updated', { maxConcurrentTasks: max });
  }

  // 获取当前运行状态
  getStatus(): {
    running: boolean;
    workerId: string;
    taskCount: number;
    runningTasks: number;
    queuedTasks: number;
    load: number;
    currentLoad: number;
    activeWorkers: number;
    maxConcurrentTasks: number;
  } {
    const currentLoad = this.calculateLoad();
    return {
      running: this.isRunning,
      workerId: this.workerId,
      taskCount: this.tasks.size,
      runningTasks: this.runningTasks.size,
      queuedTasks: this.queuedTasks.length,
      load: currentLoad,
      currentLoad, // 添加currentLoad属性，与load相同
      activeWorkers: 1, // 当前节点只有一个工作节点
      maxConcurrentTasks: this.maxConcurrentTasks
    };
  }
}

export async function createDecentralizedScheduler(
  repository: TaskRepository,
  lock: DistributedLock,
  logger: Logger,
  clusterManager: ClusterManager,
  executionRepository?: ExecutionRepository
): Promise<TaskScheduler> {
  const defaultLogger = {
    log: (level: string, message: string, metadata?: any) => {
      console.log(`[${level}] ${message}`, metadata);
    }
  };

  return new DecentralizedTaskScheduler(
    repository,
    lock,
    logger || defaultLogger,
    clusterManager,
    executionRepository
  );
}