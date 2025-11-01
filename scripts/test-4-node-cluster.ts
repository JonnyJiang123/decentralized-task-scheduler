/**
 * 4实例集群测试脚本
 * 测试更大规模集群的稳定性和性能
 */

import { DecentralizedTaskScheduler } from '../src/core/decentralized_scheduler';
import { FileTaskRepository } from '../src/persistence/file_task_repository';
import { MemoryDistributedLock } from '../src/common/distributed_lock';
import { InMemoryClusterManager } from '../src/core/cluster_manager';
import { SimpleLogger } from '../src/common/logger';

// 配置
interface ClusterNodeConfig {
  nodeId: string;
  port: number;
  dataDir: string;
}

class ClusterNode {
  private config: ClusterNodeConfig;
  private scheduler: DecentralizedTaskScheduler | null = null;
  private repository: FileTaskRepository | null = null;
  private lock: MemoryDistributedLock;
  private clusterManager: InMemoryClusterManager | null = null;
  private logger: SimpleLogger;

  constructor(config: ClusterNodeConfig) {
    this.config = config;
    this.logger = new SimpleLogger('info');
    this.lock = new MemoryDistributedLock();
  }

  async start(): Promise<void> {
    console.log(`启动节点 ${this.config.nodeId}...`);
    
    // 创建数据目录
    await Bun.write(`${this.config.dataDir}/.gitkeep`, '');
    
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

    console.log(`✓ 节点 ${this.config.nodeId} 启动成功`);
  }

  async stop(): Promise<void> {
    if (this.scheduler) {
      await this.scheduler.stop();
    }
    
    if (this.clusterManager) {
      await this.clusterManager.stop();
    }
  }

  getScheduler(): DecentralizedTaskScheduler | null {
    return this.scheduler;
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

async function runFourNodeClusterTest() {
  console.log('\n========================================');
  console.log('      4实例集群测试');
  console.log('========================================\n');

  // 创建4个节点
  const nodes = [
    new ClusterNode({
      nodeId: 'node-1',
      port: 4001,
      dataDir: './data/4-cluster-test/node-1',
    }),
    new ClusterNode({
      nodeId: 'node-2',
      port: 4002,
      dataDir: './data/4-cluster-test/node-2',
    }),
    new ClusterNode({
      nodeId: 'node-3',
      port: 4003,
      dataDir: './data/4-cluster-test/node-3',
    }),
    new ClusterNode({
      nodeId: 'node-4',
      port: 4004,
      dataDir: './data/4-cluster-test/node-4',
    }),
  ];

  try {
    // 测试1: 依次启动所有节点
    console.log('\n--- 测试1: 启动4个节点 ---\n');
    for (const node of nodes) {
      await node.start();
      await new Promise(resolve => setTimeout(resolve, 1000));
    }

    console.log('\n所有节点已启动，等待集群稳定...');
    await new Promise(resolve => setTimeout(resolve, 3000));

    // 验证集群状态
    console.log('\n--- 集群状态 ---');
    for (const node of nodes) {
      const status = await node.getNodeStatus();
      console.log(`${status.nodeId}: Leader=${status.isLeader}, Workers=${status.clusterStats.healthyWorkers}`);
    }

    // 测试2: 大量任务创建
    console.log('\n\n--- 测试2: 创建1000个任务 ---\n');
    const scheduler1 = nodes[0].getScheduler();
    
    if (scheduler1) {
      const startTime = Date.now();
      const taskIds: string[] = [];

      for (let i = 0; i < 1000; i++) {
        const taskType = ['once', 'delayed', 'periodic'][i % 3] as 'once' | 'delayed' | 'periodic';
        const taskId = await scheduler1.addTask({
          name: `task-${i}`,
          type: taskType,
          url: 'http://localhost:3000/test',
          delay: taskType === 'delayed' ? 10000 : undefined,
          interval: taskType === 'periodic' ? 60000 : undefined,
          status: 'active',
        });
        taskIds.push(taskId);

        if ((i + 1) % 200 === 0) {
          console.log(`已创建 ${i + 1} 个任务`);
        }
      }

      const duration = Date.now() - startTime;
      console.log(`\n✓ 成功创建 1000 个任务`);
      console.log(`耗时: ${duration}ms`);
      console.log(`吞吐量: ${(1000 / (duration / 1000)).toFixed(2)} 任务/秒`);
    }

    await new Promise(resolve => setTimeout(resolve, 2000));

    // 测试3: 节点故障模拟
    console.log('\n\n--- 测试3: 节点故障模拟 ---\n');
    console.log('停止节点2和节点4...');
    await nodes[1].stop();
    await nodes[3].stop();
    await new Promise(resolve => setTimeout(resolve, 5000));

    console.log('\n故障后的集群状态:');
    for (let i = 0; i < 4; i++) {
      if (i === 1 || i === 3) {
        console.log(`node-${i + 1}: 已停止`);
      } else {
        const status = await nodes[i].getNodeStatus();
        console.log(`${status.nodeId}: Leader=${status.isLeader}, Workers=${status.clusterStats.healthyWorkers}`);
      }
    }

    // 测试4: 继续创建任务
    console.log('\n\n--- 测试4: 故障后继续创建任务 ---\n');
    if (scheduler1) {
      for (let i = 0; i < 200; i++) {
        await scheduler1.addTask({
          name: `failover-task-${i}`,
          type: 'once',
          url: 'http://localhost:3000/test',
          status: 'active',
        });
      }
      console.log('✓ 故障后成功创建200个任务');
    }

    // 测试5: 节点恢复
    console.log('\n\n--- 测试5: 节点恢复 ---\n');
    
    // 创建新的节点实例来恢复
    const node2Recovered = new ClusterNode({
      nodeId: 'node-2-recovered',
      port: 4002,
      dataDir: './data/4-cluster-test/node-2-recovered',
    });

    const node4Recovered = new ClusterNode({
      nodeId: 'node-4-recovered',
      port: 4004,
      dataDir: './data/4-cluster-test/node-4-recovered',
    });

    console.log('重新启动节点2和节点4...');
    await node2Recovered.start();
    await new Promise(resolve => setTimeout(resolve, 1000));
    await node4Recovered.start();
    await new Promise(resolve => setTimeout(resolve, 5000));

    console.log('\n恢复后的集群状态:');
    for (const node of [nodes[0], node2Recovered, nodes[2], node4Recovered]) {
      const status = await node.getNodeStatus();
      console.log(`${status.nodeId}: Leader=${status.isLeader}, Workers=${status.clusterStats.healthyWorkers}`);
    }

    // 测试6: 性能压测
    console.log('\n\n--- 测试6: 性能压测 ---\n');
    console.log('创建5000个任务进行性能测试...');
    
    if (scheduler1) {
      const perfStartTime = Date.now();
      const batchSize = 500;
      let totalCreated = 0;

      for (let batch = 0; batch < 10; batch++) {
        const batchStart = Date.now();
        
        for (let i = 0; i < batchSize; i++) {
          await scheduler1.addTask({
            name: `perf-task-${batch}-${i}`,
            type: 'once',
            url: 'http://localhost:3000/test',
            status: 'active',
          });
          totalCreated++;
        }

        const batchDuration = Date.now() - batchStart;
        console.log(`批次 ${batch + 1}/10: ${batchDuration}ms (${(batchSize / (batchDuration / 1000)).toFixed(2)} 任务/秒)`);
      }

      const perfDuration = Date.now() - perfStartTime;
      console.log(`\n✓ 性能测试完成`);
      console.log(`总任务数: ${totalCreated}`);
      console.log(`总耗时: ${perfDuration}ms`);
      console.log(`平均吞吐量: ${(totalCreated / (perfDuration / 1000)).toFixed(2)} 任务/秒`);
    }

    // 最终状态
    console.log('\n\n--- 最终集群状态 ---\n');
    for (const node of [nodes[0], node2Recovered, nodes[2], node4Recovered]) {
      const status = await node.getNodeStatus();
      console.log(JSON.stringify(status, null, 2));
    }

    // 清理
    console.log('\n\n--- 清理资源 ---');
    await nodes[0].stop();
    await node2Recovered.stop();
    await nodes[2].stop();
    await node4Recovered.stop();

    console.log('\n========================================');
    console.log('      4实例集群测试完成');
    console.log('========================================\n');

  } catch (error) {
    console.error('\n测试失败:', error);
    
    // 确保清理资源
    for (const node of nodes) {
      try {
        await node.stop();
      } catch (e) {
        // 忽略清理错误
      }
    }

    process.exit(1);
  }
}

// 运行测试
runFourNodeClusterTest().then(() => {
  console.log('所有测试完成');
  process.exit(0);
}).catch(err => {
  console.error('测试执行失败:', err);
  process.exit(1);
});
