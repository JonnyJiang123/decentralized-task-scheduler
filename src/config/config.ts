/**
 * 系统配置管理
 * 集中管理所有配置项
 */

export interface SystemConfig {
  // 服务配置
  server: {
    port: number;
    host: string;
    corsEnabled: boolean;
  };

  // 调度器配置
  scheduler: {
    scanIntervalMs: number; // 任务扫描间隔
    maxConcurrentTasks: number; // 最大并发任务数
    taskExecutionTimeoutMs: number; // 任务执行超时
    heartbeatIntervalMs: number; // 心跳间隔
  };

  // 集群配置
  cluster: {
    nodeId?: string; // 节点ID，如果未提供则自动生成
    workerExpiryTimeoutMs: number; // worker过期时间
    leaderElectionIntervalMs: number; // leader选举间隔
    lockRenewalIntervalMs: number; // 锁续约间隔
    configPath?: string; // 集群配置文件路径
    enableRaft?: boolean; // 是否启用Raft协议
    raftPort?: number; // Raft RPC端口
  };

  // 存储配置
  storage: {
    type: 'memory' | 'file' | 'mysql'; // 存储类型
    fileStorage?: {
      dataDir: string;
    };
    mysqlStorage?: {
      host: string;
      port: number;
      user: string;
      password: string;
      database: string;
    };
  };

  // 分布式锁配置
  lock: {
    type: 'memory' | 'redis';
    redis?: {
      host: string;
      port: number;
      password?: string;
      db?: number;
    };
  };

  // 日志配置
  logging: {
    level: 'info' | 'warn' | 'error' | 'debug' | 'off';
    enableBatching: boolean; // 是否启用批量日志
    batchSize?: number; // 批量日志大小
  };

  // 性能配置
  performance: {
    taskAssignerType: 'consistent-hash' | 'load-balanced';
    virtualNodeCount?: number; // 一致性哈希虚拟节点数
  };
}

// 默认配置
const defaultConfig: SystemConfig = {
  server: {
    port: 3000,
    host: '0.0.0.0',
    corsEnabled: true,
  },

  scheduler: {
    scanIntervalMs: 10, // 10ms扫描一次，确保低延迟
    maxConcurrentTasks: 1000,
    taskExecutionTimeoutMs: 30000,
    heartbeatIntervalMs: 5000,
  },

  cluster: {
    workerExpiryTimeoutMs: 30000,
    leaderElectionIntervalMs: 30000,
    lockRenewalIntervalMs: 45000,
    enableRaft: false,
  },

  storage: {
    type: 'memory',
  },

  lock: {
    type: 'memory',
  },

  logging: {
    level: 'info',
    enableBatching: true,
    batchSize: 1000,
  },

  performance: {
    taskAssignerType: 'consistent-hash',
    virtualNodeCount: 150,
  },
};

// 配置管理类
export class ConfigManager {
  private config: SystemConfig;

  constructor(customConfig?: Partial<SystemConfig>) {
    this.config = this.mergeConfig(defaultConfig, customConfig || {});
  }

  get(): SystemConfig {
    return { ...this.config };
  }

  getServer(): SystemConfig['server'] {
    return { ...this.config.server };
  }

  getScheduler(): SystemConfig['scheduler'] {
    return { ...this.config.scheduler };
  }

  getCluster(): SystemConfig['cluster'] {
    return { ...this.config.cluster };
  }

  getStorage(): SystemConfig['storage'] {
    return { ...this.config.storage };
  }

  getLock(): SystemConfig['lock'] {
    return { ...this.config.lock };
  }

  getLogging(): SystemConfig['logging'] {
    return { ...this.config.logging };
  }

  getPerformance(): SystemConfig['performance'] {
    return { ...this.config.performance };
  }

  update(partial: Partial<SystemConfig>): void {
    this.config = this.mergeConfig(this.config, partial);
  }

  private mergeConfig(base: SystemConfig, override: Partial<SystemConfig>): SystemConfig {
    return {
      server: { ...base.server, ...override.server },
      scheduler: { ...base.scheduler, ...override.scheduler },
      cluster: { ...base.cluster, ...override.cluster },
      storage: { ...base.storage, ...override.storage },
      lock: { ...base.lock, ...override.lock },
      logging: { ...base.logging, ...override.logging },
      performance: { ...base.performance, ...override.performance },
    };
  }

  /**
   * 从环境变量加载配置
   */
  static fromEnv(): ConfigManager {
    const config: Partial<SystemConfig> = {};

    // 服务配置
    if (process.env.PORT) {
      config.server = { 
        ...(config.server || {}), 
        port: parseInt(process.env.PORT) 
      };
    }
    if (process.env.HOST) {
      config.server = { 
        ...(config.server || {}), 
        host: process.env.HOST 
      };
    }

    // 存储配置
    if (process.env.STORAGE_TYPE) {
      config.storage = { 
        type: process.env.STORAGE_TYPE as 'memory' | 'file' | 'mysql' 
      };
    }
    if (process.env.DATA_DIR) {
      config.storage = {
        ...(config.storage || {}),
        fileStorage: { dataDir: process.env.DATA_DIR }
      };
    }

    // 分布式锁配置
    if (process.env.LOCK_TYPE) {
      config.lock = { 
        type: process.env.LOCK_TYPE as 'memory' | 'redis' 
      };
    }
    if (process.env.REDIS_HOST && process.env.REDIS_PORT) {
      config.lock = {
        ...(config.lock || {}),
        redis: {
          host: process.env.REDIS_HOST,
          port: parseInt(process.env.REDIS_PORT),
          password: process.env.REDIS_PASSWORD,
          db: process.env.REDIS_DB ? parseInt(process.env.REDIS_DB) : 0,
        }
      };
    }

    // 日志配置
    if (process.env.LOG_LEVEL) {
      config.logging = {
        ...(config.logging || {}),
        level: process.env.LOG_LEVEL as 'info' | 'warn' | 'error' | 'debug' | 'off'
      };
    }

    // 节点ID
    if (process.env.NODE_ID) {
      config.cluster = {
        ...(config.cluster || {}),
        nodeId: process.env.NODE_ID
      };
    }

    return new ConfigManager(config);
  }

  /**
   * 从JSON文件加载配置
   */
  static async fromFile(filePath: string): Promise<ConfigManager> {
    try {
      const fileContent = await Bun.file(filePath).text();
      const config = JSON.parse(fileContent) as Partial<SystemConfig>;
      return new ConfigManager(config);
    } catch (error) {
      console.error(`Failed to load config from ${filePath}:`, error);
      throw error;
    }
  }

  /**
   * 保存配置到JSON文件
   */
  async saveToFile(filePath: string): Promise<void> {
    try {
      await Bun.write(filePath, JSON.stringify(this.config, null, 2));
    } catch (error) {
      console.error(`Failed to save config to ${filePath}:`, error);
      throw error;
    }
  }

  /**
   * 验证配置
   */
  validate(): { valid: boolean; errors: string[] } {
    const errors: string[] = [];

    // 验证端口范围
    if (this.config.server.port < 1 || this.config.server.port > 65535) {
      errors.push(`Invalid server port: ${this.config.server.port}`);
    }

    // 验证扫描间隔
    if (this.config.scheduler.scanIntervalMs < 1) {
      errors.push(`Scan interval must be at least 1ms`);
    }

    // 验证最大并发任务数
    if (this.config.scheduler.maxConcurrentTasks < 1) {
      errors.push(`Max concurrent tasks must be at least 1`);
    }

    // 验证存储配置
    if (this.config.storage.type === 'file' && !this.config.storage.fileStorage) {
      errors.push(`File storage requires fileStorage configuration`);
    }
    if (this.config.storage.type === 'mysql' && !this.config.storage.mysqlStorage) {
      errors.push(`MySQL storage requires mysqlStorage configuration`);
    }

    // 验证锁配置
    if (this.config.lock.type === 'redis' && !this.config.lock.redis) {
      errors.push(`Redis lock requires redis configuration`);
    }

    return {
      valid: errors.length === 0,
      errors
    };
  }
}

// 导出默认配置实例
export const defaultConfigManager = new ConfigManager();
