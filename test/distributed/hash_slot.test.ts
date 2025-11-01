/**
 * 哈希槽管理器测试
 */

import { describe, test, expect, beforeEach } from 'bun:test';
import { HashSlotManager, HASH_SLOTS_COUNT } from '../../src/common/hash_slot_manager';
import { HighPerformanceLogger } from '../../src/common/logger';

describe('HashSlotManager', () => {
  let manager: HashSlotManager;
  let logger: HighPerformanceLogger;

  beforeEach(() => {
    logger = new HighPerformanceLogger();
    logger.setLevel('debug');
    manager = new HashSlotManager(logger);
  });

  test('should calculate hash slot for task ID', () => {
    const taskId1 = 'task-1';
    const taskId2 = 'task-2';
    
    const slot1 = manager.getSlot(taskId1);
    const slot2 = manager.getSlot(taskId2);
    
    expect(slot1).toBeGreaterThanOrEqual(0);
    expect(slot1).toBeLessThan(HASH_SLOTS_COUNT);
    expect(slot2).toBeGreaterThanOrEqual(0);
    expect(slot2).toBeLessThan(HASH_SLOTS_COUNT);
    
    // 相同ID应该得到相同槽位
    expect(manager.getSlot(taskId1)).toBe(slot1);
    expect(manager.getSlot(taskId2)).toBe(slot2);
  });

  test('should assign slots to nodes', () => {
    const node1Slots = [0, 1, 2, 100, 200];
    const node2Slots = [3, 4, 5, 300, 400];
    
    manager.assignSlots('node-1', node1Slots);
    manager.assignSlots('node-2', node2Slots);
    
    expect(manager.getNodeSlots('node-1')).toEqual(node1Slots.sort((a, b) => a - b));
    expect(manager.getNodeSlots('node-2')).toEqual(node2Slots.sort((a, b) => a - b));
    
    expect(manager.getSlotNode(0)).toBe('node-1');
    expect(manager.getSlotNode(3)).toBe('node-2');
  });

  test('should check if task is owned by node', () => {
    manager.assignSlots('node-1', [0, 1, 2]);
    manager.assignSlots('node-2', [3, 4, 5]);
    
    // 需要找到映射到这些槽位的任务ID
    let taskInSlot0: string | null = null;
    let taskInSlot3: string | null = null;
    
    // 尝试多个任务ID直到找到映射到目标槽位的
    for (let i = 0; i < 10000; i++) {
      const taskId = `task-${i}`;
      const slot = manager.getSlot(taskId);
      if (slot === 0 && !taskInSlot0) {
        taskInSlot0 = taskId;
      }
      if (slot === 3 && !taskInSlot3) {
        taskInSlot3 = taskId;
      }
      if (taskInSlot0 && taskInSlot3) break;
    }
    
    if (taskInSlot0) {
      expect(manager.isTaskOwnedByNode(taskInSlot0, 'node-1')).toBe(true);
      expect(manager.isTaskOwnedByNode(taskInSlot0, 'node-2')).toBe(false);
    }
    
    if (taskInSlot3) {
      expect(manager.isTaskOwnedByNode(taskInSlot3, 'node-2')).toBe(true);
      expect(manager.isTaskOwnedByNode(taskInSlot3, 'node-1')).toBe(false);
    }
  });

  test('should rebalance slots across nodes', () => {
    const nodeIds = ['node-1', 'node-2', 'node-3'];
    const assignments = manager.rebalanceSlots(nodeIds);
    
    // 检查所有槽位都被分配
    let totalAssigned = 0;
    for (const [nodeId, slots] of assignments) {
      totalAssigned += slots.length;
      expect(nodeIds).toContain(nodeId);
    }
    expect(totalAssigned).toBe(HASH_SLOTS_COUNT);
    
    // 检查分配相对均匀
    const avgSlotsPerNode = HASH_SLOTS_COUNT / nodeIds.length;
    for (const slots of assignments.values()) {
      expect(Math.abs(slots.length - avgSlotsPerNode)).toBeLessThan(2);
    }
  });

  test('should remove node slots', () => {
    manager.assignSlots('node-1', [0, 1, 2]);
    manager.assignSlots('node-2', [3, 4, 5]);
    
    manager.removeNode('node-1');
    
    expect(manager.getNodeSlots('node-1')).toEqual([]);
    expect(manager.getSlotNode(0)).toBeNull();
    expect(manager.getSlotNode(1)).toBeNull();
    expect(manager.getSlotNode(2)).toBeNull();
    
    // node-2的槽位不受影响
    expect(manager.getSlotNode(3)).toBe('node-2');
  });

  test('should export and import slot map', () => {
    manager.assignSlots('node-1', [0, 1, 2, 100]);
    manager.assignSlots('node-2', [3, 4, 5, 200]);
    
    const exported = manager.exportSlotMap();
    
    const newManager = new HashSlotManager(logger);
    newManager.importSlotMap(exported);
    
    expect(newManager.getNodeSlots('node-1')).toEqual([0, 1, 2, 100]);
    expect(newManager.getNodeSlots('node-2')).toEqual([3, 4, 5, 200]);
    expect(newManager.getSlotNode(0)).toBe('node-1');
    expect(newManager.getSlotNode(3)).toBe('node-2');
  });

  test('should get unassigned slots', () => {
    manager.assignSlots('node-1', [0, 1, 2]);
    
    const unassigned = manager.getUnassignedSlots();
    
    expect(unassigned).toHaveLength(HASH_SLOTS_COUNT - 3);
    expect(unassigned).not.toContain(0);
    expect(unassigned).not.toContain(1);
    expect(unassigned).not.toContain(2);
  });

  test('should provide statistics', () => {
    manager.assignSlots('node-1', [0, 1, 2, 3, 4]);
    manager.assignSlots('node-2', [5, 6, 7, 8, 9]);
    
    const stats = manager.getStats();
    
    expect(stats.totalSlots).toBe(HASH_SLOTS_COUNT);
    expect(stats.assignedSlots).toBe(10);
    expect(stats.unassignedSlots).toBe(HASH_SLOTS_COUNT - 10);
    expect(stats.nodeCount).toBe(2);
    expect(stats.averageSlotsPerNode).toBe(5);
  });

  test('should handle slot reassignment', () => {
    manager.assignSlots('node-1', [0, 1, 2]);
    expect(manager.getSlotNode(0)).toBe('node-1');
    
    // 重新分配槽位0给node-2
    manager.assignSlots('node-2', [0, 3, 4]);
    
    expect(manager.getSlotNode(0)).toBe('node-2');
    expect(manager.getNodeSlots('node-1')).toEqual([1, 2]);
    expect(manager.getNodeSlots('node-2')).toEqual([0, 3, 4]);
  });

  test('CRC16 hash should distribute evenly', () => {
    const distribution = new Map<number, number>();
    
    // 测试10000个任务ID的分布
    for (let i = 0; i < 10000; i++) {
      const slot = manager.getSlot(`task-${i}`);
      distribution.set(slot, (distribution.get(slot) || 0) + 1);
    }
    
    // 检查分布相对均匀（没有槽位有过多任务）
    const maxPerSlot = Math.max(...Array.from(distribution.values()));
    const minPerSlot = Math.min(...Array.from(distribution.values()));
    
    // 10000个任务分布到16384个槽位，平均每个槽位0.61个任务
    // 由于任务数量远小于槽位数，大部分槽位会是空的，这是正常的
    const avgPerSlot = 10000 / HASH_SLOTS_COUNT;
    
    // 检查最大值合理（不应该有单个槽位包含过多任务）
    expect(maxPerSlot).toBeLessThan(10); // 最多不超过10个
    
    // 检查有一定数量的槽位被使用
    const usedSlots = distribution.size;
    expect(usedSlots).toBeGreaterThan(5000); // 至少50%的槽位被使用
  });
});
