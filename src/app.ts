import { Elysia } from 'elysia';
import { createApiServer } from './api/server';
import { DecentralizedTaskScheduler } from './core/decentralized_scheduler';
import { InMemoryClusterManager } from './core/cluster_manager';
import { createTaskRepository } from './persistence/task_repository';
import { SqliteExecutionRepository } from './persistence/sqlite_execution_repository';
import { createDistributedLock } from './common/distributed_lock';
import { HighPerformanceLogger } from './common/logger';
import { HashSlotManager } from './common/hash_slot_manager';
import { RaftNode, type RaftConfig } from './core/raft_node';
import { TaskSyncManager } from './common/task_sync_manager';
import { NodeCommunicator, loadClusterConfigFromFile, loadClusterConfigFromEnv } from './common/node_communicator';
import { v4 as uuidv4 } from 'uuid';
import Redis from 'ioredis';

/**
 * 部署模式
 */
export type DeploymentMode = 'standalone' | 'cluster';

/**
 * 应用配置接口
 */
export interface AppConfig {
  // 部署模式配置
  mode: DeploymentMode;                    // 部署模式：standalone 或 cluster
  nodeId?: string;                         // 节点ID（集群模式必需）
  
  // 基础配置
  environment: 'development' | 'production' | 'test';
  port: number;
  maxConcurrentTasks: number;
  
  // 存储配置
  repositoryType: 'memory' | 'file' | 'mysql' | 'sqlite';
  lockType: 'memory' | 'redis';
  fileRepositoryPath: string;
  sqliteDbPath: string;                      // SQLite 数据库路径
  executionRepositoryPath: string;           // 执行日志存储路径
  executionDbPath: string;                   // 执行日志 SQLite 数据库路径
  mysqlConnection?: any;
  redisUrl?: string;
  
  // 集群配置（仅集群模式）
  clusterConfigPath?: string;              // 集群配置文件路径
  raftPort?: number;                       // Raft RPC 端口
  enableRaft?: boolean;                    // 是否启用 Raft
  
  // 日志配置
  logLevel: 'debug' | 'info' | 'warn' | 'error';
}

// 默认配置
const defaultConfig: AppConfig = {
  mode: 'standalone', // 默认单机模式
  environment: (process.env.NODE_ENV as 'development' | 'production' | 'test') || 'development',
  port: parseInt(process.env.PORT || '3000', 10),
  maxConcurrentTasks: parseInt(process.env.MAX_CONCURRENT_TASKS || '1000', 10),
  repositoryType: process.env.REPOSITORY_TYPE as 'memory' | 'file' | 'mysql' | 'sqlite' || 'sqlite',
  lockType: process.env.LOCK_TYPE as 'memory' | 'redis' || 'memory',
  fileRepositoryPath: process.env.FILE_REPOSITORY_PATH || './data/tasks.json',
  sqliteDbPath: process.env.SQLITE_DB_PATH || './data/tasks.sqlite',
  executionRepositoryPath: process.env.EXECUTION_REPOSITORY_PATH || './data/executions.json',
  executionDbPath: process.env.EXECUTION_DB_PATH || './data/executions.sqlite',
  logLevel: (process.env.LOG_LEVEL as 'debug' | 'info' | 'warn' | 'error') || 'info',
  enableRaft: process.env.ENABLE_RAFT === 'true',
  raftPort: parseInt(process.env.RAFT_PORT || '3100', 10),
  clusterConfigPath: process.env.CLUSTER_CONFIG_PATH,
  nodeId: process.env.NODE_ID
};

// 应用类
export class TaskSchedulerApp {
  private config: AppConfig;
  private logger: HighPerformanceLogger;
  private app: Elysia | null = null;
  private scheduler: DecentralizedTaskScheduler | null = null;
  private clusterManager: InMemoryClusterManager | null = null;
  private nodeId: string;
  
  // 集群模式组件
  private raftNode: RaftNode | null = null;
  private hashSlotManager: HashSlotManager | null = null;
  private taskSyncManager: TaskSyncManager | null = null;
  private nodeCommunicator: NodeCommunicator | null = null;

  constructor(config: Partial<AppConfig> = {}) {
    // 合并配置
    this.config = { ...defaultConfig, ...config };
    
    // 生成或使用提供的节点ID
    this.nodeId = this.config.nodeId || `node-${uuidv4().substring(0, 8)}`;
    
    this.logger = new HighPerformanceLogger();
    this.logger.setLevel(this.config.logLevel);
    
    // 验证集群模式配置
    if (this.config.mode === 'cluster') {
      if (!this.config.clusterConfigPath) {
        throw new Error('Cluster mode requires clusterConfigPath to be specified');
      }
      if (!this.config.nodeId) {
        throw new Error('Cluster mode requires nodeId to be specified');
      }
    }
  }

  // 初始化应用
  async initialize(): Promise<void> {
    this.logger.log('info', 'Initializing task scheduler application', {
      mode: this.config.mode,
      environment: this.config.environment,
      nodeId: this.nodeId
    });

    try {
      if (this.config.mode === 'cluster') {
        await this.initializeClusterMode();
      } else {
        await this.initializeStandaloneMode();
      }
    } catch (error) {
      this.logger.log('error', 'Failed to initialize application', {
        error: error instanceof Error ? error.message : String(error)
      });
      throw error;
    }
  }
  
  /**
   * 初始化单机模式
   */
  private async initializeStandaloneMode(): Promise<void> {
    this.logger.log('info', '🚀 Initializing in STANDALONE mode');

    // 1. 创建分布式锁
    const lock = await this.createLock();

    // 2. 创建集群管理器
    this.clusterManager = new InMemoryClusterManager(this.nodeId, lock, this.logger);
    await this.clusterManager.start();

    // 3. 创建任务仓库
    const repository = await this.createRepository();

    // 4. 创建执行日志仓库
    const executionRepository = new SqliteExecutionRepository(this.config.executionDbPath);
    this.logger.log('info', 'Created SQLite execution repository', {
      path: this.config.executionDbPath
    });

    // 5. 创建任务调度器
    this.scheduler = new DecentralizedTaskScheduler(
      repository,
      lock,
      this.logger,
      this.clusterManager,
      executionRepository
    );
    this.scheduler.setMaxConcurrentTasks(this.config.maxConcurrentTasks);
    await this.scheduler.start();

    // 6. 创建API服务器
    this.app = createApiServer(
      this.scheduler,
      this.clusterManager,
      this.logger,
      executionRepository
    );
    
    this.logger.log('info', '✅ Standalone mode initialized successfully');
  }
  
  /**
   * 初始化集群模式
   */
  private async initializeClusterMode(): Promise<void> {
    this.logger.log('info', '🚀 Initializing in CLUSTER mode with Raft + Hash Slots');

    // 1. 加载集群配置
    const clusterConfig = await this.loadClusterConfig();
    
    // 2. 创建节点通信器
    this.nodeCommunicator = new NodeCommunicator(this.nodeId, this.logger);
    this.nodeCommunicator.loadClusterConfig(clusterConfig);
    
    // 3. 创建哈希槽管理器
    this.hashSlotManager = new HashSlotManager(this.logger);
    
    // 4. 创建 Raft 节点
    if (this.config.enableRaft) {
      const peerIds = this.nodeCommunicator.getPeerIds();
      const raftConfig: RaftConfig = {
        nodeId: this.nodeId,
        electionTimeoutMin: 150,
        electionTimeoutMax: 300,
        heartbeatInterval: 100,
        peers: peerIds
      };
      
      this.raftNode = new RaftNode(raftConfig, this.logger);
      
      // 设置 RPC 处理器
      this.raftNode.setRPCHandlers(
        (peerId, request) => this.nodeCommunicator!.sendVoteRequest(peerId, request),
        (peerId, request) => this.nodeCommunicator!.sendAppendEntries(peerId, request)
      );
      
      this.raftNode.start();
      this.logger.log('info', '✅ Raft node started');
    }
    
    // 5. 创建任务仓库
    const repository = await this.createRepository();
    
    // 6. 创建任务同步管理器（如果启用了 Raft）
    if (this.raftNode) {
      this.taskSyncManager = new TaskSyncManager(
        this.raftNode,
        repository,
        this.logger
      );
      this.logger.log('info', '✅ Task sync manager initialized');
    }
    
    // 7. 创建分布式锁
    const lock = await this.createLock();

    // 8. 创建集群管理器
    this.clusterManager = new InMemoryClusterManager(this.nodeId, lock, this.logger);
    await this.clusterManager.start();

    // 9. 创建执行日志仓库
    const executionRepository = new SqliteExecutionRepository(this.config.executionDbPath);
    this.logger.log('info', 'Created SQLite execution repository', {
      path: this.config.executionDbPath
    });

    // 10. 创建任务调度器
    this.scheduler = new DecentralizedTaskScheduler(
      repository,
      lock,
      this.logger,
      this.clusterManager,
      executionRepository
    );
    this.scheduler.setMaxConcurrentTasks(this.config.maxConcurrentTasks);
    await this.scheduler.start();

    // 11. 初始化哈希槽分配
    const allNodeIds = [this.nodeId, ...this.nodeCommunicator.getPeerIds()];
    this.hashSlotManager.rebalanceSlots(allNodeIds);
    this.logger.log('info', '✅ Hash slots rebalanced', {
      totalNodes: allNodeIds.length,
      localSlots: this.hashSlotManager.getNodeSlots(this.nodeId).length
    });

    // 12. 创建API服务器（包含 Raft 端点）
    this.app = createApiServer(
      this.scheduler,
      this.clusterManager,
      this.logger,
      executionRepository
    );
    
    this.logger.log('info', '✅ Cluster mode initialized successfully');
  }
  
  /**
   * 加载集群配置
   */
  private async loadClusterConfig(): Promise<any> {
    // 优先从配置文件加载
    if (this.config.clusterConfigPath) {
      try {
        const config = await loadClusterConfigFromFile(this.config.clusterConfigPath);
        this.logger.log('info', 'Cluster config loaded from file', {
          path: this.config.clusterConfigPath,
          nodeCount: config.nodes.length
        });
        return config;
      } catch (error) {
        this.logger.log('error', 'Failed to load cluster config from file', {
          path: this.config.clusterConfigPath,
          error: error instanceof Error ? error.message : String(error)
        });
        throw error;
      }
    }
    
    // 尝试从环境变量加载
    const envConfig = loadClusterConfigFromEnv();
    if (envConfig) {
      this.logger.log('info', 'Cluster config loaded from environment variables');
      return envConfig;
    }
    
    throw new Error('No cluster configuration found. Please provide clusterConfigPath or set CLUSTER_NODES environment variable.');
  }

  // 启动应用
  async start(): Promise<void> {
    if (!this.app) {
      throw new Error('Application not initialized. Call initialize() first.');
    }

    this.app.listen(this.config.port, () => {
      this.logger.log('info', `Task scheduler API server started on port ${this.config.port}`);
    });

    // 处理进程退出信号
    this.setupGracefulShutdown();
  }

  // 创建分布式锁（实现降级策略）
  private async createLock(): Promise<any> {
    try {
      if (this.config.lockType === 'redis' && this.config.redisUrl) {
        try {
          const redisClient = new Redis(this.config.redisUrl);
          // 测试连接
          await redisClient.ping();
          this.logger.log('info', 'Using Redis distributed lock');
          return await createDistributedLock('redis', { redisClient });
        } catch (redisError) {
          this.logger.log('warn', 'Failed to connect to Redis, falling back to memory lock', {
            error: redisError instanceof Error ? redisError.message : String(redisError)
          });
          // 降级到内存锁
        }
      }
      
      this.logger.log('info', 'Using in-memory distributed lock');
      return await createDistributedLock('memory');
    } catch (error) {
      this.logger.log('error', 'Failed to create distributed lock', {
        error: error instanceof Error ? error.message : String(error)
      });
      // 确保返回一个内存锁作为最后的降级方案
      return await createDistributedLock('memory');
    }
  }

  // 创建任务仓库（实现降级策略和本地文件+内存缓存方案）
  private async createRepository(): Promise<any> {
    try {
      // 优先使用配置的仓库类型
      switch (this.config.repositoryType) {
        case 'sqlite':
          this.logger.log('info', 'Using SQLite task repository');
          return await createTaskRepository('sqlite', { dbPath: this.config.sqliteDbPath });
          
        case 'mysql':
          try {
            if (this.config.mysqlConnection) {
              this.logger.log('info', 'Using MySQL task repository');
              return await createTaskRepository('mysql', { connection: this.config.mysqlConnection });
            }
          } catch (mysqlError) {
            this.logger.log('warn', 'Failed to initialize MySQL repository, falling back to SQLite repository', {
              error: mysqlError instanceof Error ? mysqlError.message : String(mysqlError)
            });
            // 降级到 SQLite 仓库
          }
          // 如果没有MySQL连接配置，使用 SQLite 仓库
          this.logger.log('info', 'Using SQLite task repository (fallback)');
          return await createTaskRepository('sqlite', { dbPath: this.config.sqliteDbPath });
          
        case 'file':
          this.logger.log('info', 'Using file task repository');
          return await createTaskRepository('file', { filePath: this.config.fileRepositoryPath });
          
        case 'memory':
          this.logger.log('info', 'Using memory task repository');
          return await createTaskRepository('memory');
          
        default:
          this.logger.log('info', 'Using SQLite task repository (default)');
          return await createTaskRepository('sqlite', { dbPath: this.config.sqliteDbPath });
      }
    } catch (error) {
      this.logger.log('error', 'Failed to create task repository', {
        error: error instanceof Error ? error.message : String(error)
      });
      // 确保返回一个内存仓库作为最后的降级方案
      return await createTaskRepository('memory');
    }
  }

  // 设置优雅关闭
  private setupGracefulShutdown(): void {
    const shutdown = async () => {
      await this.shutdown();
    };

    // 监听终止信号
    process.on('SIGINT', shutdown);
    process.on('SIGTERM', shutdown);
    process.on('SIGQUIT', shutdown);
  }

  // 优雅关闭应用
  async shutdown(): Promise<void> {
    this.logger.log('info', 'Shutting down application...');
    
    if (this.scheduler) {
      await this.scheduler.stop().catch(err => {
        this.logger.log('error', 'Failed to stop scheduler', { error: err instanceof Error ? err.message : String(err) });
      });
    }
    
    if (this.clusterManager) {
      await this.clusterManager.stop().catch(err => {
        this.logger.log('error', 'Failed to stop cluster manager', { error: err instanceof Error ? err.message : String(err) });
      });
    }
    
    this.logger.destroy();
  }

  // 获取应用状态
  getStatus(): any {
    if (!this.scheduler) {
      return { status: 'not_initialized' };
    }

    const schedulerStatus = this.scheduler.getStatus();
    const baseStatus = {
      status: 'running',
      mode: this.config.mode,
      nodeId: this.nodeId,
      environment: this.config.environment,
      port: this.config.port,
      ...schedulerStatus
    };
    
    // 如果是集群模式，添加集群相关信息
    if (this.config.mode === 'cluster') {
      return {
        ...baseStatus,
        raft: this.raftNode ? this.raftNode.getStats() : null,
        hashSlots: this.hashSlotManager ? this.hashSlotManager.getStats() : null
      };
    }
    
    return baseStatus;
  }
}

// 导出工厂函数
export async function createApp(config?: Partial<AppConfig>): Promise<TaskSchedulerApp> {
  const app = new TaskSchedulerApp(config);
  await app.initialize();
  return app;
}