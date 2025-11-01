/**
 * 分布式任务分发测试
 * 测试任务在多个实例间的合理分配
 */

import { describe, it, expect, beforeAll, afterAll } from 'bun:test';
import { ConsistentHashTaskAssigner, LoadBalancedTaskAssigner } from '../../src/common/task_assigner';
import { InMemoryClusterManager } from '../../src/core/cluster_manager';
import { MemoryDistributedLock } from '../../src/common/distributed_lock';
import { SimpleLogger } from '../../src/common/logger';
import type { Task, WorkerNode } from '../../src/core/interfaces';

describe('一致性哈希任务分配器', () => {
  let assigner: ConsistentHashTaskAssigner;
  let clusterManager: InMemoryClusterManager;
  let lock: MemoryDistributedLock;
  let logger: SimpleLogger;

  beforeAll(async () => {
    lock = new MemoryDistributedLock();
    logger = new SimpleLogger('error');
    clusterManager = new InMemoryClusterManager('test-node', lock, logger);
    // 使用更多虚拟节点以获得更好的分布
    assigner = new ConsistentHashTaskAssigner(clusterManager, lock, logger, 500);

    await clusterManager.start();

    // 注册3个worker节点
    await clusterManager.registerWorker({
      id: 'worker-1',
      status: 'online',
      lastHeartbeat: Date.now(),
      load: 10,
      tasksRunning: 5,
      tasksQueued: 2,
    });

    await clusterManager.registerWorker({
      id: 'worker-2',
      status: 'online',
      lastHeartbeat: Date.now(),
      load: 20,
      tasksRunning: 10,
      tasksQueued: 3,
    });

    await clusterManager.registerWorker({
      id: 'worker-3',
      status: 'online',
      lastHeartbeat: Date.now(),
      load: 15,
      tasksRunning: 7,
      tasksQueued: 1,
    });
  });

  afterAll(async () => {
    await clusterManager.stop();
  });

  it('应该能够为任务分配worker', async () => {
    const task: Task = {
      id: 'task-1',
      name: 'test-task',
      type: 'once',
      url: 'http://localhost:3000/test',
      status: 'active',
      createdAt: Date.now(),
      updatedAt: Date.now(),
      nextRunAt: Date.now(),
      executionCount: 0,
    };

    const workerId = await assigner.assignTask(task);
    
    expect(workerId).not.toBeNull();
    if (workerId) {
      expect(['worker-1', 'worker-2', 'worker-3']).toContain(workerId);
    }
  });

  it('相同的任务应该总是分配给相同的worker', async () => {
    const task: Task = {
      id: 'task-consistent',
      name: 'consistent-task',
      type: 'once',
      url: 'http://localhost:3000/test',
      status: 'active',
      createdAt: Date.now(),
      updatedAt: Date.now(),
      nextRunAt: Date.now(),
      executionCount: 0,
    };

    const workerId1 = await assigner.assignTask(task);
    const workerId2 = await assigner.assignTask(task);
    const workerId3 = await assigner.assignTask(task);

    expect(workerId1).toBe(workerId2);
    expect(workerId2).toBe(workerId3);
  });

  it('应该能够重新平衡任务', async () => {
    const tasks: Task[] = [];
    
    // 创建100个任务
    for (let i = 0; i < 100; i++) {
      tasks.push({
        id: `task-rebalance-${i}`,
        name: `rebalance-task-${i}`,
        type: 'once',
        url: 'http://localhost:3000/test',
        status: 'active',
        createdAt: Date.now(),
        updatedAt: Date.now(),
        nextRunAt: Date.now(),
        executionCount: 0,
      });
    }

    const allocation = await assigner.rebalanceTasks(tasks);

    // 验证所有worker都分配到了任务
    expect(allocation.size).toBeGreaterThan(0);

    // 验证所有任务都被分配
    const totalAssigned = Array.from(allocation.values())
      .reduce((sum, tasks) => sum + tasks.length, 0);
    expect(totalAssigned).toBe(100);

    // 验证分配相对均衡（每个worker至少分配到5个任务，考虑到一致性哈希的随机性）
    for (const [workerId, taskIds] of allocation) {
      console.log(`${workerId}: ${taskIds.length} tasks`);
      expect(taskIds.length).toBeGreaterThan(5);
    }
  });

  it('应该能够获取任务的执行者', async () => {
    const taskId = 'task-owner-test';
    const owner = await assigner.getTaskOwner(taskId);

    expect(owner).not.toBeNull();
    if (owner) {
      expect(['worker-1', 'worker-2', 'worker-3']).toContain(owner);
    }
  });

  it('任务分配应该具有良好的分布特性', async () => {
    const taskCount = 1000;
    const distribution = new Map<string, number>();

    // 为1000个任务计数分配
    for (let i = 0; i < taskCount; i++) {
      const taskId = `dist-task-${i}`;
      const owner = await assigner.getTaskOwner(taskId);
      
      if (owner) {
        distribution.set(owner, (distribution.get(owner) || 0) + 1);
      }
    }

    console.log('\n任务分布:', Object.fromEntries(distribution));

    // 验证每个worker都分配到了任务
    expect(distribution.size).toBe(3);

    // 验证分布相对均衡（每个worker至少分配到10%的任务，一致性哈希在统计上不是完全均匀的）
    for (const [workerId, count] of distribution) {
      const percentage = (count / taskCount) * 100;
      console.log(`${workerId}: ${count} tasks (${percentage.toFixed(2)}%)`);
      expect(percentage).toBeGreaterThan(10);
      expect(percentage).toBeLessThan(60); // 也不应过度集中
    }
  });
});

describe('负载均衡任务分配器', () => {
  let assigner: LoadBalancedTaskAssigner;
  let clusterManager: InMemoryClusterManager;
  let lock: MemoryDistributedLock;
  let logger: SimpleLogger;

  beforeAll(async () => {
    lock = new MemoryDistributedLock();
    logger = new SimpleLogger('error');
    clusterManager = new InMemoryClusterManager('test-node', lock, logger);
    assigner = new LoadBalancedTaskAssigner(clusterManager, lock, logger);

    await clusterManager.start();

    // 注册3个worker节点，负载不同
    await clusterManager.registerWorker({
      id: 'worker-low-load',
      status: 'online',
      lastHeartbeat: Date.now(),
      load: 10,
      tasksRunning: 2,
      tasksQueued: 1,
    });

    await clusterManager.registerWorker({
      id: 'worker-medium-load',
      status: 'online',
      lastHeartbeat: Date.now(),
      load: 50,
      tasksRunning: 10,
      tasksQueued: 5,
    });

    await clusterManager.registerWorker({
      id: 'worker-high-load',
      status: 'online',
      lastHeartbeat: Date.now(),
      load: 90,
      tasksRunning: 20,
      tasksQueued: 10,
    });
  });

  afterAll(async () => {
    await clusterManager.stop();
  });

  it('应该优先将任务分配给负载较低的worker', async () => {
    const task: Task = {
      id: 'load-balance-task-1',
      name: 'load-balance-test',
      type: 'once',
      url: 'http://localhost:3000/test',
      status: 'active',
      createdAt: Date.now(),
      updatedAt: Date.now(),
      nextRunAt: Date.now(),
      executionCount: 0,
    };

    const workerId = await assigner.assignTask(task);
    
    // 应该分配给负载最低的worker
    expect(workerId).toBe('worker-low-load');
  });

  it('应该能够重新平衡任务', async () => {
    const tasks: Task[] = [];
    
    // 创建90个任务
    for (let i = 0; i < 90; i++) {
      tasks.push({
        id: `lb-task-${i}`,
        name: `lb-task-${i}`,
        type: 'once',
        url: 'http://localhost:3000/test',
        status: 'active',
        createdAt: Date.now(),
        updatedAt: Date.now(),
        nextRunAt: Date.now(),
        executionCount: 0,
      });
    }

    const allocation = await assigner.rebalanceTasks(tasks);

    // 验证所有任务都被分配
    const totalAssigned = Array.from(allocation.values())
      .reduce((sum, tasks) => sum + tasks.length, 0);
    expect(totalAssigned).toBe(90);

    // 打印分配结果
    for (const [workerId, taskIds] of allocation) {
      console.log(`${workerId}: ${taskIds.length} tasks`);
    }

    // 验证任务均匀分配（每个worker大约30个任务）
    for (const [workerId, taskIds] of allocation) {
      expect(taskIds.length).toBeGreaterThanOrEqual(25);
      expect(taskIds.length).toBeLessThanOrEqual(35);
    }
  });

  it('应该记住任务的分配关系', async () => {
    const task: Task = {
      id: 'sticky-task',
      name: 'sticky-test',
      type: 'once',
      url: 'http://localhost:3000/test',
      status: 'active',
      createdAt: Date.now(),
      updatedAt: Date.now(),
      nextRunAt: Date.now(),
      executionCount: 0,
    };

    const workerId1 = await assigner.assignTask(task);
    const workerId2 = await assigner.assignTask(task);

    // 相同任务应该返回相同的worker
    expect(workerId1).toBe(workerId2);
  });

  it('应该能够清理孤立任务的记录', () => {
    const validTaskIds = new Set(['task-1', 'task-2', 'task-3']);
    
    // 清理前先添加一些任务分配记录
    (assigner as any).taskOwnership.set('task-1', 'worker-1');
    (assigner as any).taskOwnership.set('task-2', 'worker-2');
    (assigner as any).taskOwnership.set('task-orphan', 'worker-3');
    
    assigner.cleanupOrphanedTasks(validTaskIds);

    // 验证孤立任务被清理
    const owner = (assigner as any).taskOwnership.get('task-orphan');
    expect(owner).toBeUndefined();

    // 验证有效任务保留
    expect((assigner as any).taskOwnership.get('task-1')).toBe('worker-1');
    expect((assigner as any).taskOwnership.get('task-2')).toBe('worker-2');
  });
});

describe('分布式环境下的任务分配', () => {
  it('节点下线后应该重新分配任务', async () => {
    const lock = new MemoryDistributedLock();
    const logger = new SimpleLogger('error');
    const clusterManager = new InMemoryClusterManager('test-node', lock, logger);
    const assigner = new ConsistentHashTaskAssigner(clusterManager, lock, logger);

    await clusterManager.start();

    // 注册4个worker
    for (let i = 1; i <= 4; i++) {
      await clusterManager.registerWorker({
        id: `worker-${i}`,
        status: 'online',
        lastHeartbeat: Date.now(),
        load: 10,
        tasksRunning: 5,
        tasksQueued: 2,
      });
    }

    const tasks: Task[] = [];
    for (let i = 0; i < 100; i++) {
      tasks.push({
        id: `failover-task-${i}`,
        name: `failover-task-${i}`,
        type: 'once',
        url: 'http://localhost:3000/test',
        status: 'active',
        createdAt: Date.now(),
        updatedAt: Date.now(),
        nextRunAt: Date.now(),
        executionCount: 0,
      });
    }

    // 初始分配
    const allocation1 = await assigner.rebalanceTasks(tasks);
    console.log('\n初始分配:');
    for (const [workerId, taskIds] of allocation1) {
      console.log(`${workerId}: ${taskIds.length} tasks`);
    }

    // 模拟一个worker下线
    await clusterManager.unregisterWorker('worker-2');

    // 重新分配
    const allocation2 = await assigner.rebalanceTasks(tasks);
    console.log('\nworker-2下线后的分配:');
    for (const [workerId, taskIds] of allocation2) {
      console.log(`${workerId}: ${taskIds.length} tasks`);
    }

    // 验证所有任务仍然被分配
    const totalAssigned = Array.from(allocation2.values())
      .reduce((sum, tasks) => sum + tasks.length, 0);
    expect(totalAssigned).toBe(100);

    // 验证worker-2不再出现在分配中
    expect(allocation2.has('worker-2')).toBe(false);

    // 验证剩余worker分配了更多任务
    expect(allocation2.size).toBe(3);

    await clusterManager.stop();
  });
});
