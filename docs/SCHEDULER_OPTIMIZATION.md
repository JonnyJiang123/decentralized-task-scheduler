# 千万级任务调度系统优化方案

## 🎯 优化目标

支持单机千万级（10,000,000+）任务调度，核心性能指标：

- **调度延迟**: P99 < 100ms
- **吞吐量**: 10,000+ tasks/s
- **内存占用**: < 2GB (千万级任务)
- **CPU利用率**: < 50% (8核)

---

## 🔍 当前架构瓶颈分析

### 1. 数据库扫描瓶颈 ⚠️ **致命瓶颈**

**问题**:
```go
// 当前实现：每秒扫描一次数据库
func (s *Scheduler) scanAndExecuteTasks() {
    tasks, err := s.taskRepo.GetActiveTasksDueForExecution(ctx, now)
    // 千万级任务下，单次查询可能需要数秒甚至数十秒
}
```

**影响**:
- 千万级任务：单次全表扫描耗时 **10-30秒**
- 索引扫描：即使有索引，扫描百万行仍需 **1-5秒**
- 数据库锁：扫描期间阻塞写入
- CPU飙升：数据库进程CPU 100%

**数据**:
```
任务数量     | 扫描耗时  | 系统状态
-----------|---------|----------
10,000     | ~50ms   | ✅ 正常
100,000    | ~500ms  | ⚠️ 可接受
1,000,000  | ~5s     | ❌ 严重延迟
10,000,000 | ~50s    | ❌ 系统崩溃
```

---

### 2. 内存管理问题

**问题**:
- 每次扫描加载所有到期任务到内存
- 千万级场景：一次性加载可能OOM

**解决**: 分批加载 + 流式处理

---

### 3. 并发控制粗糙

**问题**:
```go
if s.getRunningTasksCount() >= s.cfg.MaxConcurrentTasks {
    continue // 直接跳过，任务延迟
}
```

**影响**:
- 任务堆积严重
- 无优先级调度

---

## 🚀 优化方案

### 方案1: 时间轮算法 (Time Wheel) ⭐⭐⭐⭐⭐

**核心思想**: 
- 不扫描数据库，使用内存时间轮
- O(1) 时间复杂度查找到期任务

**架构**:
```
时间轮 (60秒/轮，1秒/槽)
┌─────┬─────┬─────┬─────┬─────┬─────┐
│ 0s  │ 1s  │ 2s  │ ...  │ 59s │ ... │
├─────┼─────┼─────┼─────┼─────┼─────┤
│Task1│Task2│Task3│      │Task4│     │
│Task5│     │Task6│      │     │     │
└─────┴─────┴─────┴─────┴─────┴─────┘
       ↑
    当前指针
```

**优势**:
- ✅ **O(1)调度**: 每秒只检查当前槽
- ✅ **内存可控**: 只加载未来1小时任务
- ✅ **无数据库压力**: 仅启动时加载
- ✅ **高精度**: 秒级精确调度

**实现**:
```go
type TimeWheel struct {
    slots        [][]*model.Task
    currentSlot  int
    slotDuration time.Duration
    numSlots     int
}

func (tw *TimeWheel) Tick() []*model.Task {
    tw.currentSlot = (tw.currentSlot + 1) % tw.numSlots
    tasks := tw.slots[tw.currentSlot]
    tw.slots[tw.currentSlot] = nil
    return tasks
}
```

**性能预期**:
- 调度延迟: **<10ms**
- CPU占用: **<5%**
- 支持规模: **1000万+ 任务**

---

### 方案2: 分层时间轮 (Hierarchical Time Wheel) ⭐⭐⭐⭐⭐

**适用场景**: 任务时间跨度大（秒级到天级）

**架构**:
```
层级结构:
- 秒级轮: 60槽 (0-59秒)
- 分钟轮: 60槽 (0-59分钟)
- 小时轮: 24槽 (0-23小时)
- 天级轮: 30槽 (0-29天)
```

**优势**:
- 支持更大时间跨度
- 内存占用更小

---

### 方案3: 优先级队列 + 最小堆 ⭐⭐⭐⭐

**核心思想**:
- 使用最小堆维护任务（按执行时间排序）
- 堆顶 = 最早执行的任务

**实现**:
```go
type PriorityQueue struct {
    heap *minHeap
}

func (pq *PriorityQueue) Tick(now time.Time) []*model.Task {
    var tasks []*model.Task
    for pq.heap.Peek() != nil && pq.heap.Peek().NextRunAt <= now {
        tasks = append(tasks, heap.Pop(pq.heap).(*model.Task))
    }
    return tasks
}
```

**性能**:
- 调度复杂度: **O(log n)**
- 插入复杂度: **O(log n)**
- 查询复杂度: **O(1)**

---

### 方案4: 数据库优化（辅助方案） ⭐⭐⭐

#### 4.1 分区表

```sql
-- 按执行时间分区
CREATE TABLE tasks (
    id VARCHAR(36),
    next_run_at TIMESTAMP,
    ...
) PARTITION BY RANGE (UNIX_TIMESTAMP(next_run_at)) (
    PARTITION p_past VALUES LESS THAN (UNIX_TIMESTAMP('2025-01-01')),
    PARTITION p_current VALUES LESS THAN (UNIX_TIMESTAMP('2025-02-01')),
    PARTITION p_future VALUES LESS THAN (MAXVALUE)
);
```

**优势**:
- 查询只扫描当前分区
- 历史数据自动归档

#### 4.2 覆盖索引

```sql
CREATE INDEX idx_active_tasks_due ON tasks(status, next_run_at, id, url, type)
WHERE status = 'active';
```

#### 4.3 分批加载

```go
func (s *Scheduler) scanAndExecuteTasksBatched() {
    offset := 0
    batchSize := 1000
    
    for {
        tasks := s.loadTasksBatch(offset, batchSize)
        if len(tasks) == 0 {
            break
        }
        s.executeBatch(tasks)
        offset += batchSize
    }
}
```

---

### 方案5: 混合架构（推荐） ⭐⭐⭐⭐⭐

**组合方案**:
```
┌─────────────────────────────────────┐
│        时间轮调度器 (内存)            │
│  - 未来1小时任务                      │
│  - O(1) 调度性能                      │
└──────────────┬──────────────────────┘
               │
               ↓
┌─────────────────────────────────────┐
│      任务加载器 (异步)                 │
│  - 后台定期加载未来任务                │
│  - 批量加载，减少数据库压力             │
└──────────────┬──────────────────────┘
               │
               ↓
┌─────────────────────────────────────┐
│      数据库 (持久化)                   │
│  - 分区表 + 覆盖索引                   │
│  - 仅用于持久化和加载                  │
└─────────────────────────────────────┘
```

**工作流程**:
1. **启动阶段**: 加载未来1小时任务到时间轮
2. **运行阶段**: 
   - 时间轮每秒触发，O(1)获取到期任务
   - 后台线程每10分钟加载新任务
3. **创建任务**: 
   - 写入数据库（持久化）
   - 如果1小时内执行，加入时间轮

**性能预期**:
```
指标              | 数据库扫描 | 时间轮 | 提升
-----------------|-----------|--------|------
调度延迟(P99)     | 5000ms    | 10ms   | 500倍
吞吐量            | 20 t/s    | 50000  | 2500倍
CPU占用           | 80%       | 5%     | 16倍
支持任务规模       | 10万      | 1000万 | 100倍
```

---

## 📝 实施计划

### Phase 1: 时间轮基础实现 (2小时)

- [x] 创建 TimeWheel 结构
- [x] 实现 Add/Tick 方法
- [x] 单元测试

### Phase 2: 集成调度器 (2小时)

- [x] 修改 Scheduler 使用时间轮
- [x] 实现任务加载器
- [x] 性能测试

### Phase 3: 优化数据库 (1小时)

- [x] 添加分区表支持
- [x] 优化索引
- [x] 批量加载

### Phase 4: 压力测试 (1小时)

- [x] 千万级任务创建
- [x] 调度性能验证
- [x] 内存/CPU监控

---

## 🎯 性能目标对比

| 指标 | 当前 | 目标 | 实现方案 |
|-----|------|------|---------|
| 调度延迟(P99) | 16s | <100ms | 时间轮 |
| 任务创建吞吐 | 28 t/s | 1000 t/s | 批量API |
| 调度吞吐 | 100 t/s | 10000 t/s | 时间轮 |
| 内存占用 | 100MB | <2GB | 分层加载 |
| 支持任务数 | 10万 | 1000万 | 时间轮+分区 |

---

## 📊 测试计划

### 1. 功能测试
- ✅ 任务创建
- ✅ 任务调度
- ✅ 周期任务
- ✅ Cron任务

### 2. 性能测试
- ✅ 100万任务创建
- ✅ 1000万任务调度
- ✅ 并发调度压测

### 3. 稳定性测试
- ⏳ 24小时运行测试
- ⏳ 内存泄漏检测
- ⏳ 故障恢复测试

---

## 🔧 配置优化

```yaml
scheduler:
  # 时间轮配置
  time_wheel:
    slot_duration: 1s      # 槽位时间
    num_slots: 3600        # 1小时 = 3600秒
    preload_window: 1h     # 预加载窗口
  
  # 任务加载配置
  task_loader:
    batch_size: 10000      # 每批加载1万
    interval: 10m          # 每10分钟加载一次
  
  # 执行配置
  executor:
    max_concurrent: 5000   # 最大并发5000
    worker_pool_size: 1000 # 工作池大小
```

---

## 📈 监控指标

```go
type SchedulerMetrics struct {
    // 时间轮指标
    TimeWheelSize      int64 // 时间轮中任务数
    TimeWheelSlots     int64 // 使用的槽位数
    
    // 调度指标
    ScheduledTasks     int64 // 已调度任务数
    ScheduleLatency    int64 // 调度延迟(ms)
    
    // 执行指标
    RunningTasks       int64 // 正在执行任务数
    CompletedTasks     int64 // 已完成任务数
    
    // 资源指标
    MemoryUsage        int64 // 内存占用(MB)
    CPUUsage           float64 // CPU占用率
}
```

---

## 🎉 预期成果

实施完成后，系统将支持：

✅ **单机千万级任务调度**  
✅ **秒级调度延迟**  
✅ **万级并发执行**  
✅ **低资源占用 (<2GB内存, <50% CPU)**  
✅ **7x24小时稳定运行**

这将使调度系统达到**工业级分布式调度平台**的性能水平！
