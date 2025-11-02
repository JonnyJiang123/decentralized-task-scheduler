# 页面截图补充指南

## 需要补充的截图

为了让 README.md 更加完善，需要补充以下页面的截图：

### 1. 任务管理页面 (`http://localhost:3000/tasks`)

**截图内容应包含：**
- 任务列表展示（至少 3-5 个任务示例）
- 任务类型标签（一次性、Cron、周期）
- 任务状态（运行中、已暂停）
- 操作按钮（暂停、恢复、删除、立即执行）
- 新建任务对话框

**截图保存位置：** `docs/images/tasks-page.png`

**README 中添加位置：** 第 "📊 系统界面" 章节，"任务管理页面" 小节下方

```markdown
![任务管理页面](docs/images/tasks-page.png)
```

---

### 2. 执行记录页面 (`http://localhost:3000/executions`)

**截图内容应包含：**
- 执行记录列表（显示成功/失败/超时状态）
- 执行时间、耗时
- 错误信息展示
- 分页或滚动加载效果

**截图保存位置：** `docs/images/executions-page.png`

**README 中添加位置：** 第 "📊 系统界面" 章节，"执行记录页面" 小节下方

```markdown
![执行记录页面](docs/images/executions-page.png)
```

---

### 3. 系统监控页面 (`http://localhost:3000/metrics`)

**截图内容应包含：**
- CPU/内存使用率显示
- 任务执行统计（成功/失败数量）
- Goroutine 数量
- 系统运行时长
- 实时更新的指标

**截图保存位置：** `docs/images/metrics-page.png`

**README 中添加位置：** 第 "📊 系统界面" 章节，"系统监控页面" 小节下方

```markdown
![系统监控页面](docs/images/metrics-page.png)
```

---

### 4. 集群监控页面 (`http://localhost:8081/cluster`) ⭐新增

**截图内容应包含：**
- 集群概览卡片（健康状态、Leader、节点数、任务数）
- 3个节点的详细指标卡片
  * 节点1（Leader）- 带金色边框
  * 节点2（Follower）
  * 节点3（Follower）
- CPU、内存、任务数的进度条
- 3个趋势图表（CPU、内存、任务执行）
- 自动刷新开关

**截图保存位置：** `docs/images/cluster-page.png`

**README 中添加位置：** 第 "📊 系统界面" 章节，"集群监控页面" 小节下方

```markdown
![集群监控页面](docs/images/cluster-page.png)
```

---

## 截图操作步骤

### 准备工作

1. **启动单机服务（用于前3个截图）：**
```bash
# Windows
start.bat

# Linux/Mac
./start.sh
```

2. **创建几个示例任务：**
```bash
# 示例1: Cron 任务
curl -X POST http://localhost:3000/api/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "name": "每小时数据同步",
    "cron_expr": "0 * * * *",
    "command": "curl https://api.example.com/sync",
    "timeout": 60,
    "max_retries": 3,
    "enabled": true
  }'

# 示例2: 周期任务
curl -X POST http://localhost:3000/api/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "name": "5分钟检查服务",
    "cron_expr": "*/5 * * * *",
    "command": "curl https://api.example.com/health",
    "timeout": 30,
    "max_retries": 1,
    "enabled": true
  }'

# 示例3: 一次性任务
curl -X POST http://localhost:3000/api/tasks \
  -H "Content-Type: application/json" \
  -d '{
    "name": "立即执行备份",
    "cron_expr": "",
    "command": "echo Backup completed",
    "timeout": 120,
    "max_retries": 0,
    "enabled": true
  }'
```

3. **启动集群（用于第4个截图）：**
```bash
# Windows
./scripts/start-cluster.ps1

# Linux/Mac
./scripts/start-cluster.sh
```

等待集群启动并选举完成（约 10 秒）

### 截图工具推荐

- **Windows**: Snipping Tool, Snagit, ShareX
- **Mac**: Command + Shift + 4
- **Linux**: GNOME Screenshot, Flameshot

### 截图要求

1. **分辨率**: 建议 1920x1080 或更高
2. **格式**: PNG（支持透明背景）
3. **内容完整**: 确保页面关键信息都在截图内
4. **清晰度**: 字体清晰可读
5. **大小**: 控制在 500KB 以内（可用 TinyPNG 压缩）

### 图片优化

使用在线工具压缩图片：
- [TinyPNG](https://tinypng.com/) - 无损压缩
- [Squoosh](https://squoosh.app/) - Google 图片优化工具

---

## 添加截图到 README

在 `README.md` 的 "📊 系统界面" 章节下，每个子章节标题后添加截图：

```markdown
### 1. 任务管理页面 (`/tasks`)
- 任务列表展示（名称、类型、状态、下次执行时间）
- 新建任务（支持一次性、Cron、间隔类型）
- 任务操作（暂停、恢复、删除、立即执行）
- 实时搜索过滤

![任务管理页面](docs/images/tasks-page.png)

### 2. 执行记录页面 (`/executions`)
- 执行历史记录
- 状态统计（成功/失败/超时）
- 执行耗时分析
- 错误信息展示

![执行记录页面](docs/images/executions-page.png)

### 3. 系统监控页面 (`/metrics`)
- CPU/内存使用率
- 任务执行统计
- Goroutine 数量
- 系统运行时长

![系统监控页面](docs/images/metrics-page.png)

### 4. 集群监控页面 (`/cluster`) ⭐新增
- **集群概览**：健康状态、Leader 节点、节点数、总任务数
- **节点详情**：每个节点的 CPU、内存、Goroutine、任务统计
- **实时趋势图**：CPU 使用率、内存使用、任务执行趋势（Chart.js）
- **自动刷新**：3秒自动刷新，可开关
- **Leader 标识**：Leader 节点高亮显示

![集群监控页面](docs/images/cluster-page.png)
```

---

## 创建图片目录

```bash
mkdir -p docs/images
```

---

## 提交截图

将截图文件添加到 Git 并提交：

```bash
git add docs/images/*.png
git commit -m "docs: 添加系统页面截图

- 任务管理页面截图
- 执行记录页面截图
- 系统监控页面截图
- 集群监控页面截图"
```

---

## 最终效果

添加截图后，README.md 将更加直观，让用户：
1. 快速了解系统界面风格
2. 直观看到各个功能模块
3. 提升项目专业性和可信度
4. 更容易决定是否使用该项目

---

**注意**: 由于截图需要手动操作，建议在以下情况下补充：
- 准备开源发布时
- 编写技术文档时
- 制作项目演示时
- 申请技术评审时
