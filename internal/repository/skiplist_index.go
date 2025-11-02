package repository

import (
	"math/rand"
	"sync"
	"time"

	"github.com/jonnyjiang/decentralized-task-scheduler/internal/model"
)

// SkipListIndex 跳表索引（Phase 2.1优化）
// 用于快速查询下次执行时间在某个范围内的任务
// 时间复杂度：插入O(log n)、删除O(log n)、查询O(log n)
// 空间复杂度：O(n)
type SkipListIndex struct {
	head      *SkipListNode
	maxLevel  int
	level     int
	size      int64
	mu        sync.RWMutex
	rand      *rand.Rand
}

// SkipListNode 跳表节点
type SkipListNode struct {
	task    *model.Task
	score   int64  // NextRunAt的Unix时间戳（毫秒）
	forward []*SkipListNode
}

const (
	maxSkipListLevel = 32  // 最大层级
	skipListP        = 0.25 // 晋升概率
)

// NewSkipListIndex 创建跳表索引
func NewSkipListIndex() *SkipListIndex {
	return &SkipListIndex{
		head: &SkipListNode{
			forward: make([]*SkipListNode, maxSkipListLevel),
		},
		maxLevel: maxSkipListLevel,
		level:    1,
		size:     0,
		rand:     rand.New(rand.NewSource(time.Now().UnixNano())),
	}
}

// Insert 插入任务
func (sl *SkipListIndex) Insert(task *model.Task) bool {
	if task.NextRunAt == nil {
		return false
	}

	sl.mu.Lock()
	defer sl.mu.Unlock()

	score := task.NextRunAt.UnixMilli()

	// 查找插入位置
	update := make([]*SkipListNode, maxSkipListLevel)
	current := sl.head

	for i := sl.level - 1; i >= 0; i-- {
		for current.forward[i] != nil {
			if current.forward[i].score < score {
				current = current.forward[i]
			} else if current.forward[i].score == score && current.forward[i].task.ID < task.ID {
				// 相同时间，按ID排序
				current = current.forward[i]
			} else {
				break
			}
		}
		update[i] = current
	}

	// 检查是否已存在
	current = current.forward[0]
	if current != nil && current.score == score && current.task.ID == task.ID {
		// 更新现有节点
		current.task = task
		return true
	}

	// 随机生成层级
	newLevel := sl.randomLevel()
	if newLevel > sl.level {
		for i := sl.level; i < newLevel; i++ {
			update[i] = sl.head
		}
		sl.level = newLevel
	}

	// 创建新节点
	newNode := &SkipListNode{
		task:    task,
		score:   score,
		forward: make([]*SkipListNode, newLevel),
	}

	// 插入节点
	for i := 0; i < newLevel; i++ {
		newNode.forward[i] = update[i].forward[i]
		update[i].forward[i] = newNode
	}

	sl.size++
	return true
}

// Delete 删除任务
func (sl *SkipListIndex) Delete(taskID string) bool {
	sl.mu.Lock()
	defer sl.mu.Unlock()

	// 查找节点
	update := make([]*SkipListNode, maxSkipListLevel)
	current := sl.head

	for i := sl.level - 1; i >= 0; i-- {
		for current.forward[i] != nil && current.forward[i].task.ID < taskID {
			current = current.forward[i]
		}
		update[i] = current
	}

	current = current.forward[0]
	if current == nil || current.task.ID != taskID {
		return false
	}

	// 删除节点
	for i := 0; i < sl.level; i++ {
		if update[i].forward[i] != current {
			break
		}
		update[i].forward[i] = current.forward[i]
	}

	// 调整层级
	for sl.level > 1 && sl.head.forward[sl.level-1] == nil {
		sl.level--
	}

	sl.size--
	return true
}

// RangeQuery 范围查询（查找NextRunAt在[startTime, endTime]之间的任务）
func (sl *SkipListIndex) RangeQuery(startTime, endTime int64, limit int) []*model.Task {
	sl.mu.RLock()
	defer sl.mu.RUnlock()

	var tasks []*model.Task
	current := sl.head

	// 找到第一个 >= startTime 的节点
	for i := sl.level - 1; i >= 0; i-- {
		for current.forward[i] != nil && current.forward[i].score < startTime {
			current = current.forward[i]
		}
	}

	// 收集范围内的任务
	current = current.forward[0]
	for current != nil && current.score <= endTime {
		tasks = append(tasks, current.task)
		if limit > 0 && len(tasks) >= limit {
			break
		}
		current = current.forward[0]
	}

	return tasks
}

// GetTasksDueBefore 获取NextRunAt小于等于指定时间的所有任务
func (sl *SkipListIndex) GetTasksDueBefore(beforeTime int64, limit int) []*model.Task {
	sl.mu.RLock()
	defer sl.mu.RUnlock()

	var tasks []*model.Task
	current := sl.head.forward[0]

	for current != nil && current.score <= beforeTime {
		tasks = append(tasks, current.task)
		if limit > 0 && len(tasks) >= limit {
			break
		}
		current = current.forward[0]
	}

	return tasks
}

// Get 根据任务ID查找任务
func (sl *SkipListIndex) Get(taskID string) *model.Task {
	sl.mu.RLock()
	defer sl.mu.RUnlock()

	current := sl.head
	for i := sl.level - 1; i >= 0; i-- {
		for current.forward[i] != nil && current.forward[i].task.ID < taskID {
			current = current.forward[i]
		}
	}

	current = current.forward[0]
	if current != nil && current.task.ID == taskID {
		return current.task
	}

	return nil
}

// Size 返回索引中的任务数量
func (sl *SkipListIndex) Size() int64 {
	sl.mu.RLock()
	defer sl.mu.RUnlock()
	return sl.size
}

// Clear 清空索引
func (sl *SkipListIndex) Clear() {
	sl.mu.Lock()
	defer sl.mu.Unlock()

	sl.head = &SkipListNode{
		forward: make([]*SkipListNode, maxSkipListLevel),
	}
	sl.level = 1
	sl.size = 0
}

// randomLevel 随机生成层级
func (sl *SkipListIndex) randomLevel() int {
	level := 1
	for level < sl.maxLevel && sl.rand.Float64() < skipListP {
		level++
	}
	return level
}

// GetMetrics 获取跳表统计信息
func (sl *SkipListIndex) GetMetrics() SkipListMetrics {
	sl.mu.RLock()
	defer sl.mu.RUnlock()

	return SkipListMetrics{
		Size:     sl.size,
		Level:    sl.level,
		MaxLevel: sl.maxLevel,
	}
}

// SkipListMetrics 跳表统计信息
type SkipListMetrics struct {
	Size     int64 `json:"size"`
	Level    int   `json:"level"`
	MaxLevel int   `json:"maxLevel"`
}
