package scheduler

import (
	"sync"
	"time"

	"github.com/jonnyjiang/decentralized-task-scheduler/internal/model"
)

// TimeWheel 时间轮调度器
// 用于高性能任务调度，O(1)时间复杂度
type TimeWheel struct {
	slots        [][]*model.Task  // 时间槽，每个槽存储该时刻要执行的任务
	currentSlot  int              // 当前槽位指针
	slotDuration time.Duration    // 每个槽的时间跨度
	numSlots     int              // 槽位总数
	taskIndex    map[string]int   // 任务ID -> 槽位索引映射，用于快速查找
	mu           sync.RWMutex     // 读写锁
	stopCh       chan struct{}    // 停止信号
}

// NewTimeWheel 创建时间轮
// slotDuration: 每个槽的时间跨度（如1秒）
// numSlots: 槽位数量（如3600，表示1小时）
func NewTimeWheel(slotDuration time.Duration, numSlots int) *TimeWheel {
	tw := &TimeWheel{
		slots:        make([][]*model.Task, numSlots),
		currentSlot:  0, // 从槽位0开始
		slotDuration: slotDuration,
		numSlots:     numSlots,
		taskIndex:    make(map[string]int),
		stopCh:       make(chan struct{}),
	}
	
	// 初始化每个槽
	for i := 0; i < numSlots; i++ {
		tw.slots[i] = make([]*model.Task, 0, 100)
	}
	
	return tw
}

// Start 启动时间轮（现在只是占位，实际tick由GetTasksToExecute控制）
func (tw *TimeWheel) Start() {
	// 不再需要独立的ticker，因为timeWheelLoop会调用GetTasksToExecute
	// GetTasksToExecute内部会自己tick
}

// Stop 停止时间轮
func (tw *TimeWheel) Stop() {
	close(tw.stopCh)
}

// AddTask 添加任务到时间轮
// 返回false表示任务执行时间超出时间轮范围或任务已存在（去重）
func (tw *TimeWheel) AddTask(task *model.Task) bool {
	if task.NextRunAt == nil {
		return false
	}

	now := time.Now()
	delay := task.NextRunAt.Sub(now)
	
	// 任务已过期：放入下一个槽位，确保下一次tick时被执行
	if delay <= 0 {
		delay = tw.slotDuration
	}
	
	// 超出时间轮范围
	maxDelay := tw.slotDuration * time.Duration(tw.numSlots)
	if delay >= maxDelay {
		return false
	}

	tw.mu.Lock()
	defer tw.mu.Unlock()

	// 【关键去重】检查任务是否已存在于时间轮中
	// 避免TaskLoader在任务执行完成前重复加载同一个任务
	if _, exists := tw.taskIndex[task.ID]; exists {
		return false // 任务已在时间轮中，跳过
	}

	// 计算目标槽位
	slots := int(delay / tw.slotDuration)
	targetSlot := (tw.currentSlot + slots) % tw.numSlots

	// 添加到槽位
	tw.slots[targetSlot] = append(tw.slots[targetSlot], task)
	tw.taskIndex[task.ID] = targetSlot

	return true
}

// GetTasksToExecute 获取当前时刻应该执行的任务
// 【关键修复】先取当前槽位任务，再tick移动指针，确保同步
func (tw *TimeWheel) GetTasksToExecute() []*model.Task {
	tw.mu.Lock()
	defer tw.mu.Unlock()

	// 先取当前槽位的任务
	tasks := tw.slots[tw.currentSlot]
	
	// 清空当前槽位
	tw.slots[tw.currentSlot] = make([]*model.Task, 0, 100)
	
	// 然后tick移动到下一个槽位
	tw.currentSlot = (tw.currentSlot + 1) % tw.numSlots
	
	// 【重要】不立即删除taskIndex，让任务保持在索引中
	// 这样可以防止任务在执行期间被重复添加到时间轮
	// taskIndex将在任务执行完成后由调度器主动删除
	// for _, task := range tasks {
	// 	delete(tw.taskIndex, task.ID)
	// }

	return tasks
}

// RemoveTaskFromIndex 只从索引中删除任务（不删除槽位中的任务）
// 用于任务执行完成后清理索引，防止内存泄漏
func (tw *TimeWheel) RemoveTaskFromIndex(taskID string) {
	tw.mu.Lock()
	delete(tw.taskIndex, taskID)
	tw.mu.Unlock()
}

// RemoveTask 从时间轮中移除任务（包括槽位和索引）
func (tw *TimeWheel) RemoveTask(taskID string) bool {
	tw.mu.Lock()
	defer tw.mu.Unlock()

	slotIndex, exists := tw.taskIndex[taskID]
	if !exists {
		return false
	}

	// 从槽位中移除
	newTasks := make([]*model.Task, 0, len(tw.slots[slotIndex]))
	for _, task := range tw.slots[slotIndex] {
		if task.ID != taskID {
			newTasks = append(newTasks, task)
		}
	}
	tw.slots[slotIndex] = newTasks
	
	// 从索引中删除
	delete(tw.taskIndex, taskID)
	
	return true
}

// Size 返回时间轮中的任务总数
func (tw *TimeWheel) Size() int {
	tw.mu.RLock()
	defer tw.mu.RUnlock()
	return len(tw.taskIndex)
}

// GetMetrics 获取时间轮指标
func (tw *TimeWheel) GetMetrics() TimeWheelMetrics {
	tw.mu.RLock()
	defer tw.mu.RUnlock()

	usedSlots := 0
	for _, slot := range tw.slots {
		if len(slot) > 0 {
			usedSlots++
		}
	}

	return TimeWheelMetrics{
		TotalSlots:   tw.numSlots,
		UsedSlots:    usedSlots,
		TotalTasks:   len(tw.taskIndex),
		CurrentSlot:  tw.currentSlot,
		SlotDuration: tw.slotDuration,
	}
}

// TimeWheelMetrics 时间轮指标
type TimeWheelMetrics struct {
	TotalSlots   int           // 总槽位数
	UsedSlots    int           // 已使用槽位数
	TotalTasks   int           // 总任务数
	CurrentSlot  int           // 当前槽位
	SlotDuration time.Duration // 槽位时长
}
