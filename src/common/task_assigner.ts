/**
 * 分布式任务分配器
 * 负责在多个实例之间合理分配任务
 */

import type { Task, WorkerNode, ClusterManager, Logger } from '../core/interfaces';
import type { DistributedLock } from './distributed_lock';

export interface TaskAssigner {
  assignTask(task: Task): Promise<string | null>; // 返回分配到的worker ID
  rebalanceTasks(tasks: Task[]): Promise<Map<string, string[]>>; // 重新平衡任务分配
  getTaskOwner(taskId: string): Promise<string | null>; // 获取任务的执行者
}

/**
 * 基于一致性哈希的任务分配器
 * 确保相同任务总是分配给相同节点，除非节点下线
 */
export class ConsistentHashTaskAssigner implements TaskAssigner {
  private clusterManager: ClusterManager;
  private lock: DistributedLock;
  private logger: Logger;
  private virtualNodeCount: number; // 每个物理节点的虚拟节点数量

  constructor(
    clusterManager: ClusterManager,
    lock: DistributedLock,
    logger: Logger,
    virtualNodeCount: number = 500 // 增加虚拟节点数量以改善分布
  ) {
    this.clusterManager = clusterManager;
    this.lock = lock;
    this.logger = logger;
    this.virtualNodeCount = virtualNodeCount;
  }

  /**
   * 使用一致性哈希算法分配任务
   */
  async assignTask(task: Task): Promise<string | null> {
    const workers = await this.clusterManager.getAvailableWorkers();
    
    if (workers.length === 0) {
      this.logger.log('warn', 'No available workers for task assignment', { taskId: task.id });
      return null;
    }

    // 构建一致性哈希环
    const hashRing = this.buildHashRing(workers);
    
    // 计算任务的哈希值
    const taskHash = this.hash(task.id);
    
    // 在哈希环上找到第一个大于等于任务哈希的节点
    const sortedKeys = Array.from(hashRing.keys()).sort((a, b) => a - b);
    let selectedWorkerId: string | null = null;

    for (const key of sortedKeys) {
      if (key >= taskHash) {
        selectedWorkerId = hashRing.get(key) || null;
        break;
      }
    }

    // 如果没找到，则选择第一个节点（环形）
    if (!selectedWorkerId && sortedKeys.length > 0) {
      const firstKey = sortedKeys[0];
      if (firstKey !== undefined) {
        selectedWorkerId = hashRing.get(firstKey) || null;
      }
    }

    if (selectedWorkerId) {
      this.logger.log('debug', 'Task assigned to worker', { 
        taskId: task.id, 
        workerId: selectedWorkerId 
      });
    }

    return selectedWorkerId;
  }

  /**
   * 重新平衡任务分配
   */
  async rebalanceTasks(tasks: Task[]): Promise<Map<string, string[]>> {
    const workers = await this.clusterManager.getAvailableWorkers();
    const allocation = new Map<string, string[]>();

    // 初始化分配映射
    for (const worker of workers) {
      allocation.set(worker.id, []);
    }

    // 为每个任务分配worker
    for (const task of tasks) {
      const workerId = await this.assignTask(task);
      if (workerId && allocation.has(workerId)) {
        allocation.get(workerId)!.push(task.id);
      }
    }

    this.logger.log('info', 'Tasks rebalanced', {
      totalTasks: tasks.length,
      totalWorkers: workers.length,
      allocation: Object.fromEntries(
        Array.from(allocation.entries()).map(([k, v]) => [k, v.length])
      )
    });

    return allocation;
  }

  /**
   * 获取任务的执行者
   */
  async getTaskOwner(taskId: string): Promise<string | null> {
    const workers = await this.clusterManager.getAvailableWorkers();
    
    if (workers.length === 0) {
      return null;
    }

    const hashRing = this.buildHashRing(workers);
    const taskHash = this.hash(taskId);
    const sortedKeys = Array.from(hashRing.keys()).sort((a, b) => a - b);

    for (const key of sortedKeys) {
      if (key >= taskHash) {
        return hashRing.get(key) || null;
      }
    }

    const firstKey = sortedKeys[0];
    return sortedKeys.length > 0 && firstKey !== undefined 
      ? (hashRing.get(firstKey) || null) 
      : null;
  }

  /**
   * 构建一致性哈希环
   */
  private buildHashRing(workers: WorkerNode[]): Map<number, string> {
    const ring = new Map<number, string>();

    for (const worker of workers) {
      // 为每个物理节点创建多个虚拟节点
      for (let i = 0; i < this.virtualNodeCount; i++) {
        const virtualNodeKey = `${worker.id}-vnode-${i}`;
        const hash = this.hash(virtualNodeKey);
        ring.set(hash, worker.id);
      }
    }

    return ring;
  }

  /**
   * 简单的哈希函数（使用改进的MurmurHash3变体）
   */
  private hash(key: string): number {
    let h = 0x811c9dc5; // FNV offset basis
    for (let i = 0; i < key.length; i++) {
      h ^= key.charCodeAt(i);
      h = Math.imul(h, 0x01000193); // FNV prime
    }
    // 确保返回正数并在合理范围内
    return (h >>> 0) % 0x7FFFFFFF;
  }
}

/**
 * 基于负载的任务分配器
 * 优先将任务分配给负载较低的节点
 */
export class LoadBalancedTaskAssigner implements TaskAssigner {
  private clusterManager: ClusterManager;
  private lock: DistributedLock;
  private logger: Logger;
  private taskOwnership: Map<string, string>; // taskId -> workerId

  constructor(
    clusterManager: ClusterManager,
    lock: DistributedLock,
    logger: Logger
  ) {
    this.clusterManager = clusterManager;
    this.lock = lock;
    this.logger = logger;
    this.taskOwnership = new Map();
  }

  /**
   * 基于负载分配任务
   */
  async assignTask(task: Task): Promise<string | null> {
    // 检查任务是否已分配
    const existingOwner = this.taskOwnership.get(task.id);
    if (existingOwner) {
      // 验证原owner是否仍然可用
      const workers = await this.clusterManager.getAvailableWorkers();
      if (workers.some(w => w.id === existingOwner)) {
        return existingOwner;
      }
    }

    const workers = await this.clusterManager.getAvailableWorkers();
    
    if (workers.length === 0) {
      this.logger.log('warn', 'No available workers for task assignment', { taskId: task.id });
      return null;
    }

    // 选择负载最低的worker
    const selectedWorker = workers.reduce((lowest, current) => {
      const lowestScore = this.calculateLoadScore(lowest);
      const currentScore = this.calculateLoadScore(current);
      return currentScore < lowestScore ? current : lowest;
    });

    this.taskOwnership.set(task.id, selectedWorker.id);

    this.logger.log('debug', 'Task assigned to worker based on load', {
      taskId: task.id,
      workerId: selectedWorker.id,
      workerLoad: selectedWorker.load
    });

    return selectedWorker.id;
  }

  /**
   * 重新平衡任务分配
   */
  async rebalanceTasks(tasks: Task[]): Promise<Map<string, string[]>> {
    const workers = await this.clusterManager.getAvailableWorkers();
    const allocation = new Map<string, string[]>();

    // 初始化分配映射
    for (const worker of workers) {
      allocation.set(worker.id, []);
    }

    if (workers.length === 0) {
      return allocation;
    }

    // 平均分配任务
    const tasksPerWorker = Math.ceil(tasks.length / workers.length);
    let workerIndex = 0;

    for (const task of tasks) {
      const worker = workers[workerIndex];
      if (!worker) continue; // 安全检查
      
      const currentAllocation = allocation.get(worker.id) || [];
      
      currentAllocation.push(task.id);
      allocation.set(worker.id, currentAllocation);
      this.taskOwnership.set(task.id, worker.id);

      // 如果当前worker达到配额，切换到下一个
      if (currentAllocation.length >= tasksPerWorker && workerIndex < workers.length - 1) {
        workerIndex++;
      }
    }

    this.logger.log('info', 'Tasks rebalanced based on load', {
      totalTasks: tasks.length,
      totalWorkers: workers.length,
      allocation: Object.fromEntries(
        Array.from(allocation.entries()).map(([k, v]) => [k, v.length])
      )
    });

    return allocation;
  }

  /**
   * 获取任务的执行者
   */
  async getTaskOwner(taskId: string): Promise<string | null> {
    return this.taskOwnership.get(taskId) || null;
  }

  /**
   * 计算worker的负载分数（分数越低表示负载越小）
   */
  private calculateLoadScore(worker: WorkerNode): number {
    // 综合考虑当前负载、运行中的任务数和队列中的任务数
    return worker.load * 0.5 + worker.tasksRunning * 0.3 + worker.tasksQueued * 0.2;
  }

  /**
   * 清理不存在任务的ownership记录
   */
  cleanupOrphanedTasks(validTaskIds: Set<string>): void {
    for (const [taskId] of this.taskOwnership) {
      if (!validTaskIds.has(taskId)) {
        this.taskOwnership.delete(taskId);
      }
    }
  }
}

/**
 * 任务分配器工厂
 */
export function createTaskAssigner(
  type: 'consistent-hash' | 'load-balanced',
  clusterManager: ClusterManager,
  lock: DistributedLock,
  logger: Logger
): TaskAssigner {
  switch (type) {
    case 'consistent-hash':
      return new ConsistentHashTaskAssigner(clusterManager, lock, logger);
    case 'load-balanced':
      return new LoadBalancedTaskAssigner(clusterManager, lock, logger);
    default:
      throw new Error(`Unsupported task assigner type: ${type}`);
  }
}
