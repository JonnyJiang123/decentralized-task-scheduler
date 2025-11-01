// 分布式锁接口
export interface DistributedLock {
  acquire(key: string, timeoutMs?: number): Promise<boolean>;
  release(key: string): Promise<void>;
  isAcquired(key: string): Promise<boolean>;
  renew(key: string, timeoutMs: number): Promise<void>;
}

// 内存分布式锁实现（开发环境用）
export class MemoryDistributedLock implements DistributedLock {
  private locks: Map<string, { timestamp: number, owner: string }> = new Map();
  private ownerId = Math.random().toString(36).substr(2, 9);

  async acquire(key: string, timeoutMs: number = 30000): Promise<boolean> {
    const now = Date.now();
    const lockInfo = this.locks.get(key);
    
    // 如果锁不存在或者已过期，则获取锁
    if (!lockInfo || lockInfo.timestamp + timeoutMs < now) {
      this.locks.set(key, { timestamp: now, owner: this.ownerId });
      return true;
    }
    
    return false;
  }

  async release(key: string): Promise<void> {
    const lockInfo = this.locks.get(key);
    if (lockInfo && lockInfo.owner === this.ownerId) {
      this.locks.delete(key);
    }
  }

  async isAcquired(key: string): Promise<boolean> {
    const lockInfo = this.locks.get(key);
    if (!lockInfo) {
      return false;
    }
    
    // 检查锁是否已过期
    return lockInfo.timestamp + 30000 >= Date.now();
  }
  
  async renew(key: string, timeoutMs: number = 30000): Promise<void> {
    const lockInfo = this.locks.get(key);
    if (lockInfo && lockInfo.owner === this.ownerId) {
      // 更新锁的时间戳，表示续约成功
      lockInfo.timestamp = Date.now();
    } else {
      throw new Error(`Cannot renew lock: ${key} (not owned by this instance)`);
    }
  }
}

// Redis分布式锁实现（生产环境用）
export class RedisDistributedLock implements DistributedLock {
  private redisClient: any;
  private ownerId = Math.random().toString(36).substr(2, 9);

  constructor(redisClient: any) {
    this.redisClient = redisClient;
  }

  async acquire(key: string, timeoutMs: number = 30000): Promise<boolean> {
    const now = Date.now();
    const expiry = now + timeoutMs;
    
    // 使用SETNX命令尝试获取锁
    const result = await this.redisClient.setnx(`lock:${key}`, JSON.stringify({
      owner: this.ownerId,
      expiry
    }));
    
    if (result === 1) {
      // 成功获取锁
      return true;
    }
    
    // 检查锁是否已过期
    const lockValue = await this.redisClient.get(`lock:${key}`);
    if (lockValue) {
      try {
        const lockInfo = JSON.parse(lockValue);
        if (lockInfo.expiry < now) {
          // 锁已过期，尝试使用GETSET命令获取锁
          const oldValue = await this.redisClient.getset(`lock:${key}`, JSON.stringify({
            owner: this.ownerId,
            expiry
          }));
          
          // 确保没有其他进程同时获取了锁
          if (oldValue === lockValue) {
            return true;
          }
        }
      } catch (err) {
        console.error('Failed to parse lock value:', err);
      }
    }
    
    return false;
  }

  async release(key: string): Promise<void> {
    const lockValue = await this.redisClient.get(`lock:${key}`);
    if (lockValue) {
      try {
        const lockInfo = JSON.parse(lockValue);
        if (lockInfo.owner === this.ownerId) {
          await this.redisClient.del(`lock:${key}`);
        }
      } catch (err) {
        console.error('Failed to parse lock value during release:', err);
      }
    }
  }

  async isAcquired(key: string): Promise<boolean> {
    const lockValue = await this.redisClient.get(`lock:${key}`);
    if (!lockValue) {
      return false;
    }
    
    try {
      const lockInfo = JSON.parse(lockValue);
      return lockInfo.expiry >= Date.now();
    } catch (err) {
      console.error('Failed to parse lock value during check:', err);
      return false;
    }
  }
  
  async renew(key: string, timeoutMs: number = 30000): Promise<void> {
    const lockValue = await this.redisClient.get(`lock:${key}`);
    if (lockValue) {
      try {
        const lockInfo = JSON.parse(lockValue);
        if (lockInfo.owner === this.ownerId) {
          // 更新锁的过期时间，表示续约成功
          const now = Date.now();
          await this.redisClient.set(`lock:${key}`, JSON.stringify({
            ...lockInfo,
            expiry: now + timeoutMs
          }));
        } else {
          throw new Error(`Cannot renew lock: ${key} (not owned by this instance)`);
        }
      } catch (err) {
        console.error('Failed to parse lock value during renewal:', err);
        throw err;
      }
    } else {
      throw new Error(`Cannot renew lock: ${key} (lock not found)`);
    }
  }
}

// 创建分布式锁工厂函数
export async function createDistributedLock(type: 'memory' | 'redis', options?: any): Promise<DistributedLock> {
  switch (type) {
    case 'memory':
      return new MemoryDistributedLock();
    case 'redis':
      if (!options?.redisClient) {
        throw new Error('Redis client is required for redis lock');
      }
      return new RedisDistributedLock(options.redisClient);
    default:
      throw new Error(`Unsupported lock type: ${type}`);
  }
}