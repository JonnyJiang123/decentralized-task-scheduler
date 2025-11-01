import type { Task } from '../core/interfaces';
import type { TaskRepository } from './task_repository';
import mysql, { Connection } from 'mysql2/promise';

// MySQL任务仓库实现
export class MysqlTaskRepository implements TaskRepository {
  private connection: Connection;
  private tableName = 'scheduler_tasks';

  constructor(connectionConfig: any) {
    this.init(connectionConfig).catch(err => {
      console.error('Failed to initialize MySQL task repository:', err);
    });
  }

  private async init(connectionConfig: any): Promise<void> {
    try {
      this.connection = await mysql.createConnection(connectionConfig);
      await this.createTableIfNotExists();
    } catch (err) {
      console.error('Failed to initialize MySQL connection:', err);
      throw err;
    }
  }

  private async createTableIfNotExists(): Promise<void> {
    const createTableQuery = `
      CREATE TABLE IF NOT EXISTS ${this.tableName} (
        id VARCHAR(36) PRIMARY KEY,
        name VARCHAR(255) NOT NULL,
        type ENUM('once', 'delayed', 'periodic', 'cron') NOT NULL,
        url TEXT NOT NULL,
        params JSON,
        delay INT,
        interval INT,
        cron_expression VARCHAR(100),
        created_at BIGINT NOT NULL,
        updated_at BIGINT NOT NULL,
        last_run_at BIGINT,
        next_run_at BIGINT NOT NULL,
        execution_count INT NOT NULL DEFAULT 0,
        status ENUM('active', 'paused') NOT NULL DEFAULT 'active',
        timeout INT,
        retry_count INT,
        retry_interval INT,
        worker_id VARCHAR(36),
        INDEX idx_status (status),
        INDEX idx_next_run_at (next_run_at),
        INDEX idx_type (type)
      );
    `;
    
    await this.connection.execute(createTableQuery);
  }

  async saveTask(task: Task): Promise<void> {
    const query = `
      INSERT INTO ${this.tableName} (
        id, name, type, url, params, delay, \`interval\`, cron_expression, 
        created_at, updated_at, last_run_at, next_run_at, execution_count, 
        status, timeout, retry_count, retry_interval, worker_id
      ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
      ON DUPLICATE KEY UPDATE
        name = VALUES(name),
        type = VALUES(type),
        url = VALUES(url),
        params = VALUES(params),
        delay = VALUES(delay),
        \`interval\` = VALUES(\`interval\`),
        cron_expression = VALUES(cron_expression),
        updated_at = VALUES(updated_at),
        last_run_at = VALUES(last_run_at),
        next_run_at = VALUES(next_run_at),
        execution_count = VALUES(execution_count),
        status = VALUES(status),
        timeout = VALUES(timeout),
        retry_count = VALUES(retry_count),
        retry_interval = VALUES(retry_interval),
        worker_id = VALUES(worker_id)
    `;
    
    const params = [
      task.id,
      task.name,
      task.type,
      task.url,
      task.params ? JSON.stringify(task.params) : null,
      task.delay,
      task.interval,
      task.cronExpression,
      task.createdAt,
      task.updatedAt,
      task.lastRunAt,
      task.nextRunAt,
      task.executionCount,
      task.status,
      task.timeout,
      task.retryCount,
      task.retryInterval,
      task.workerId
    ];
    
    await this.connection.execute(query, params);
  }

  async getTaskById(taskId: string): Promise<Task | null> {
    if (!taskId || taskId.trim() === '') {
      return null;
    }
    
    const query = `SELECT * FROM ${this.tableName} WHERE id = ?`;
    const [rows] = await this.connection.execute(query, [taskId]);
    
    const result = rows as any[];
    if (result.length === 0) {
      return null;
    }
    
    return this.mapRowToTask(result[0]);
  }

  async getAllTasks(status?: 'active' | 'paused'): Promise<Task[]> {
    let query = `SELECT * FROM ${this.tableName}`;
    const params: any[] = [];
    
    if (status) {
      query += ' WHERE status = ?';
      params.push(status);
    }
    
    const [rows] = await this.connection.execute(query, params);
    return (rows as any[]).map(row => this.mapRowToTask(row));
  }

  async updateTask(task: Task): Promise<void> {
    const existingTask = await this.getTaskById(task.id);
    if (!existingTask) {
      throw new Error('Task not found');
    }
    
    await this.saveTask(task);
  }

  async deleteTask(taskId: string): Promise<void> {
    if (!taskId || taskId.trim() === '') {
      throw new Error('Task not found');
    }
    
    const existingTask = await this.getTaskById(taskId);
    if (!existingTask) {
      throw new Error('Task not found');
    }
    
    const query = `DELETE FROM ${this.tableName} WHERE id = ?`;
    await this.connection.execute(query, [taskId]);
  }

  async saveTasks(tasks: Task[]): Promise<void> {
    // 使用事务批量插入
    await this.connection.beginTransaction();
    try {
      for (const task of tasks) {
        await this.saveTask(task);
      }
      await this.connection.commit();
    } catch (err) {
      await this.connection.rollback();
      throw err;
    }
  }

  async deleteTasks(taskIds: string[]): Promise<void> {
    if (taskIds.length === 0) return;
    
    // 检查所有任务ID是否存在
    for (const taskId of taskIds) {
      if (!taskId || taskId.trim() === '') {
        throw new Error('Task not found');
      }
      const existingTask = await this.getTaskById(taskId);
      if (!existingTask) {
        throw new Error('Task not found');
      }
    }
    
    const placeholders = taskIds.map(() => '?').join(',');
    const query = `DELETE FROM ${this.tableName} WHERE id IN (${placeholders})`;
    await this.connection.execute(query, taskIds);
  }

  async getTasksByStatus(status: 'active' | 'paused'): Promise<Task[]> {
    const query = `SELECT * FROM ${this.tableName} WHERE status = ?`;
    const [rows] = await this.connection.execute(query, [status]);
    return (rows as any[]).map(row => this.mapRowToTask(row));
  }

  async getTasksByNextRunAt(beforeTime: number): Promise<Task[]> {
    const query = `SELECT * FROM ${this.tableName} WHERE next_run_at <= ? AND status = ?`;
    const [rows] = await this.connection.execute(query, [beforeTime, 'active']);
    return (rows as any[]).map(row => this.mapRowToTask(row));
  }

  async countTasks(): Promise<number> {
    const query = `SELECT COUNT(*) as count FROM ${this.tableName}`;
    const [rows] = await this.connection.execute(query);
    return (rows as any[])[0].count;
  }

  async countTasksByStatus(status: 'active' | 'paused'): Promise<number> {
    const query = `SELECT COUNT(*) as count FROM ${this.tableName} WHERE status = ?`;
    const [rows] = await this.connection.execute(query, [status]);
    return (rows as any[])[0].count;
  }

  // 将数据库行映射为Task对象
  private mapRowToTask(row: any): Task {
    return {
      id: row.id,
      name: row.name,
      type: row.type,
      url: row.url,
      params: row.params ? JSON.parse(row.params) : undefined,
      delay: row.delay,
      interval: row.interval,
      cronExpression: row.cron_expression,
      createdAt: row.created_at,
      updatedAt: row.updated_at,
      lastRunAt: row.last_run_at,
      nextRunAt: row.next_run_at,
      executionCount: row.execution_count,
      status: row.status,
      timeout: row.timeout,
      retryCount: row.retry_count,
      retryInterval: row.retry_interval,
      workerId: row.worker_id
    };
  }

  // 关闭连接
  async destroy(): Promise<void> {
    if (this.connection) {
      await this.connection.end();
    }
  }
}