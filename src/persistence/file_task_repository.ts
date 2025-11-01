import type { Task } from '../core/interfaces';
import type { TaskRepository } from './task_repository';
import { promises as fs } from 'fs';
import path from 'path';

// 文件任务仓库实现
export class FileTaskRepository implements TaskRepository {
  private filePath: string;
  private tasks: Map<string, Task> = new Map();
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
      
      // 尝试读取已存在的任务数据
      try {
        const data = await fs.readFile(this.filePath, 'utf8');
        const tasks = JSON.parse(data) as Task[];
        for (const task of tasks) {
          this.tasks.set(task.id, task);
        }
      } catch (err) {
        if ((err as NodeJS.ErrnoException).code !== 'ENOENT') {
          console.error('Failed to read tasks from file:', err);
        }
      }
      
      // 设置自动保存
      this.autoSaveInterval = setInterval(() => {
        this.saveToFile().catch(err => {
          console.error('Failed to auto-save tasks:', err);
        });
      }, this.AUTO_SAVE_INTERVAL);
    } catch (err) {
      console.error('Failed to initialize file task repository:', err);
    }
  }

  private async saveToFile(): Promise<void> {
    try {
      const tasks = Array.from(this.tasks.values());
      await fs.writeFile(this.filePath, JSON.stringify(tasks, null, 2), 'utf8');
      this.lastSavedTime = Date.now();
    } catch (err) {
      console.error('Failed to save tasks to file:', err);
      throw err;
    }
  }

  async saveTask(task: Task): Promise<void> {
    this.tasks.set(task.id, task);
    await this.saveToFile();
  }

  async getTaskById(taskId: string): Promise<Task | null> {
    if (!taskId || taskId.trim() === '') {
      return null;
    }
    return this.tasks.get(taskId) || null;
  }

  async getAllTasks(status?: 'active' | 'paused'): Promise<Task[]> {
    const allTasks = Array.from(this.tasks.values());
    if (status) {
      return allTasks.filter(task => task.status === status);
    }
    return allTasks;
  }

  async updateTask(task: Task): Promise<void> {
    if (!this.tasks.has(task.id)) {
      throw new Error('Task not found');
    }
    this.tasks.set(task.id, task);
    await this.saveToFile();
  }

  async deleteTask(taskId: string): Promise<void> {
    if (!this.tasks.has(taskId)) {
      throw new Error('Task not found');
    }
    this.tasks.delete(taskId);
    await this.saveToFile();
  }

  async saveTasks(tasks: Task[]): Promise<void> {
    for (const task of tasks) {
      this.tasks.set(task.id, task);
    }
    await this.saveToFile();
  }

  async deleteTasks(taskIds: string[]): Promise<void> {
    for (const taskId of taskIds) {
      if (!this.tasks.has(taskId)) {
        throw new Error('Task not found');
      }
      this.tasks.delete(taskId);
    }
    await this.saveToFile();
  }

  async getTasksByStatus(status: 'active' | 'paused'): Promise<Task[]> {
    return Array.from(this.tasks.values()).filter(task => task.status === status);
  }

  async getTasksByNextRunAt(beforeTime: number): Promise<Task[]> {
    return Array.from(this.tasks.values())
      .filter(task => task.nextRunAt <= beforeTime && task.status === 'active');
  }

  async countTasks(): Promise<number> {
    return this.tasks.size;
  }

  async countTasksByStatus(status: 'active' | 'paused'): Promise<number> {
    return Array.from(this.tasks.values()).filter(task => task.status === status).length;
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