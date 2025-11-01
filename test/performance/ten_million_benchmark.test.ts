/**
 * 千万级任务并发基准测试
 * 目标：验证系统在高负载下的性能表现，确保调度延迟低于10ms
 */

import { describe, it, expect, beforeAll, afterAll } from 'bun:test';
import { DecentralizedTaskScheduler } from '../../src/core/decentralized_scheduler';
import { MemoryTaskRepository } from '../../src/persistence/memory_task_repository';
import { MemoryDistributedLock } from '../../src/common/distributed_lock';
import { InMemoryClusterManager } from '../../src/core/cluster_manager';
import { SimpleLogger } from '../../src/common/logger';

// 性能监控类
class PerformanceMetrics {
  private startTime: number = 0;
  private endTime: number = 0;
  private startMemory: NodeJS.MemoryUsage | null = null;
  private endMemory: NodeJS.MemoryUsage | null = null;
  private latencies: number[] = [];

  start(): void {
    this.startTime = performance.now();
    this.startMemory = process.memoryUsage();
  }

  stop(): void {
    this.endTime = performance.now();
    this.endMemory = process.memoryUsage();
  }

  recordLatency(latency: number): void {
    this.latencies.push(latency);
  }

  getResults() {
    const duration = this.endTime - this.startTime;
    const memoryDelta = this.endMemory && this.startMemory ? {
      rss: (this.endMemory.rss - this.startMemory.rss) / 1024 / 1024,
      heapUsed: (this.endMemory.heapUsed - this.startMemory.heapUsed) / 1024 / 1024,
      heapTotal: (this.endMemory.heapTotal - this.startMemory.heapTotal) / 1024 / 1024,
    } : null;

    const sortedLatencies = [...this.latencies].sort((a, b) => a - b);
    const latencyStats = sortedLatencies.length > 0 ? {
      min: sortedLatencies[0],
      max: sortedLatencies[sortedLatencies.length - 1],
      avg: sortedLatencies.reduce((a, b) => a + b, 0) / sortedLatencies.length,
      p50: sortedLatencies[Math.floor(sortedLatencies.length * 0.5)],
      p95: sortedLatencies[Math.floor(sortedLatencies.length * 0.95)],
      p99: sortedLatencies[Math.floor(sortedLatencies.length * 0.99)],
    } : null;

    return {
      duration,
      memoryDelta,
      latencyStats,
      sampleCount: this.latencies.length,
    };
  }

  printResults(taskCount: number): void {
    const results = this.getResults();
    console.log('\n=== 性能测试结果 ===');
    console.log(`总任务数: ${taskCount.toLocaleString()}`);
    console.log(`总耗时: ${results.duration.toFixed(2)}ms (${(results.duration / 1000).toFixed(2)}s)`);
    console.log(`吞吐量: ${(taskCount / (results.duration / 1000)).toFixed(2)} 任务/秒`);
    
    if (results.memoryDelta) {
      console.log(`\n内存使用:`);
      console.log(`  RSS: ${results.memoryDelta.rss.toFixed(2)}MB`);
      console.log(`  HeapUsed: ${results.memoryDelta.heapUsed.toFixed(2)}MB`);
      console.log(`  HeapTotal: ${results.memoryDelta.heapTotal.toFixed(2)}MB`);
    }

    if (results.latencyStats) {
      console.log(`\n调度延迟统计 (${results.sampleCount}个样本):`);
      console.log(`  最小值: ${results.latencyStats.min?.toFixed(2)}ms`);
      console.log(`  最大值: ${results.latencyStats.max?.toFixed(2)}ms`);
      console.log(`  平均值: ${results.latencyStats.avg?.toFixed(2)}ms`);
      console.log(`  P50: ${results.latencyStats.p50?.toFixed(2)}ms`);
      console.log(`  P95: ${results.latencyStats.p95?.toFixed(2)}ms`);
      console.log(`  P99: ${results.latencyStats.p99?.toFixed(2)}ms`);
    }
  }
}

describe('千万级任务性能基准测试', () => {
  let scheduler: DecentralizedTaskScheduler;
  let repository: MemoryTaskRepository;
  let lock: MemoryDistributedLock;
  let clusterManager: InMemoryClusterManager;
  let logger: SimpleLogger;

  beforeAll(async () => {
    repository = new MemoryTaskRepository();
    lock = new MemoryDistributedLock();
    logger = new SimpleLogger('info');
    clusterManager = new InMemoryClusterManager('test-node', lock, logger);
    scheduler = new DecentralizedTaskScheduler(repository, lock, logger, clusterManager);
    
    await clusterManager.start();
    await scheduler.start();
  });

  afterAll(async () => {
    await scheduler.stop();
    await clusterManager.stop();
  });

  it('应该能够在10秒内添加100万个任务', async () => {
    const taskCount = 1000000;
    const metrics = new PerformanceMetrics();
    
    console.log(`\n开始添加 ${taskCount.toLocaleString()} 个任务...`);
    metrics.start();

    const taskIds: string[] = [];
    for (let i = 0; i < taskCount; i++) {
      const taskId = await scheduler.addTask({
        name: `benchmark-task-${i}`,
        type: 'once',
        url: 'http://localhost:3000/test',
        status: 'active',
      });
      taskIds.push(taskId);

      if ((i + 1) % 100000 === 0) {
        console.log(`已添加 ${(i + 1).toLocaleString()} 个任务`);
      }
    }

    metrics.stop();
    metrics.printResults(taskCount);

    const results = metrics.getResults();
    
    // 验证性能要求
    expect(results.duration).toBeLessThan(10000); // 应该在10秒内完成
    expect(taskIds.length).toBe(taskCount);
  }, 60000); // 60秒超时

  it('应该能够处理10万个并发任务且调度延迟<10ms', async () => {
    const taskCount = 100000;
    const sampleSize = 1000; // 采样1000个任务测量延迟
    const metrics = new PerformanceMetrics();
    
    console.log(`\n测试 ${taskCount.toLocaleString()} 个任务的调度延迟...`);
    
    let completedCount = 0;
    const completedPromises: Promise<void>[] = [];

    metrics.start();

    for (let i = 0; i < taskCount; i++) {
      const shouldSample = i % (taskCount / sampleSize) === 0;
      const scheduledTime = Date.now();

      const promise = scheduler.addTask({
        name: `latency-test-${i}`,
        type: 'once',
        url: 'http://localhost:3000/test',
        status: 'active',
      }).then(async (taskId) => {
        // 模拟任务执行
        if (shouldSample) {
          const executionTime = Date.now();
          const latency = executionTime - scheduledTime;
          metrics.recordLatency(latency);
        }
        completedCount++;
      });

      completedPromises.push(promise);

      if ((i + 1) % 10000 === 0) {
        console.log(`已添加 ${(i + 1).toLocaleString()} 个任务`);
      }
    }

    await Promise.all(completedPromises);
    metrics.stop();
    metrics.printResults(taskCount);

    const results = metrics.getResults();
    
    // 验证调度延迟
    expect(results.latencyStats).not.toBeNull();
    if (results.latencyStats && results.latencyStats.p95) {
      expect(results.latencyStats.p95).toBeLessThan(10); // P95延迟应该小于10ms
      console.log(`\n✓ 调度延迟验证通过: P95 = ${results.latencyStats.p95.toFixed(2)}ms < 10ms`);
    }
    
    expect(completedCount).toBe(taskCount);
  }, 120000); // 120秒超时

  it('应该能够处理混合类型的大量任务', async () => {
    const metrics = new PerformanceMetrics();
    
    const taskCounts = {
      once: 50000,
      delayed: 30000,
      periodic: 10000,
      cron: 1000,
    };

    const totalTasks = Object.values(taskCounts).reduce((a, b) => a + b, 0);
    
    console.log(`\n测试混合任务类型 (总计 ${totalTasks.toLocaleString()} 个任务)...`);
    metrics.start();

    const taskIds: string[] = [];

    // 添加单次任务
    console.log('添加单次任务...');
    for (let i = 0; i < taskCounts.once; i++) {
      const taskId = await scheduler.addTask({
        name: `once-${i}`,
        type: 'once',
        url: 'http://localhost:3000/test',
        status: 'active',
      });
      taskIds.push(taskId);
    }

    // 添加延迟任务
    console.log('添加延迟任务...');
    for (let i = 0; i < taskCounts.delayed; i++) {
      const taskId = await scheduler.addTask({
        name: `delayed-${i}`,
        type: 'delayed',
        url: 'http://localhost:3000/test',
        delay: Math.floor(Math.random() * 1000) + 100,
        status: 'active',
      });
      taskIds.push(taskId);
    }

    // 添加周期任务
    console.log('添加周期任务...');
    for (let i = 0; i < taskCounts.periodic; i++) {
      const taskId = await scheduler.addTask({
        name: `periodic-${i}`,
        type: 'periodic',
        url: 'http://localhost:3000/test',
        interval: 1000,
        status: 'active',
      });
      taskIds.push(taskId);
    }

    // 添加cron任务
    console.log('添加cron任务...');
    for (let i = 0; i < taskCounts.cron; i++) {
      const taskId = await scheduler.addTask({
        name: `cron-${i}`,
        type: 'cron',
        url: 'http://localhost:3000/test',
        cronExpression: '*/5 * * * *', // 每5分钟
        status: 'active',
      });
      taskIds.push(taskId);
    }

    metrics.stop();
    metrics.printResults(totalTasks);

    expect(taskIds.length).toBe(totalTasks);
    
    // 清理周期性和cron任务
    console.log('\n清理周期性任务...');
    const periodicAndCronTasks = taskIds.slice(taskCounts.once + taskCounts.delayed);
    for (const taskId of periodicAndCronTasks) {
      await scheduler.deleteTask(taskId);
    }
  }, 180000); // 180秒超时

  it('应该能够在高并发下维持稳定的调度性能', async () => {
    const batchSize = 10000;
    const batchCount = 10;
    const totalTasks = batchSize * batchCount;
    
    console.log(`\n测试持续高并发性能 (${batchCount}批次, 每批${batchSize.toLocaleString()}个任务)...`);
    
    const batchMetrics: number[] = [];

    for (let batch = 0; batch < batchCount; batch++) {
      const batchStartTime = performance.now();
      
      const promises: Promise<string>[] = [];
      for (let i = 0; i < batchSize; i++) {
        promises.push(scheduler.addTask({
          name: `batch-${batch}-task-${i}`,
          type: 'once',
          url: 'http://localhost:3000/test',
          status: 'active',
        }));
      }

      await Promise.all(promises);
      
      const batchDuration = performance.now() - batchStartTime;
      batchMetrics.push(batchDuration);
      
      console.log(`批次 ${batch + 1}/${batchCount}: ${batchDuration.toFixed(2)}ms (${(batchSize / (batchDuration / 1000)).toFixed(2)} 任务/秒)`);
    }

    // 计算性能统计
    const avgBatchTime = batchMetrics.reduce((a, b) => a + b, 0) / batchMetrics.length;
    const maxBatchTime = Math.max(...batchMetrics);
    const minBatchTime = Math.min(...batchMetrics);
    const variance = maxBatchTime - minBatchTime;
    
    console.log(`\n批次性能统计:`);
    console.log(`  平均批次时间: ${avgBatchTime.toFixed(2)}ms`);
    console.log(`  最快批次: ${minBatchTime.toFixed(2)}ms`);
    console.log(`  最慢批次: ${maxBatchTime.toFixed(2)}ms`);
    console.log(`  性能方差: ${variance.toFixed(2)}ms`);
    console.log(`  平均吞吐量: ${(batchSize / (avgBatchTime / 1000)).toFixed(2)} 任务/秒`);

    // 验证性能稳定性 - 最慢批次不应该超过平均值的2倍
    expect(maxBatchTime).toBeLessThan(avgBatchTime * 2);
  }, 300000); // 300秒超时
});

describe('调度延迟精确测试', () => {
  let scheduler: DecentralizedTaskScheduler;
  let repository: MemoryTaskRepository;
  let lock: MemoryDistributedLock;
  let clusterManager: InMemoryClusterManager;
  let logger: SimpleLogger;

  beforeAll(async () => {
    repository = new MemoryTaskRepository();
    lock = new MemoryDistributedLock();
    logger = new SimpleLogger('error'); // 只显示错误日志
    clusterManager = new InMemoryClusterManager('test-node', lock, logger);
    scheduler = new DecentralizedTaskScheduler(repository, lock, logger, clusterManager);
    
    await clusterManager.start();
    await scheduler.start();
  });

  afterAll(async () => {
    await scheduler.stop();
    await clusterManager.stop();
  });

  it('P99调度延迟应该小于10ms', async () => {
    const sampleSize = 10000;
    const latencies: number[] = [];
    
    console.log(`\n精确测量 ${sampleSize.toLocaleString()} 个任务的调度延迟...`);

    for (let i = 0; i < sampleSize; i++) {
      const scheduledTime = performance.now();
      
      await scheduler.addTask({
        name: `latency-precise-${i}`,
        type: 'once',
        url: 'http://localhost:3000/test',
        status: 'active',
      });

      const completedTime = performance.now();
      const latency = completedTime - scheduledTime;
      latencies.push(latency);

      if ((i + 1) % 1000 === 0) {
        console.log(`已测量 ${(i + 1).toLocaleString()} 个样本`);
      }
    }

    // 计算延迟统计
    const sorted = latencies.sort((a, b) => a - b);
    const stats = {
      min: sorted[0],
      max: sorted[sorted.length - 1],
      avg: sorted.reduce((a, b) => a + b, 0) / sorted.length,
      p50: sorted[Math.floor(sorted.length * 0.5)],
      p90: sorted[Math.floor(sorted.length * 0.9)],
      p95: sorted[Math.floor(sorted.length * 0.95)],
      p99: sorted[Math.floor(sorted.length * 0.99)],
    };

    console.log(`\n调度延迟统计:`);
    console.log(`  最小值: ${stats.min?.toFixed(4)}ms`);
    console.log(`  最大值: ${stats.max?.toFixed(4)}ms`);
    console.log(`  平均值: ${stats.avg?.toFixed(4)}ms`);
    console.log(`  P50: ${stats.p50?.toFixed(4)}ms`);
    console.log(`  P90: ${stats.p90?.toFixed(4)}ms`);
    console.log(`  P95: ${stats.p95?.toFixed(4)}ms`);
    console.log(`  P99: ${stats.p99?.toFixed(4)}ms`);

    // 核心验证：P99延迟必须小于10ms
    expect(stats.p99).toBeDefined();
    if (stats.p99) {
      expect(stats.p99).toBeLessThan(10);
      console.log(`\n✓ P99调度延迟验证通过: ${stats.p99.toFixed(4)}ms < 10ms`);
    }
  }, 120000);
});
