import type { ClusterManager, WorkerNode, Logger } from './interfaces';
import type { DistributedLock } from '../common/distributed_lock';

// 集群管理器实现
export class InMemoryClusterManager implements ClusterManager {
  private workers: Map<string, WorkerNode> = new Map();
  private lock: DistributedLock;
  private logger: Logger;
  private leaderNodeId: string | null = null;
  private leaderElectionInterval: NodeJS.Timeout | null = null;
  private workerExpiryTimeout = 30000; // 工作节点过期时间（毫秒）
  private cleanupInterval: NodeJS.Timeout | null = null;
  private nodeId: string;

  constructor(nodeId: string, lock: DistributedLock, logger: Logger) {
    this.nodeId = nodeId;
    this.lock = lock;
    this.logger = logger;
  }

  async start(): Promise<void> {
    // 启动清理过期工作节点的任务
    this.cleanupInterval = setInterval(() => this.cleanupExpiredWorkers(), 10000);
    
    // 开始领导节点选举
    this.startLeaderElection();
    
    this.logger.log('info', 'Cluster manager started', { nodeId: this.nodeId });
  }

  async stop(): Promise<void> {
    // 清理定时器
    if (this.cleanupInterval) {
      clearInterval(this.cleanupInterval);
      this.cleanupInterval = null;
    }
    
    if (this.leaderElectionInterval) {
      clearInterval(this.leaderElectionInterval);
      this.leaderElectionInterval = null;
    }
    
    // 释放领导节点锁
    if (this.isLeader()) {
      await this.lock.release('leader-lock').catch(err => {
        this.logger.log('error', 'Failed to release leader lock during shutdown', { error: err instanceof Error ? err.message : String(err) });
      });
    }
    
    this.logger.log('info', 'Cluster manager stopped', { nodeId: this.nodeId });
  }

  private startLeaderElection(): void {
    // 立即尝试选举
    this.tryElection();
    
    // 定期尝试选举
    this.leaderElectionInterval = setInterval(() => this.tryElection(), 30000);
  }

  private async tryElection(): Promise<void> {
    try {
      // 尝试获取领导节点锁
      const isLeader = await this.lock.acquire('leader-lock', 60000);
      
      if (isLeader) {
        // 成为领导节点
        this.leaderNodeId = this.nodeId;
        this.logger.log('info', 'Became leader node', { nodeId: this.nodeId });
        
        // 设置定时器，定期续约锁
        this.scheduleLockRenewal();
      } else if (!this.leaderNodeId) {
        // 没有领导节点，尝试查询其他节点
        this.logger.log('info', 'Leader election in progress, waiting...', { nodeId: this.nodeId });
      }
    } catch (err) {
      this.logger.log('error', 'Failed to participate in leader election', { 
        nodeId: this.nodeId, 
        error: err instanceof Error ? err.message : String(err) 
      });
    }
  }

  private scheduleLockRenewal(): void {
    // 每45秒续约一次锁（锁的过期时间是60秒）
    const renewalInterval = setInterval(async () => {
      if (!this.isLeader()) {
        clearInterval(renewalInterval);
        return;
      }
      
      try {
        await this.lock.renew('leader-lock', 60000);
        this.logger.log('debug', 'Leader lock renewed', { nodeId: this.nodeId });
      } catch (err) {
        this.logger.log('error', 'Failed to renew leader lock', { 
          nodeId: this.nodeId, 
          error: err instanceof Error ? err.message : String(err) 
        });
        
        // 如果续约失败，放弃领导节点身份
        this.leaderNodeId = null;
        clearInterval(renewalInterval);
      }
    }, 45000);
  }

  async registerWorker(worker: WorkerNode): Promise<void> {
    this.workers.set(worker.id, worker);
    this.logger.log('info', 'Worker registered', { workerId: worker.id });
  }

  async unregisterWorker(workerId: string): Promise<void> {
    this.workers.delete(workerId);
    this.logger.log('info', 'Worker unregistered', { workerId });
  }

  async updateWorkerStatus(workerId: string, statusUpdate: Partial<WorkerNode>): Promise<void> {
    const worker = this.workers.get(workerId);
    if (!worker) {
      throw new Error(`Worker ${workerId} not found`);
    }
    
    // 合并更新
    const updatedWorker = {
      ...worker,
      ...statusUpdate,
      // 确保lastHeartbeat被更新
      lastHeartbeat: statusUpdate.lastHeartbeat || worker.lastHeartbeat
    };
    
    this.workers.set(workerId, updatedWorker);
  }

  async getAllWorkers(): Promise<WorkerNode[]> {
    return Array.from(this.workers.values());
  }

  async getWorkerById(workerId: string): Promise<WorkerNode | null> {
    return this.workers.get(workerId) || null;
  }

  async getHealthyWorkers(): Promise<WorkerNode[]> {
    const now = Date.now();
    return Array.from(this.workers.values()).filter(worker => 
      worker.status === 'online' && 
      (now - worker.lastHeartbeat) < this.workerExpiryTimeout
    );
  }

  async getLeastLoadedWorker(): Promise<WorkerNode | null> {
    const healthyWorkers = await this.getHealthyWorkers();
    if (healthyWorkers.length === 0) {
      return null;
    }
    
    // 找到负载最低的工作节点
    return healthyWorkers.reduce((leastLoaded, current) => 
      current.load < leastLoaded.load ? current : leastLoaded
    );
  }

  private async cleanupExpiredWorkers(): Promise<void> {
    const now = Date.now();
    const expiredWorkers = Array.from(this.workers.values())
      .filter(worker => (now - worker.lastHeartbeat) >= this.workerExpiryTimeout);
    
    for (const worker of expiredWorkers) {
      this.workers.delete(worker.id);
      this.logger.log('info', 'Cleaned up expired worker', { workerId: worker.id });
    }
  }

  isLeader(): boolean {
    return this.leaderNodeId === this.nodeId;
  }

  getLeaderNodeId(): string | null {
    return this.leaderNodeId;
  }

  // 实现ClusterManager接口的方法
  async getWorkers(): Promise<WorkerNode[]> {
    return this.getAllWorkers();
  }

  async getAvailableWorkers(): Promise<WorkerNode[]> {
    return this.getHealthyWorkers();
  }

  async assignTask(taskId: string): Promise<string | null> {
    const worker = await this.allocateTask(taskId);
    return worker ? worker.id : null;
  }

  // 分布式任务分配 - 选择合适的工作节点执行任务
  async allocateTask(taskId: string): Promise<WorkerNode | null> {
    // 简单的轮询策略
    const healthyWorkers = await this.getHealthyWorkers();
    if (healthyWorkers.length === 0) {
      return null;
    }
    
    // 使用任务ID的哈希值来确定选择哪个工作节点，确保相同任务总是分配给相同节点
    const hash = this.stringToHash(taskId);
    const index = Math.abs(hash) % healthyWorkers.length;
    
    return healthyWorkers[index] || null;
  }

  // 简单的字符串哈希函数
  private stringToHash(str: string): number {
    let hash = 0;
    if (str.length === 0) return hash;
    for (let i = 0; i < str.length; i++) {
      const char = str.charCodeAt(i);
      hash = ((hash << 5) - hash) + char;
      hash = hash & hash; // Convert to 32bit integer
    }
    return hash;
  }

  // 集群统计信息
  async getClusterStats(): Promise<{ totalWorkers: number; healthyWorkers: number; averageLoad: number; leaderNode: string | null }> {
    const allWorkers = await this.getAllWorkers();
    const healthyWorkers = await this.getHealthyWorkers();
    
    const totalLoad = healthyWorkers.reduce((sum, worker) => sum + worker.load, 0);
    const averageLoad = healthyWorkers.length > 0 ? totalLoad / healthyWorkers.length : 0;
    
    return {
      totalWorkers: allWorkers.length,
      healthyWorkers: healthyWorkers.length,
      averageLoad: Math.round(averageLoad * 100) / 100,
      leaderNode: this.getLeaderNodeId()
    };
  }

  // 配置工作节点过期时间
  setWorkerExpiryTimeout(timeout: number): void {
    this.workerExpiryTimeout = timeout;
    this.logger.log('info', 'Worker expiry timeout updated', { timeout });
  }
}