import type { Task } from '../core/interfaces';
import type { TaskRepository } from './task_repository';

// 内存任务仓库实现
export class MemoryTaskRepository implements TaskRepository {
  private tasks: Map<string, Task> = new Map();

  async saveTask(task: Task): Promise<void> {
    this.tasks.set(task.id, task);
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
  }

  async deleteTask(taskId: string): Promise<void> {
    if (!this.tasks.has(taskId)) {
      throw new Error('Task not found');
    }
    this.tasks.delete(taskId);
  }

  async saveTasks(tasks: Task[]): Promise<void> {
    for (const task of tasks) {
      this.tasks.set(task.id, task);
    }
  }

  async deleteTasks(taskIds: string[]): Promise<void> {
    for (const taskId of taskIds) {
      if (!this.tasks.has(taskId)) {
        throw new Error('Task not found');
      }
      this.tasks.delete(taskId);
    }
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
}