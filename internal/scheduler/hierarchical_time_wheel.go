package scheduler

import (
	"sync"
	"time"

	"github.com/jonnyjiang/decentralized-task-scheduler/internal/model"

)

// HierarchicalTimeWheel 多级时间轮调度器（千万级任务优化）
// Phase 1.2: 实现4级时间轮（秒->分->时->天），每级4096个槽位
// 支持从1秒到约47天的任务调度
type HierarchicalTimeWheel struct {
	// 4级时间轮
	secondWheel *SingleTimeWheel // 秒级：4096槽 * 1秒 = 68分钟
	minuteWheel *SingleTimeWheel // 分级：4096槽 * 1分钟 = 68小时
	hourWheel   *SingleTimeWheel // 时级：4096槽 * 1小时 = 170天
	dayWheel    *SingleTimeWheel // 日级：4096槽 * 1天 = 11年

	taskIndex map[string]*model.Task // 任务索引（快速查找）
	mu        sync.RWMutex           // 读写锁
	stopCh    chan struct{}          // 停止信号
}

// SingleTimeWheel 单层时间轮
type SingleTimeWheel struct {
	slots        [][]*model.Task  // 时间槽
	currentSlot  int              // 当前槽位
	slotDuration time.Duration    // 槽位时长
	numSlots     int              // 槽位数量
	mu           sync.RWMutex     // 读写锁
}

// NewHierarchicalTimeWheel 创建多级时间轮（千万级任务优化）
func NewHierarchicalTimeWheel() *HierarchicalTimeWheel {
	const slotsPerWheel = 4096 // Phase 1.2: 从512增加到4096

	return &HierarchicalTimeWheel{
		secondWheel: newSingleTimeWheel(time.Second, slotsPerWheel),
		minuteWheel: newSingleTimeWheel(time.Minute, slotsPerWheel),
		hourWheel:   newSingleTimeWheel(time.Hour, slotsPerWheel),
		dayWheel:    newSingleTimeWheel(24*time.Hour, slotsPerWheel),
		taskIndex:   make(map[string]*model.Task, 100000), // 预分配10万任务容量
		stopCh:      make(chan struct{}),
	}
}

// newSingleTimeWheel 创建单层时间轮
func newSingleTimeWheel(slotDuration time.Duration, numSlots int) *SingleTimeWheel {
	tw := &SingleTimeWheel{
		slots:        make([][]*model.Task, numSlots),
		currentSlot:  0,
		slotDuration: slotDuration,
		numSlots:     numSlots,
	}

	// 初始化每个槽，预分配容量减少扩容
	for i := 0; i < numSlots; i++ {
		tw.slots[i] = make([]*model.Task, 0, 16)
	}

	return tw
}

// AddTask 添加任务到多级时间轮
func (htw *HierarchicalTimeWheel) AddTask(task *model.Task) bool {
	if task.NextRunAt == nil {
		return false
	}

	now := time.Now()
	delay := task.NextRunAt.Sub(now)

	// 任务已过期，放入下一个秒级槽位
	if delay <= 0 {
		delay = time.Second
	}

	htw.mu.Lock()
	defer htw.mu.Unlock()

	// 去重检查
	if _, exists := htw.taskIndex[task.ID]; exists {
		return false
	}

	// 根据延迟时间选择合适的时间轮
	var added bool
	if delay < time.Minute*68 {
		// 68分钟内 -> 秒级时间轮
		added = htw.addToWheel(htw.secondWheel, task, delay)
	} else if delay < time.Hour*68 {
		// 68小时内 -> 分级时间轮
		added = htw.addToWheel(htw.minuteWheel, task, delay)
	} else if delay < 24*time.Hour*170 {
		// 170天内 -> 时级时间轮
		added = htw.addToWheel(htw.hourWheel, task, delay)
	} else {
		// 更长时间 -> 日级时间轮
		added = htw.addToWheel(htw.dayWheel, task, delay)
	}

	if added {
		htw.taskIndex[task.ID] = task
	}

	return added
}

// addToWheel 添加任务到指定时间轮
func (htw *HierarchicalTimeWheel) addToWheel(wheel *SingleTimeWheel, task *model.Task, delay time.Duration) bool {
	wheel.mu.Lock()
	defer wheel.mu.Unlock()

	slots := int(delay / wheel.slotDuration)
	if slots >= wheel.numSlots {
		return false
	}

	targetSlot := (wheel.currentSlot + slots) % wheel.numSlots
	wheel.slots[targetSlot] = append(wheel.slots[targetSlot], task)

	return true
}

// Tick 时间推进（秒级）
func (htw *HierarchicalTimeWheel) Tick() []*model.Task {
	htw.mu.Lock()
	defer htw.mu.Unlock()

	// 1. 推进秒级时间轮
	tasks := htw.tickWheel(htw.secondWheel)

	// 2. 如果秒级时间轮完成一圈，则推进分级时间轮
	if htw.secondWheel.currentSlot == 0 {
		minuteTasks := htw.tickWheel(htw.minuteWheel)
		// 将分级时间轮的任务降级到秒级时间轮
		for _, task := range minuteTasks {
			htw.cascadeTask(task)
		}

		// 3. 如果分级时间轮完成一圈，则推进时级时间轮
		if htw.minuteWheel.currentSlot == 0 {
			hourTasks := htw.tickWheel(htw.hourWheel)
			for _, task := range hourTasks {
				htw.cascadeTask(task)
			}

			// 4. 如果时级时间轮完成一圈，则推进日级时间轮
			if htw.hourWheel.currentSlot == 0 {
				dayTasks := htw.tickWheel(htw.dayWheel)
				for _, task := range dayTasks {
					htw.cascadeTask(task)
				}
			}
		}
	}

	return tasks
}

// tickWheel 推进单个时间轮
func (htw *HierarchicalTimeWheel) tickWheel(wheel *SingleTimeWheel) []*model.Task {
	wheel.mu.Lock()
	defer wheel.mu.Unlock()

	wheel.currentSlot = (wheel.currentSlot + 1) % wheel.numSlots
	tasks := wheel.slots[wheel.currentSlot]
	wheel.slots[wheel.currentSlot] = make([]*model.Task, 0, 16)

	return tasks
}

// cascadeTask 级联任务（从高级时间轮降级到低级时间轮）
func (htw *HierarchicalTimeWheel) cascadeTask(task *model.Task) {
	if task.NextRunAt == nil {
		return
	}

	now := time.Now()
	delay := task.NextRunAt.Sub(now)

	if delay <= 0 {
		delay = time.Second
	}

	// 重新添加到合适的时间轮
	if delay < time.Minute*68 {
		htw.addToWheel(htw.secondWheel, task, delay)
	} else if delay < time.Hour*68 {
		htw.addToWheel(htw.minuteWheel, task, delay)
	} else if delay < 24*time.Hour*170 {
		htw.addToWheel(htw.hourWheel, task, delay)
	} else {
		htw.addToWheel(htw.dayWheel, task, delay)
	}
}

// RemoveTaskFromIndex 从索引中删除任务
func (htw *HierarchicalTimeWheel) RemoveTaskFromIndex(taskID string) {
	htw.mu.Lock()
	delete(htw.taskIndex, taskID)
	htw.mu.Unlock()
}

// RemoveTask 从时间轮中移除任务
func (htw *HierarchicalTimeWheel) RemoveTask(taskID string) bool {
	htw.mu.Lock()
	defer htw.mu.Unlock()

	if _, exists := htw.taskIndex[taskID]; !exists {
		return false
	}

	// 从所有时间轮中移除（因为我们不知道它在哪一层）
	htw.removeFromWheel(htw.secondWheel, taskID)
	htw.removeFromWheel(htw.minuteWheel, taskID)
	htw.removeFromWheel(htw.hourWheel, taskID)
	htw.removeFromWheel(htw.dayWheel, taskID)

	delete(htw.taskIndex, taskID)
	return true
}

// removeFromWheel 从单个时间轮中移除任务
func (htw *HierarchicalTimeWheel) removeFromWheel(wheel *SingleTimeWheel, taskID string) {
	wheel.mu.Lock()
	defer wheel.mu.Unlock()

	for i := 0; i < wheel.numSlots; i++ {
		newTasks := make([]*model.Task, 0, len(wheel.slots[i]))
		for _, task := range wheel.slots[i] {
			if task.ID != taskID {
				newTasks = append(newTasks, task)
			}
		}
		wheel.slots[i] = newTasks
	}
}

// Size 返回任务总数
func (htw *HierarchicalTimeWheel) Size() int {
	htw.mu.RLock()
	defer htw.mu.RUnlock()
	return len(htw.taskIndex)
}

// GetMetrics 获取时间轮指标
func (htw *HierarchicalTimeWheel) GetMetrics() HierarchicalTimeWheelMetrics {
	htw.mu.RLock()
	defer htw.mu.RUnlock()

	return HierarchicalTimeWheelMetrics{
		TotalTasks:       len(htw.taskIndex),
		SecondWheelTasks: htw.countWheelTasks(htw.secondWheel),
		MinuteWheelTasks: htw.countWheelTasks(htw.minuteWheel),
		HourWheelTasks:   htw.countWheelTasks(htw.hourWheel),
		DayWheelTasks:    htw.countWheelTasks(htw.dayWheel),
	}
}

// countWheelTasks 统计单个时间轮的任务数
func (htw *HierarchicalTimeWheel) countWheelTasks(wheel *SingleTimeWheel) int {
	wheel.mu.RLock()
	defer wheel.mu.RUnlock()

	count := 0
	for _, slot := range wheel.slots {
		count += len(slot)
	}
	return count
}

// HierarchicalTimeWheelMetrics 多级时间轮指标
type HierarchicalTimeWheelMetrics struct {
	TotalTasks       int `json:"totalTasks"`
	SecondWheelTasks int `json:"secondWheelTasks"`
	MinuteWheelTasks int `json:"minuteWheelTasks"`
	HourWheelTasks   int `json:"hourWheelTasks"`
	DayWheelTasks    int `json:"dayWheelTasks"`
}

// Stop 停止时间轮
func (htw *HierarchicalTimeWheel) Stop() {
	close(htw.stopCh)
}
