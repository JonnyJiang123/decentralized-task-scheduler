/**
 * 2实例集群测试脚本
 * 测试去中心化集群的任务分配、负载均衡和故障转移
 */

import { DecentralizedTaskScheduler } from '../src/core/decentralized_scheduler';
import { FileTaskRepository } from '../src/persistence/file_task_repository';
import { MemoryDistributedLock, RedisDistributedLock } from '../src/common/distributed_lock';
import { InMemoryClusterManager } from '../src/core/cluster_manager';
import { SimpleLogger } from '../src/common/logger';
import Redis from 'ioredis';

// 配置
interface ClusterNodeConfig {
  nodeId: string;
  port: number;
  dataDir: string;
  useRedis: boolean;
  redisHost?: string;
  redisPort?: number;
}

class ClusterNode {
  private config: ClusterNodeConfig;
  private scheduler: DecentralizedTaskScheduler | null = null;
  private repository: FileTaskRepository | null = null;
  private lock: any = null;
  private clusterManager: InMemoryClusterManager | null = null;
  private logger: SimpleLogger;
  private redisClient?: Redis;

  constructor(config: ClusterNodeConfig) {
    this.config = config;
    this.logger = new SimpleLogger('info');
  }

  async start(): Promise<void> {
    console.log(`\n=== 启动节点 ${this.config.nodeId} ===`);
    
    // 创建数据目录
    await Bun.write(`${this.config.dataDir}/.gitkeep`, '');
    
    // 初始化分布式锁
    if (this.config.useRedis) {
      console.log(`连接到Redis: ${this.config.redisHost}:${this.config.redisPort}`);
      this.redisClient = new Redis({
        host: this.config.redisHost || 'localhost',
        port: this.config.redisPort || 6379,
      });
      this.lock = new RedisDistributedLock(this.redisClient);
    } else {
      console.log('使用内存分布式锁');
      this.lock = new MemoryDistributedLock();
    }

    // 初始化任务仓库（指定文件路径，而不是目录）
    this.repository = new FileTaskRepository(`${this.config.dataDir}/tasks.json`);

    // 初始化集群管理器
    this.clusterManager = new InMemoryClusterManager(
      this.config.nodeId,
      this.lock,
      this.logger
    );

    // 初始化调度器
    this.scheduler = new DecentralizedTaskScheduler(
      this.repository,
      this.lock,
      this.logger,
      this.clusterManager
    );

    // 启动服务
    await this.clusterManager.start();
    await this.scheduler.start();

    console.log(`节点 ${this.config.nodeId} 启动成功，端口: ${this.config.port}`);
  }

  async stop(): Promise<void> {
    console.log(`\n=== 停止节点 ${this.config.nodeId} ===`);
    
    if (this.scheduler) {
      await this.scheduler.stop();
    }
    
    if (this.clusterManager) {
      await this.clusterManager.stop();
    }

    if (this.redisClient) {
      await this.redisClient.quit();
    }

    console.log(`节点 ${this.config.nodeId} 已停止`);
  }

  getScheduler(): DecentralizedTaskScheduler | null {
    return this.scheduler;
  }

  getClusterManager(): InMemoryClusterManager | null {
    return this.clusterManager;
  }

  async getNodeStatus(): Promise<any> {
    if (!this.clusterManager) return null;

    const stats = await this.clusterManager.getClusterStats();
    const isLeader = this.clusterManager.isLeader();

    return {
      nodeId: this.config.nodeId,
      port: this.config.port,
      isLeader,
      clusterStats: stats,
    };
  }
}

async function runTwoNodeClusterTest() {
  console.log('========================================');
  console.log('      2实例集群测试');
  console.log('========================================\n');

  // 创建两个节点
  const node1 = new ClusterNode({
    nodeId: 'node-1',
    port: 3001,
    dataDir: './data/cluster-test/node-1',
    useRedis: false, // 使用内存锁进行测试
  });

  const node2 = new ClusterNode({
    nodeId: 'node-2',
    port: 3002,
    dataDir: './data/cluster-test/node-2',
    useRedis: false,
  });

  try {
    // 启动节点1
    await node1.start();
    await new Promise(resolve => setTimeout(resolve, 2000));

    // 启动节点2
    await node2.start();
    await new Promise(resolve => setTimeout(resolve, 2000));

    // 测试1: 验证集群状态
    console.log('\n\n--- 测试1: 验证集群状态 ---');
    const node1Status = await node1.getNodeStatus();
    const node2Status = await node2.getNodeStatus();

    console.log('\n节点1状态:', JSON.stringify(node1Status, null, 2));
    console.log('\n节点2状态:', JSON.stringify(node2Status, null, 2));

    // 验证leader选举
    const hasLeader = node1Status.isLeader || node2Status.isLeader;
    console.log(`\n✓ Leader选举结果: ${hasLeader ? '成功' : '失败'}`);
    if (node1Status.isLeader) {
      console.log(`  Leader节点: ${node1Status.nodeId}`);
    } else if (node2Status.isLeader) {
      console.log(`  Leader节点: ${node2Status.nodeId}`);
    }

    // 测试2: 创建任务并验证分配
    console.log('\n\n--- 测试2: 创建任务并验证分配 ---');
    const scheduler1 = node1.getScheduler();
    
    if (scheduler1) {
      console.log('\n在节点1上创建100个任务...');
      const taskIds: string[] = [];

      for (let i = 0; i < 100; i++) {
        const taskId = await scheduler1.addTask({
          name: `cluster-task-${i}`,
          type: 'delayed',
          url: 'http://localhost:3000/test',
          delay: 5000 + Math.floor(Math.random() * 10000),
          status: 'active',
        });
        taskIds.push(taskId);

        if ((i + 1) % 20 === 0) {
          console.log(`已创建 ${i + 1} 个任务`);
        }
      }

      console.log(`\n✓ 成功创建 ${taskIds.length} 个任务`);

      // 等待任务分配
      await new Promise(resolve => setTimeout(resolve, 3000));

      // 查看任务分配情况
      const allTasks = await scheduler1.getAllTasks();
      console.log(`\n当前系统中共有 ${allTasks.length} 个任务`);
    }

    // 测试3: 负载均衡验证
    console.log('\n\n--- 测试3: 负载均衡验证 ---');
    await new Promise(resolve => setTimeout(resolve, 2000));

    const updatedNode1Status = await node1.getNodeStatus();
    const updatedNode2Status = await node2.getNodeStatus();

    console.log('\n更新后的节点状态:');
    console.log(`节点1 - 健康worker数: ${updatedNode1Status.clusterStats.healthyWorkers}`);
    console.log(`节点2 - 健康worker数: ${updatedNode2Status.clusterStats.healthyWorkers}`);

    // 测试4: 故障转移 - 停止节点2
    console.log('\n\n--- 测试4: 故障转移测试 ---');
    console.log('\n模拟节点2故障，停止节点2...');
    await node2.stop();
    await new Promise(resolve => setTimeout(resolve, 5000));

    // 检查节点1是否接管了所有任务
    const node1StatusAfterFailure = await node1.getNodeStatus();
    console.log('\n节点2故障后的节点1状态:');
    console.log(JSON.stringify(node1StatusAfterFailure, null, 2));

    // 验证任务仍然可以创建
    if (scheduler1) {
      console.log('\n在节点1上继续创建任务...');
      for (let i = 0; i < 50; i++) {
        await scheduler1.addTask({
          name: `failover-task-${i}`,
          type: 'once',
          url: 'http://localhost:3000/test',
          status: 'active',
        });
      }
      console.log('✓ 故障转移后仍能正常创建任务');
    }

    // 测试5: 节点恢复
    console.log('\n\n--- 测试5: 节点恢复测试 ---');
    console.log('\n重新启动节点2...');
    
    const node2Recovered = new ClusterNode({
      nodeId: 'node-2-recovered',
      port: 3002,
      dataDir: './data/cluster-test/node-2-recovered',
      useRedis: false,
    });

    await node2Recovered.start();
    await new Promise(resolve => setTimeout(resolve, 3000));

    const node2RecoveredStatus = await node2Recovered.getNodeStatus();
    console.log('\n恢复后的节点2状态:');
    console.log(JSON.stringify(node2RecoveredStatus, null, 2));

    console.log('\n✓ 节点恢复测试完成');

    // 等待一段时间让系统稳定
    console.log('\n等待系统稳定...');
    await new Promise(resolve => setTimeout(resolve, 5000));

    // 最终状态
    console.log('\n\n--- 最终集群状态 ---');
    const finalNode1Status = await node1.getNodeStatus();
    const finalNode2Status = await node2Recovered.getNodeStatus();

    console.log('\n节点1最终状态:', JSON.stringify(finalNode1Status, null, 2));
    console.log('\n节点2最终状态:', JSON.stringify(finalNode2Status, null, 2));

    // 清理
    console.log('\n\n--- 清理资源 ---');
    await node1.stop();
    await node2Recovered.stop();

    console.log('\n========================================');
    console.log('      2实例集群测试完成');
    console.log('========================================\n');

  } catch (error) {
    console.error('\n测试失败:', error);
    
    // 确保清理资源
    try {
      await node1.stop();
      await node2.stop();
    } catch (cleanupError) {
      console.error('清理资源失败:', cleanupError);
    }

    process.exit(1);
  }
}

// 运行测试
console.log('启动2实例集群测试...\n');
runTwoNodeClusterTest().then(() => {
  console.log('所有测试完成，退出进程');
  process.exit(0);
}).catch(err => {
  console.error('测试执行失败:', err);
  process.exit(1);
});
