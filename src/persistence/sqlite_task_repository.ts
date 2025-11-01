/**
 * SQLite 任务仓库实现
 * 使用 Bun 原生 bun:sqlite 模块
 */

import { Database } from "bun:sqlite";
import type { Task } from '../core/interfaces';
import type { TaskRepository } from './task_repository';

export class SqliteTaskRepository implements TaskRepository {
  private db: Database;

  constructor(dbPath: string = './data/tasks.sqlite') {
    this.db = new Database(dbPath, { create: true });
    this.initialize();
  }

  /**
   * 初始化数据库表结构
   */
  private initialize(): void {
    // 创建任务表
    this.db.run(`
      CREATE TABLE IF NOT EXISTS tasks (
        id TEXT PRIMARY KEY,
        name TEXT NOT NULL,
        type TEXT NOT NULL,
        url TEXT NOT NULL,
        params TEXT,
        delay INTEGER,
        interval INTEGER,
        cron_expression TEXT,
        timeout INTEGER,
        retry_count INTEGER,
        retry_interval INTEGER,
        status TEXT NOT NULL,
        next_run_at INTEGER NOT NULL,
        last_run_at INTEGER,
        execution_count INTEGER DEFAULT 0,
        worker_id TEXT,
        created_at INTEGER NOT NULL,
        updated_at INTEGER NOT NULL
      )
    `);

    // 创建索引以优化查询性能
    this.db.run('CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks(status)');
    this.db.run('CREATE INDEX IF NOT EXISTS idx_tasks_next_run_at ON tasks(next_run_at)');
    this.db.run('CREATE INDEX IF NOT EXISTS idx_tasks_type ON tasks(type)');
    this.db.run('CREATE INDEX IF NOT EXISTS idx_tasks_created_at ON tasks(created_at DESC)');
  }

  /**
   * 将 Task 对象转换为数据库行
   */
  private taskToRow(task: Task): any {
    return {
      id: task.id,
      name: task.name,
      type: task.type,
      url: task.url,
      params: task.params ? JSON.stringify(task.params) : null,
      delay: task.delay || null,
      interval: task.interval || null,
      cron_expression: task.cronExpression || null,
      timeout: task.timeout || null,
      retry_count: task.retryCount || null,
      retry_interval: task.retryInterval || null,
      status: task.status,
      next_run_at: task.nextRunAt,
      last_run_at: task.lastRunAt || null,
      execution_count: task.executionCount || 0,
      worker_id: task.workerId || null,
      created_at: task.createdAt,
      updated_at: task.updatedAt
    };
  }

  /**
   * 将数据库行转换为 Task 对象
   */
  private rowToTask(row: any): Task {
    return {
      id: row.id,
      name: row.name,
      type: row.type,
      url: row.url,
      params: row.params ? JSON.parse(row.params) : undefined,
      delay: row.delay || undefined,
      interval: row.interval || undefined,
      cronExpression: row.cron_expression || undefined,
      timeout: row.timeout || undefined,
      retryCount: row.retry_count || undefined,
      retryInterval: row.retry_interval || undefined,
      status: row.status,
      nextRunAt: row.next_run_at,
      lastRunAt: row.last_run_at || undefined,
      executionCount: row.execution_count || 0,
      workerId: row.worker_id || undefined,
      createdAt: row.created_at,
      updatedAt: row.updated_at
    };
  }

  async createTask(task: Task): Promise<Task> {
    const row = this.taskToRow(task);
    
    this.db.run(`
      INSERT INTO tasks (
        id, name, type, url, params, delay, interval, cron_expression,
        timeout, retry_count, retry_interval, status,
        next_run_at, last_run_at, execution_count, worker_id, created_at, updated_at
      ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
    `, [
      row.id, row.name, row.type, row.url, row.params, row.delay, row.interval, row.cron_expression,
      row.timeout, row.retry_count, row.retry_interval, row.status,
      row.next_run_at, row.last_run_at, row.execution_count, row.worker_id, row.created_at, row.updated_at
    ]);

    return task;
  }

  async updateTask(task: Task): Promise<void> {
    const row = this.taskToRow(task);
    
    this.db.run(`
      UPDATE tasks SET
        name = ?,
        type = ?,
        url = ?,
        params = ?,
        delay = ?,
        interval = ?,
        cron_expression = ?,
        timeout = ?,
        retry_count = ?,
        retry_interval = ?,
        status = ?,
        next_run_at = ?,
        last_run_at = ?,
        execution_count = ?,
        worker_id = ?,
        updated_at = ?
      WHERE id = ?
    `, [
      row.name, row.type, row.url, row.params, row.delay, row.interval, row.cron_expression,
      row.timeout, row.retry_count, row.retry_interval, row.status,
      row.next_run_at, row.last_run_at, row.execution_count, row.worker_id, row.updated_at,
      row.id
    ]);
  }

  async deleteTask(id: string): Promise<void> {
    this.db.run('DELETE FROM tasks WHERE id = ?', [id]);
  }

  async getTask(id: string): Promise<Task | null> {
    const row = this.db.query('SELECT * FROM tasks WHERE id = ?').get(id);
    return row ? this.rowToTask(row) : null;
  }

  // 实现 TaskRepository 接口的别名方法
  async saveTask(task: Task): Promise<void> {
    const existingTask = await this.getTask(task.id);
    if (existingTask) {
      await this.updateTask(task);
    } else {
      await this.createTask(task);
    }
  }

  async getTaskById(taskId: string): Promise<Task | null> {
    return this.getTask(taskId);
  }

  async getAllTasks(status?: 'active' | 'paused'): Promise<Task[]> {
    if (status) {
      return this.getTasksByStatus(status);
    }
    return this.listTasks();
  }

  async saveTasks(tasks: Task[]): Promise<void> {
    await this.createTasks(tasks);
  }

  async deleteTasks(taskIds: string[]): Promise<void> {
    if (taskIds.length === 0) return;

    const placeholders = taskIds.map(() => '?').join(',');
    this.db.run(`DELETE FROM tasks WHERE id IN (${placeholders})`, taskIds);
  }

  async getTasksByNextRunAt(beforeTime: number): Promise<Task[]> {
    return this.getPendingTasks(beforeTime);
  }

  async countTasksByStatus(status: 'active' | 'paused'): Promise<number> {
    return this.countTasks(status);
  }

  async listTasks(filter?: any): Promise<Task[]> {
    let sql = 'SELECT * FROM tasks WHERE 1=1';
    const params: any[] = [];

    if (filter?.status) {
      sql += ' AND status = ?';
      params.push(filter.status);
    }

    if (filter?.type) {
      sql += ' AND type = ?';
      params.push(filter.type);
    }

    // 添加排序
    sql += ' ORDER BY created_at DESC';

    // 添加分页
    if (filter?.limit) {
      sql += ' LIMIT ?';
      params.push(filter.limit);
      
      if (filter?.offset) {
        sql += ' OFFSET ?';
        params.push(filter.offset);
      }
    }

    const rows = this.db.query(sql).all(...params);
    return rows.map(row => this.rowToTask(row));
  }

  async getActiveTasks(): Promise<Task[]> {
    const rows = this.db.query(`
      SELECT * FROM tasks 
      WHERE status = 'active' 
      ORDER BY next_run_at ASC
    `).all();
    
    return rows.map(row => this.rowToTask(row));
  }

  async getPendingTasks(currentTime: number): Promise<Task[]> {
    const rows = this.db.query(`
      SELECT * FROM tasks 
      WHERE status = 'active' 
        AND next_run_at IS NOT NULL 
        AND next_run_at <= ?
      ORDER BY next_run_at ASC
    `).all(currentTime);
    
    return rows.map(row => this.rowToTask(row));
  }

  async getTasksByStatus(status: string): Promise<Task[]> {
    const rows = this.db.query(`
      SELECT * FROM tasks 
      WHERE status = ? 
      ORDER BY created_at DESC
    `).all(status);
    
    return rows.map(row => this.rowToTask(row));
  }

  async countTasks(status?: string): Promise<number> {
    if (status) {
      const result = this.db.query('SELECT COUNT(*) as count FROM tasks WHERE status = ?').get(status) as { count: number };
      return result.count;
    }

    const result = this.db.query('SELECT COUNT(*) as count FROM tasks').get() as { count: number };
    return result.count;
  }

  /**
   * 批量创建任务（使用事务优化性能）
   */
  async createTasks(tasks: Task[]): Promise<Task[]> {
    const insertStmt = this.db.prepare(`
      INSERT INTO tasks (
        id, name, type, url, params, delay, interval, cron_expression,
        timeout, retry_count, retry_interval, status,
        next_run_at, last_run_at, execution_count, worker_id, created_at, updated_at
      ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
    `);

    const transaction = this.db.transaction((tasks: Task[]) => {
      for (const task of tasks) {
        const row = this.taskToRow(task);
        insertStmt.run(
          row.id, row.name, row.type, row.url, row.params, row.delay, row.interval, row.cron_expression,
          row.timeout, row.retry_count, row.retry_interval, row.status,
          row.next_run_at, row.last_run_at, row.execution_count, row.worker_id, row.created_at, row.updated_at
        );
      }
    });

    transaction(tasks);
    return tasks;
  }

  /**
   * 批量更新任务（使用事务优化性能）
   */
  async updateTasks(tasks: Task[]): Promise<Task[]> {
    const updateStmt = this.db.prepare(`
      UPDATE tasks SET
        name = ?,
        type = ?,
        url = ?,
        params = ?,
        delay = ?,
        interval = ?,
        cron_expression = ?,
        timeout = ?,
        retry_count = ?,
        retry_interval = ?,
        status = ?,
        next_run_at = ?,
        last_run_at = ?,
        execution_count = ?,
        worker_id = ?,
        updated_at = ?
      WHERE id = ?
    `);

    const transaction = this.db.transaction((tasks: Task[]) => {
      for (const task of tasks) {
        const row = this.taskToRow(task);
        updateStmt.run(
          row.name, row.type, row.url, row.params, row.delay, row.interval, row.cron_expression,
          row.timeout, row.retry_count, row.retry_interval, row.status,
          row.next_run_at, row.last_run_at, row.execution_count, row.worker_id, row.updated_at,
          row.id
        );
      }
    });

    transaction(tasks);
    return tasks;
  }

  /**
   * 清空所有任务（仅用于测试）
   */
  async clear(): Promise<void> {
    this.db.run('DELETE FROM tasks');
  }

  /**
   * 关闭数据库连接
   */
  close(): void {
    this.db.close();
  }
}
