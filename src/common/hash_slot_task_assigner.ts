/**
 * 基于哈希槽的任务分配器
 * 每个节点负责处理特定哈希槽内的任务
 */

import type { Task, Logger } from '../core/interfaces';
import { HashSlotManager } from './hash_slot_manager';

/**
 * 哈希槽任务分配器
 */
export class HashSlotTaskAssigner {
  private slotManager: HashSlotManager;
  private localNodeId: string;
  private logger: Logger;

  constructor(localNodeId: string, slotManager: HashSlotManager, logger: Logger) {
    this.localNodeId = localNodeId;
    this.slotManager = slotManager;
    this.logger = logger;
  }

  /**
   * 检查任务是否应该由本节点执行
   */
  shouldExecuteTask(task: Task): boolean {
    const slot = this.slotManager.getSlot(task.id);
    const ownerNode = this.slotManager.getSlotNode(slot);
    
    const shouldExecute = ownerNode === this.localNodeId;
    
    if (!shouldExecute) {
      this.logger.log('debug', 'Task not owned by this node', {
        taskId: task.id,
        slot,
        owner: ownerNode,
        localNode: this.localNodeId
      });
    }
    
    return shouldExecute;
  }

  /**
   * 过滤出本节点负责的任务
   */
  filterLocalTasks(tasks: Task[]): Task[] {
    return tasks.filter(task => this.shouldExecuteTask(task));
  }

  /**
   * 按节点分组任务
   */
  groupTasksByNode(tasks: Task[]): Map<string, Task[]> {
    const groupedTasks = new Map<string, Task[]>();
    
    for (const task of tasks) {
      const slot = this.slotManager.getSlot(task.id);
      const ownerNode = this.slotManager.getSlotNode(slot);
      
      if (ownerNode) {
        if (!groupedTasks.has(ownerNode)) {
          groupedTasks.set(ownerNode, []);
        }
        groupedTasks.get(ownerNode)!.push(task);
      } else {
        // 未分配槽位的任务，记录警告
        this.logger.log('warn', 'Task slot not assigned to any node', {
          taskId: task.id,
          slot
        });
      }
    }
    
    return groupedTasks;
  }

  /**
   * 获取本节点负责的槽位
   */
  getLocalSlots(): number[] {
    return this.slotManager.getNodeSlots(this.localNodeId);
  }

  /**
   * 获取本节点负责的槽位数量
   */
  getLocalSlotCount(): number {
    return this.getLocalSlots().length;
  }

  /**
   * 获取本节点负责的任务统计
   */
  async getLocalTaskStats(allTasks: Task[]): Promise<{
    totalTasks: number;
    ownedTasks: number;
    ownedPercentage: number;
    slotCount: number;
    slotPercentage: number;
  }> {
    const localTasks = this.filterLocalTasks(allTasks);
    const slotCount = this.getLocalSlotCount();
    
    return {
      totalTasks: allTasks.length,
      ownedTasks: localTasks.length,
      ownedPercentage: allTasks.length > 0 
        ? Math.round((localTasks.length / allTasks.length) * 100 * 100) / 100 
        : 0,
      slotCount,
      slotPercentage: Math.round((slotCount / 16384) * 100 * 100) / 100
    };
  }

  /**
   * 重新分配槽位后的任务迁移
   * 返回需要移交给其他节点的任务列表
   */
  getTasksToMigrate(tasks: Task[], oldSlots: number[]): {
    tasksToKeep: Task[];
    tasksToMigrate: Map<string, Task[]>;
  } {
    const tasksToKeep: Task[] = [];
    const tasksToMigrate = new Map<string, Task[]>();
    
    // 当前节点的槽位集合（用于快速查找）
    const currentSlots = new Set(this.getLocalSlots());
    const oldSlotsSet = new Set(oldSlots);
    
    for (const task of tasks) {
      const slot = this.slotManager.getSlot(task.id);
      const wasOwned = oldSlotsSet.has(slot);
      const isOwned = currentSlots.has(slot);
      
      if (isOwned) {
        // 仍然归本节点所有
        tasksToKeep.push(task);
      } else if (wasOwned) {
        // 需要迁移到其他节点
        const newOwner = this.slotManager.getSlotNode(slot);
        if (newOwner) {
          if (!tasksToMigrate.has(newOwner)) {
            tasksToMigrate.set(newOwner, []);
          }
          tasksToMigrate.get(newOwner)!.push(task);
        }
      }
    }
    
    this.logger.log('info', 'Task migration calculated', {
      tasksToKeep: tasksToKeep.length,
      tasksToMigrate: Array.from(tasksToMigrate.entries()).map(([nodeId, tasks]) => ({
        nodeId,
        count: tasks.length
      }))
    });
    
    return { tasksToKeep, tasksToMigrate };
  }
}
