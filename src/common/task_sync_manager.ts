/**
 * 基于 Raft 的任务同步管理器
 * 通过 Raft 协议确保所有节点拥有一致的任务数据
 */

import type { Logger, Task } from '../core/interfaces';
import { RaftNode, type LogEntry } from '../core/raft_node';
import type { TaskRepository } from '../persistence/task_repository';

/**
 * 任务操作类型
 */
export enum TaskOperation {
  CREATE = 'CREATE',
  UPDATE = 'UPDATE',
  DELETE = 'DELETE',
  PAUSE = 'PAUSE',
  RESUME = 'RESUME'
}

/**
 * 任务命令
 */
export interface TaskCommand {
  operation: TaskOperation;
  taskId: string;
  taskData?: Partial<Task>;
  timestamp: number;
}

/**
 * 任务同步管理器
 */
export class TaskSyncManager {
  private raftNode: RaftNode;
  private taskRepository: TaskRepository;
  private logger: Logger;
  private pendingCommands: Map<string, (success: boolean) => void>;

  constructor(
    raftNode: RaftNode,
    taskRepository: TaskRepository,
    logger: Logger
  ) {
    this.raftNode = raftNode;
    this.taskRepository = taskRepository;
    this.logger = logger;
    this.pendingCommands = new Map();

    // 设置日志提交回调
    this.raftNode.setOnLogCommit((entry: LogEntry) => {
      this.applyCommand(entry.command as TaskCommand);
    });
  }

  /**
   * 创建任务（通过 Raft 同步）
   */
  async createTask(task: Task): Promise<boolean> {
    if (!this.raftNode.isLeader()) {
      this.logger.log('warn', 'Cannot create task: not leader', { taskId: task.id });
      return false;
    }

    const command: TaskCommand = {
      operation: TaskOperation.CREATE,
      taskId: task.id,
      taskData: task,
      timestamp: Date.now()
    };

    return await this.submitCommand(command);
  }

  /**
   * 更新任务（通过 Raft 同步）
   */
  async updateTask(taskId: string, updates: Partial<Task>): Promise<boolean> {
    if (!this.raftNode.isLeader()) {
      this.logger.log('warn', 'Cannot update task: not leader', { taskId });
      return false;
    }

    const command: TaskCommand = {
      operation: TaskOperation.UPDATE,
      taskId,
      taskData: updates,
      timestamp: Date.now()
    };

    return await this.submitCommand(command);
  }

  /**
   * 删除任务（通过 Raft 同步）
   */
  async deleteTask(taskId: string): Promise<boolean> {
    if (!this.raftNode.isLeader()) {
      this.logger.log('warn', 'Cannot delete task: not leader', { taskId });
      return false;
    }

    const command: TaskCommand = {
      operation: TaskOperation.DELETE,
      taskId,
      timestamp: Date.now()
    };

    return await this.submitCommand(command);
  }

  /**
   * 暂停任务（通过 Raft 同步）
   */
  async pauseTask(taskId: string): Promise<boolean> {
    if (!this.raftNode.isLeader()) {
      this.logger.log('warn', 'Cannot pause task: not leader', { taskId });
      return false;
    }

    const command: TaskCommand = {
      operation: TaskOperation.PAUSE,
      taskId,
      timestamp: Date.now()
    };

    return await this.submitCommand(command);
  }

  /**
   * 恢复任务（通过 Raft 同步）
   */
  async resumeTask(taskId: string): Promise<boolean> {
    if (!this.raftNode.isLeader()) {
      this.logger.log('warn', 'Cannot resume task: not leader', { taskId });
      return false;
    }

    const command: TaskCommand = {
      operation: TaskOperation.RESUME,
      taskId,
      timestamp: Date.now()
    };

    return await this.submitCommand(command);
  }

  /**
   * 提交命令到 Raft
   */
  private async submitCommand(command: TaskCommand): Promise<boolean> {
    const commandId = `${command.operation}-${command.taskId}-${command.timestamp}`;

    return new Promise((resolve) => {
      // 注册回调
      this.pendingCommands.set(commandId, resolve);

      // 提交到 Raft
      this.raftNode.appendCommand(command).then((success) => {
        if (!success) {
          this.pendingCommands.delete(commandId);
          resolve(false);
        }
        // 如果成功提交，等待 applyCommand 回调
      }).catch((error) => {
        this.logger.log('error', 'Failed to submit command to Raft', {
          command: command.operation,
          taskId: command.taskId,
          error: error instanceof Error ? error.message : String(error)
        });
        this.pendingCommands.delete(commandId);
        resolve(false);
      });

      // 设置超时
      setTimeout(() => {
        if (this.pendingCommands.has(commandId)) {
          this.pendingCommands.delete(commandId);
          resolve(false);
          this.logger.log('warn', 'Command submission timeout', {
            command: command.operation,
            taskId: command.taskId
          });
        }
      }, 10000); // 10秒超时
    });
  }

  /**
   * 应用已提交的命令到本地状态机
   */
  private async applyCommand(command: TaskCommand): Promise<void> {
    try {
      switch (command.operation) {
        case TaskOperation.CREATE:
          if (command.taskData) {
            await this.taskRepository.saveTask(command.taskData as Task);
            this.logger.log('info', 'Task created via Raft', { taskId: command.taskId });
          }
          break;

        case TaskOperation.UPDATE:
          if (command.taskData) {
            const existingTask = await this.taskRepository.getTaskById(command.taskId);
            if (existingTask) {
              const updatedTask = { ...existingTask, ...command.taskData };
              await this.taskRepository.updateTask(updatedTask);
              this.logger.log('info', 'Task updated via Raft', { taskId: command.taskId });
            }
          }
          break;

        case TaskOperation.DELETE:
          await this.taskRepository.deleteTask(command.taskId);
          this.logger.log('info', 'Task deleted via Raft', { taskId: command.taskId });
          break;

        case TaskOperation.PAUSE:
          const taskToPause = await this.taskRepository.getTaskById(command.taskId);
          if (taskToPause) {
            taskToPause.status = 'paused' as any;
            await this.taskRepository.updateTask(taskToPause);
            this.logger.log('info', 'Task paused via Raft', { taskId: command.taskId });
          }
          break;

        case TaskOperation.RESUME:
          const taskToResume = await this.taskRepository.getTaskById(command.taskId);
          if (taskToResume) {
            taskToResume.status = 'pending' as any;
            await this.taskRepository.updateTask(taskToResume);
            this.logger.log('info', 'Task resumed via Raft', { taskId: command.taskId });
          }
          break;

        default:
          this.logger.log('warn', 'Unknown task operation', { operation: command.operation });
      }

      // 通知等待的命令
      const commandId = `${command.operation}-${command.taskId}-${command.timestamp}`;
      const callback = this.pendingCommands.get(commandId);
      if (callback) {
        callback(true);
        this.pendingCommands.delete(commandId);
      }
    } catch (error) {
      this.logger.log('error', 'Failed to apply command', {
        command: command.operation,
        taskId: command.taskId,
        error: error instanceof Error ? error.message : String(error)
      });

      // 通知失败
      const commandId = `${command.operation}-${command.taskId}-${command.timestamp}`;
      const callback = this.pendingCommands.get(commandId);
      if (callback) {
        callback(false);
        this.pendingCommands.delete(commandId);
      }
    }
  }

  /**
   * 获取 Raft 统计信息
   */
  getRaftStats() {
    return this.raftNode.getStats();
  }

  /**
   * 是否是 Leader
   */
  isLeader(): boolean {
    return this.raftNode.isLeader();
  }

  /**
   * 获取 Leader ID
   */
  getLeaderId(): string | null {
    return this.raftNode.getLeaderId();
  }
}
