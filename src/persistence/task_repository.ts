import type { Task } from '../core/interfaces';

// 任务仓库接口
export interface TaskRepository {
  // 基础CRUD操作
  saveTask(task: Task): Promise<void>;
  getTaskById(taskId: string): Promise<Task | null>;
  getAllTasks(status?: 'active' | 'paused'): Promise<Task[]>;
  updateTask(task: Task): Promise<void>;
  deleteTask(taskId: string): Promise<void>;
  
  // 批量操作
  saveTasks(tasks: Task[]): Promise<void>;
  deleteTasks(taskIds: string[]): Promise<void>;
  
  // 查询操作
  getTasksByStatus(status: 'active' | 'paused'): Promise<Task[]>;
  getTasksByNextRunAt(beforeTime: number): Promise<Task[]>;
  countTasks(): Promise<number>;
  countTasksByStatus(status: 'active' | 'paused'): Promise<number>;
}

// 创建任务仓库工厂函数
export async function createTaskRepository(type: 'memory' | 'file' | 'mysql' | 'sqlite', options?: any): Promise<TaskRepository> {
  switch (type) {
    case 'memory':
      const { MemoryTaskRepository } = await import('./memory_task_repository');
      return new MemoryTaskRepository();
    case 'file':
      const { FileTaskRepository } = await import('./file_task_repository');
      const fileRepo = new FileTaskRepository(options?.filePath || './tasks.json');
      // 等待文件存储库初始化完成
      await new Promise(resolve => setTimeout(resolve, 100));
      return fileRepo;
    case 'mysql':
      const { MysqlTaskRepository } = await import('./mysql_task_repository');
      if (!options?.connection) {
        throw new Error('MySQL connection options are required');
      }
      return new MysqlTaskRepository(options.connection);
    case 'sqlite':
      const { SqliteTaskRepository } = await import('./sqlite_task_repository');
      return new SqliteTaskRepository(options?.dbPath || './data/tasks.sqlite');
    default:
      throw new Error('Unsupported repository type');
  }
}