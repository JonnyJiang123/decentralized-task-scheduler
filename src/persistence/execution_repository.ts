import { promises as fs } from 'fs';
import path from 'path';
import type { TaskResult } from '../core/interfaces';

// 执行结果存储接口
export interface ExecutionRepository {
  saveExecution(execution: TaskResult): Promise<void>;
  getExecutions(taskId?: string, limit?: number, offset?: number): Promise<TaskResult[]>;
  getExecutionById(executionId: string): Promise<TaskResult | null>;
  getLatestExecutions(limit?: number): Promise<TaskResult[]>;
  deleteExecutionsByTaskId(taskId: string): Promise<void>;
}

// 文件实现的执行结果存储
export class FileExecutionRepository implements ExecutionRepository {
  private filePath: string;
  private executions: Map<string, TaskResult> = new Map();
  private lastSavedTime = 0;
  private autoSaveInterval: NodeJS.Timeout | null = null;
  private readonly AUTO_SAVE_INTERVAL = 5000; // 5秒自动保存一次

  constructor(filePath: string) {
    this.filePath = path.resolve(filePath);
    this.init();
  }

  private async init(): Promise<void> {
    try {
      // 确保目录存在
      const dir = path.dirname(this.filePath);
      await fs.mkdir(dir, { recursive: true });
      
      // 尝试读取已存在的执行结果数据
      try {
        const data = await fs.readFile(this.filePath, 'utf8');
        const executions = JSON.parse(data) as TaskResult[];
        for (const execution of executions) {
          this.executions.set(`${execution.taskId}-${execution.startTime}`, execution);
        }
      } catch (err) {
        if ((err as NodeJS.ErrnoException).code !== 'ENOENT') {
          console.error('Failed to read executions from file:', err);
        }
      }
      
      // 设置自动保存
      this.autoSaveInterval = setInterval(() => {
        this.saveToFile().catch(err => {
          console.error('Failed to auto-save executions:', err);
        });
      }, this.AUTO_SAVE_INTERVAL);
    } catch (err) {
      console.error('Failed to initialize file execution repository:', err);
    }
  }

  private async saveToFile(): Promise<void> {
    try {
      const executions = Array.from(this.executions.values());
      await fs.writeFile(this.filePath, JSON.stringify(executions, null, 2), 'utf8');
      this.lastSavedTime = Date.now();
    } catch (err) {
      console.error('Failed to save executions to file:', err);
      throw err;
    }
  }

  async saveExecution(execution: TaskResult): Promise<void> {
    const executionId = `${execution.taskId}-${execution.startTime}`;
    this.executions.set(executionId, execution);
    await this.saveToFile();
  }

  async getExecutions(taskId?: string, limit: number = 100, offset: number = 0): Promise<TaskResult[]> {
    let executions = Array.from(this.executions.values());
    
    // 如果指定了任务ID，筛选特定任务的执行结果
    if (taskId) {
      executions = executions.filter(execution => execution.taskId === taskId);
    }
    
    // 按开始时间倒序排序（最新的在前）
    executions.sort((a, b) => b.startTime - a.startTime);
    
    // 应用分页
    return executions.slice(offset, offset + limit);
  }

  async getExecutionById(executionId: string): Promise<TaskResult | null> {
    return this.executions.get(executionId) || null;
  }

  async getLatestExecutions(limit: number = 50): Promise<TaskResult[]> {
    return this.getExecutions(undefined, limit, 0);
  }

  async deleteExecutionsByTaskId(taskId: string): Promise<void> {
    const keysToDelete: string[] = [];
    
    for (const [key, execution] of this.executions.entries()) {
      if (execution.taskId === taskId) {
        keysToDelete.push(key);
      }
    }
    
    for (const key of keysToDelete) {
      this.executions.delete(key);
    }
    
    await this.saveToFile();
  }

  // 清理资源
  async destroy(): Promise<void> {
    if (this.autoSaveInterval) {
      clearInterval(this.autoSaveInterval);
      this.autoSaveInterval = null;
    }
    // 确保最后一次保存
    await this.saveToFile();
  }
}

// 创建执行结果存储工厂函数
export async function createExecutionRepository(type: 'file', options?: any): Promise<ExecutionRepository> {
  switch (type) {
    case 'file':
      const { FileExecutionRepository } = await import('./execution_repository');
      const repo = new FileExecutionRepository(options?.filePath || './executions.json');
      // 等待文件存储库初始化完成
      await new Promise(resolve => setTimeout(resolve, 100));
      return repo;
    default:
      throw new Error('Unsupported repository type');
  }
}