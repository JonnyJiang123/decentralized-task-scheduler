/**
 * SQLite 执行日志仓库实现
 * 使用 Bun 原生 bun:sqlite 模块
 */

import { Database } from "bun:sqlite";
import type { TaskResult } from '../core/interfaces';
import type { ExecutionRepository } from './execution_repository';

export class SqliteExecutionRepository implements ExecutionRepository {
  private db: Database;

  constructor(dbPath: string = './data/executions.sqlite') {
    this.db = new Database(dbPath, { create: true });
    this.initialize();
  }

  /**
   * 初始化数据库表结构
   */
  private initialize(): void {
    // 创建执行日志表
    this.db.run(`
      CREATE TABLE IF NOT EXISTS executions (
        id INTEGER PRIMARY KEY AUTOINCREMENT,
        task_id TEXT NOT NULL,
        task_name TEXT NOT NULL,
        success INTEGER NOT NULL,
        start_time INTEGER NOT NULL,
        end_time INTEGER NOT NULL,
        duration INTEGER NOT NULL,
        error TEXT,
        response TEXT,
        worker_id TEXT NOT NULL
      )
    `);

    // 创建索引以优化查询性能
    this.db.run('CREATE INDEX IF NOT EXISTS idx_executions_task_id ON executions(task_id)');
    this.db.run('CREATE INDEX IF NOT EXISTS idx_executions_start_time ON executions(start_time DESC)');
    this.db.run('CREATE INDEX IF NOT EXISTS idx_executions_success ON executions(success)');
    this.db.run('CREATE INDEX IF NOT EXISTS idx_executions_worker_id ON executions(worker_id)');
  }

  /**
   * 将 TaskResult 对象转换为数据库行
   */
  private taskResultToRow(execution: TaskResult): any {
    return {
      task_id: execution.taskId,
      task_name: execution.taskName,
      success: execution.success ? 1 : 0,
      start_time: execution.startTime,
      end_time: execution.endTime,
      duration: execution.duration,
      error: execution.error || null,
      response: execution.response || null,
      worker_id: execution.workerId
    };
  }

  /**
   * 将数据库行转换为 TaskResult 对象
   */
  private rowToTaskResult(row: any): TaskResult {
    return {
      taskId: row.task_id,
      taskName: row.task_name,
      success: row.success === 1,
      startTime: row.start_time,
      endTime: row.end_time,
      duration: row.duration,
      error: row.error || undefined,
      response: row.response || undefined,
      workerId: row.worker_id
    };
  }

  async saveExecution(execution: TaskResult): Promise<void> {
    const row = this.taskResultToRow(execution);
    
    this.db.run(`
      INSERT INTO executions (
        task_id, task_name, success, start_time, end_time, duration, error, response, worker_id
      ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
    `, [
      row.task_id, row.task_name, row.success, row.start_time, row.end_time,
      row.duration, row.error, row.response, row.worker_id
    ]);
  }

  async getExecutions(taskId?: string, limit: number = 100, offset: number = 0): Promise<TaskResult[]> {
    let sql = 'SELECT * FROM executions WHERE 1=1';
    const params: any[] = [];

    // 如果指定了任务ID，筛选特定任务的执行结果
    if (taskId) {
      sql += ' AND task_id = ?';
      params.push(taskId);
    }

    // 按开始时间倒序排序（最新的在前）
    sql += ' ORDER BY start_time DESC';
    
    // 应用分页
    sql += ' LIMIT ? OFFSET ?';
    params.push(limit, offset);

    const rows = this.db.query(sql).all(...params);
    return rows.map(row => this.rowToTaskResult(row));
  }

  async getExecutionById(executionId: string): Promise<TaskResult | null> {
    const row = this.db.query('SELECT * FROM executions WHERE id = ?').get(executionId);
    return row ? this.rowToTaskResult(row) : null;
  }

  async getLatestExecutions(limit: number = 50): Promise<TaskResult[]> {
    const rows = this.db.query(`
      SELECT * FROM executions 
      ORDER BY start_time DESC 
      LIMIT ?
    `).all(limit);
    
    return rows.map(row => this.rowToTaskResult(row));
  }

  async deleteExecutionsByTaskId(taskId: string): Promise<void> {
    this.db.run('DELETE FROM executions WHERE task_id = ?', [taskId]);
  }

  /**
   * 批量保存执行日志（使用事务优化性能）
   */
  async saveExecutions(executions: TaskResult[]): Promise<void> {
    const insertStmt = this.db.prepare(`
      INSERT INTO executions (
        task_id, task_name, success, start_time, end_time, duration, error, response, worker_id
      ) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
    `);

    const transaction = this.db.transaction((executions: TaskResult[]) => {
      for (const execution of executions) {
        const row = this.taskResultToRow(execution);
        insertStmt.run(
          row.task_id, row.task_name, row.success, row.start_time, row.end_time,
          row.duration, row.error, row.response, row.worker_id
        );
      }
    });

    transaction(executions);
  }

  /**
   * 获取任务执行统计信息
   */
  async getExecutionStats(taskId?: string): Promise<{
    totalExecutions: number;
    successCount: number;
    failureCount: number;
    averageDuration: number;
  }> {
    let sql = `
      SELECT 
        COUNT(*) as total_executions,
        SUM(CASE WHEN success = 1 THEN 1 ELSE 0 END) as success_count,
        SUM(CASE WHEN success = 0 THEN 1 ELSE 0 END) as failure_count,
        AVG(duration) as average_duration
      FROM executions
    `;
    const params: any[] = [];

    if (taskId) {
      sql += ' WHERE task_id = ?';
      params.push(taskId);
    }

    const result = this.db.query(sql).get(...params) as {
      total_executions: number;
      success_count: number;
      failure_count: number;
      average_duration: number;
    };

    return {
      totalExecutions: result.total_executions || 0,
      successCount: result.success_count || 0,
      failureCount: result.failure_count || 0,
      averageDuration: result.average_duration || 0
    };
  }

  /**
   * 清空所有执行日志（仅用于测试）
   */
  async clear(): Promise<void> {
    this.db.run('DELETE FROM executions');
  }

  /**
   * 关闭数据库连接
   */
  close(): void {
    this.db.close();
  }
}
