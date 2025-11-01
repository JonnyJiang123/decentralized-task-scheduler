import type { LogLevel, Logger } from '../core/interfaces';

// 高性能日志记录器 - 支持批量日志和不同级别
export class HighPerformanceLogger implements Logger {
  private logLevel: LogLevel = 'info'; // 默认日志级别
  private logBuffer: string[] = [];
  private flushInterval: NodeJS.Timeout | null = null;
  private batchSize = 1000;
  private droppedLogs = 0;
  private maxBufferSize = 10000;

  constructor() {
    // 每100ms批量刷新一次日志
    this.flushInterval = setInterval(() => {
      this.flush();
    }, 100);
  }

  setLevel(level: LogLevel): void {
    this.logLevel = level;
  }

  log(level: LogLevel, message: string, metadata?: Record<string, any>): void {
    // 根据日志级别过滤
    if (this.logLevel === 'off') return;
    if (this.logLevel === 'error' && level !== 'error') return;
    if (this.logLevel === 'warn' && !['error', 'warn'].includes(level)) return;
    if (this.logLevel === 'info' && !['error', 'warn', 'info'].includes(level)) return;

    const timestamp = new Date().toISOString();
    const metadataStr = metadata ? ` ${JSON.stringify(metadata)}` : '';
    const logEntry = `[${timestamp}] [${level.toUpperCase()}] ${message}${metadataStr}`;

    // 批量收集日志，减少console.log调用
    if (this.logBuffer.length < this.maxBufferSize) {
      this.logBuffer.push(logEntry);
      
      // 当缓冲区达到阈值时立即刷新
      if (this.logBuffer.length >= this.batchSize) {
        this.flush();
      }
    } else {
      // 当日志缓冲区达到最大大小时，丢弃部分日志以避免内存压力
      this.droppedLogs++;
      // 记录丢弃日志的警告，但限制频率
      if (this.droppedLogs % 1000 === 0) {
        console.warn(`Warning: ${this.droppedLogs} logs were dropped due to high throughput`);
      }
    }
  }

  // 立即刷新所有日志
  private flush(): void {
    if (this.logBuffer.length > 0) {
      console.log(this.logBuffer.join('\n'));
      this.logBuffer = [];
      
      // 如果有丢弃的日志，记录一次
      if (this.droppedLogs > 0) {
        console.warn(`Warning: ${this.droppedLogs} logs were dropped due to high throughput`);
        this.droppedLogs = 0;
      }
    }
  }

  // 清理资源
  destroy(): void {
    if (this.flushInterval) {
      clearInterval(this.flushInterval);
      this.flushInterval = null;
    }
    
    // 刷新剩余日志
    this.flush();
  }
}

// 默认的简单日志记录器
export class SimpleLogger implements Logger {
  private logLevel: LogLevel = 'info';

  constructor(level: LogLevel = 'info') {
    this.logLevel = level;
  }

  setLevel(level: LogLevel): void {
    this.logLevel = level;
  }

  log(level: LogLevel, message: string, metadata?: Record<string, any>): void {
    // 根据日志级别过滤
    if (this.logLevel === 'off') return;
    if (this.logLevel === 'error' && level !== 'error') return;
    if (this.logLevel === 'warn' && !['error', 'warn'].includes(level)) return;
    if (this.logLevel === 'info' && !['error', 'warn', 'info'].includes(level)) return;

    const timestamp = new Date().toISOString();
    const metadataStr = metadata ? ` ${JSON.stringify(metadata)}` : '';
    const logEntry = `[${timestamp}] [${level.toUpperCase()}] ${message}${metadataStr}`;
    
    // 直接输出到控制台
    console.log(logEntry);
  }

  destroy(): void {
    // 简单日志记录器不需要特殊清理
  }
}

// 创建日志记录器工厂函数
export function createLogger(type: 'simple' | 'highPerformance', level: LogLevel = 'info'): Logger {
  let logger: Logger;
  
  if (type === 'simple') {
    logger = new SimpleLogger(level);
  } else {
    logger = new HighPerformanceLogger();
    (logger as HighPerformanceLogger).setLevel(level);
  }
  
  return logger;
}