/**
 * 哈希槽管理器
 * 实现类似Redis Cluster的16384个哈希槽机制
 * 用于任务在集群节点间的分配和负载均衡
 */

import type { Logger } from '../core/interfaces';

export const HASH_SLOTS_COUNT = 16384;

/**
 * 槽位分配信息
 */
export interface SlotAssignment {
  nodeId: string;      // 节点ID
  slots: number[];     // 负责的槽位列表
}

/**
 * 哈希槽管理器
 */
export class HashSlotManager {
  private logger: Logger;
  private slotMap: Map<number, string>; // 槽位 -> 节点ID
  private nodeSlots: Map<string, Set<number>>; // 节点ID -> 槽位集合

  constructor(logger: Logger) {
    this.logger = logger;
    this.slotMap = new Map();
    this.nodeSlots = new Map();
  }

  /**
   * 计算任务ID对应的哈希槽
   * 使用CRC16算法（与Redis Cluster相同）
   */
  getSlot(taskId: string): number {
    const crc = this.crc16(taskId);
    return crc % HASH_SLOTS_COUNT;
  }

  /**
   * 为节点分配槽位
   */
  assignSlots(nodeId: string, slots: number[]): void {
    // 移除已分配给其他节点的槽位
    for (const slot of slots) {
      const currentNode = this.slotMap.get(slot);
      if (currentNode && currentNode !== nodeId) {
        const currentNodeSlots = this.nodeSlots.get(currentNode);
        if (currentNodeSlots) {
          currentNodeSlots.delete(slot);
        }
      }
      this.slotMap.set(slot, nodeId);
    }

    // 更新节点的槽位集合
    if (!this.nodeSlots.has(nodeId)) {
      this.nodeSlots.set(nodeId, new Set());
    }
    const nodeSlotSet = this.nodeSlots.get(nodeId)!;
    for (const slot of slots) {
      nodeSlotSet.add(slot);
    }

    this.logger.log('info', 'Slots assigned to node', {
      nodeId,
      slotCount: slots.length,
      slotRange: this.formatSlotRanges(slots)
    });
  }

  /**
   * 获取节点负责的槽位
   */
  getNodeSlots(nodeId: string): number[] {
    const slots = this.nodeSlots.get(nodeId);
    return slots ? Array.from(slots).sort((a, b) => a - b) : [];
  }

  /**
   * 获取槽位对应的节点
   */
  getSlotNode(slot: number): string | null {
    return this.slotMap.get(slot) || null;
  }

  /**
   * 检查任务是否属于指定节点
   */
  isTaskOwnedByNode(taskId: string, nodeId: string): boolean {
    const slot = this.getSlot(taskId);
    const ownerNode = this.slotMap.get(slot);
    return ownerNode === nodeId;
  }

  /**
   * 移除节点的所有槽位
   */
  removeNode(nodeId: string): void {
    const slots = this.nodeSlots.get(nodeId);
    if (slots) {
      for (const slot of slots) {
        this.slotMap.delete(slot);
      }
      this.nodeSlots.delete(nodeId);
      this.logger.log('info', 'Node removed from slot map', { nodeId });
    }
  }

  /**
   * 重新平衡槽位分配
   * 将所有槽位均匀分配给活跃节点
   */
  rebalanceSlots(nodeIds: string[]): Map<string, number[]> {
    if (nodeIds.length === 0) {
      this.logger.log('warn', 'No nodes available for slot rebalancing');
      return new Map();
    }

    // 清空现有分配
    this.slotMap.clear();
    this.nodeSlots.clear();

    const slotsPerNode = Math.floor(HASH_SLOTS_COUNT / nodeIds.length);
    const remainder = HASH_SLOTS_COUNT % nodeIds.length;
    const newAssignments = new Map<string, number[]>();

    let currentSlot = 0;

    for (let i = 0; i < nodeIds.length; i++) {
      const nodeId = nodeIds[i]!;
      const slotCount = slotsPerNode + (i < remainder ? 1 : 0);
      const slots: number[] = [];

      for (let j = 0; j < slotCount; j++) {
        slots.push(currentSlot);
        this.slotMap.set(currentSlot, nodeId);
        currentSlot++;
      }

      this.nodeSlots.set(nodeId, new Set(slots));
      newAssignments.set(nodeId, slots);
    }

    this.logger.log('info', 'Slots rebalanced', {
      nodeCount: nodeIds.length,
      assignments: Object.fromEntries(
        Array.from(newAssignments.entries()).map(([nodeId, slots]) => [
          nodeId,
          { count: slots.length, ranges: this.formatSlotRanges(slots) }
        ])
      )
    });

    return newAssignments;
  }

  /**
   * 获取所有槽位分配信息
   */
  getAllAssignments(): SlotAssignment[] {
    const assignments: SlotAssignment[] = [];
    
    for (const [nodeId, slotsSet] of this.nodeSlots.entries()) {
      assignments.push({
        nodeId,
        slots: Array.from(slotsSet).sort((a, b) => a - b)
      });
    }

    return assignments;
  }

  /**
   * 获取未分配的槽位
   */
  getUnassignedSlots(): number[] {
    const unassigned: number[] = [];
    for (let i = 0; i < HASH_SLOTS_COUNT; i++) {
      if (!this.slotMap.has(i)) {
        unassigned.push(i);
      }
    }
    return unassigned;
  }

  /**
   * 导出槽位映射（用于持久化或同步）
   */
  exportSlotMap(): Record<string, number[]> {
    const exported: Record<string, number[]> = {};
    for (const [nodeId, slotsSet] of this.nodeSlots.entries()) {
      exported[nodeId] = Array.from(slotsSet).sort((a, b) => a - b);
    }
    return exported;
  }

  /**
   * 导入槽位映射（用于恢复或同步）
   */
  importSlotMap(slotMap: Record<string, number[]>): void {
    this.slotMap.clear();
    this.nodeSlots.clear();

    for (const [nodeId, slots] of Object.entries(slotMap)) {
      this.assignSlots(nodeId, slots);
    }

    this.logger.log('info', 'Slot map imported', {
      nodeCount: Object.keys(slotMap).length,
      totalSlots: Array.from(this.slotMap.keys()).length
    });
  }

  /**
   * CRC16算法实现（与Redis Cluster相同）
   */
  private crc16(str: string): number {
    const crcTable = this.getCRC16Table();
    let crc = 0;

    for (let i = 0; i < str.length; i++) {
      const byte = str.charCodeAt(i) & 0xff;
      const tableIndex = ((crc >> 8) ^ byte) & 0xff;
      const tableValue = crcTable[tableIndex];
      if (tableValue !== undefined) {
        crc = ((crc << 8) ^ tableValue) & 0xffff;
      }
    }

    return crc;
  }

  /**
   * 获取CRC16查找表
   */
  private getCRC16Table(): number[] {
    const table: number[] = [];
    
    for (let i = 0; i < 256; i++) {
      let crc = i << 8;
      for (let j = 0; j < 8; j++) {
        crc = (crc & 0x8000) ? ((crc << 1) ^ 0x1021) : (crc << 1);
      }
      table.push(crc & 0xffff);
    }

    return table;
  }

  /**
   * 格式化槽位范围为易读字符串
   * 例如: [0,1,2,5,6,7] -> "0-2,5-7"
   */
  private formatSlotRanges(slots: number[]): string {
    if (slots.length === 0) return '';

    const sorted = [...slots].sort((a, b) => a - b);
    const ranges: string[] = [];
    let rangeStart = sorted[0]!;
    let rangeEnd = sorted[0]!;

    for (let i = 1; i < sorted.length; i++) {
      const current = sorted[i]!;
      if (current === rangeEnd + 1) {
        rangeEnd = current;
      } else {
        ranges.push(rangeStart === rangeEnd ? `${rangeStart}` : `${rangeStart}-${rangeEnd}`);
        rangeStart = current;
        rangeEnd = current;
      }
    }

    ranges.push(rangeStart === rangeEnd ? `${rangeStart}` : `${rangeStart}-${rangeEnd}`);
    return ranges.join(',');
  }

  /**
   * 获取槽位分配统计
   */
  getStats(): {
    totalSlots: number;
    assignedSlots: number;
    unassignedSlots: number;
    nodeCount: number;
    averageSlotsPerNode: number;
  } {
    const assignedSlots = this.slotMap.size;
    const nodeCount = this.nodeSlots.size;
    
    return {
      totalSlots: HASH_SLOTS_COUNT,
      assignedSlots,
      unassignedSlots: HASH_SLOTS_COUNT - assignedSlots,
      nodeCount,
      averageSlotsPerNode: nodeCount > 0 ? Math.round(assignedSlots / nodeCount) : 0
    };
  }
}
