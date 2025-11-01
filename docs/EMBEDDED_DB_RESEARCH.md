# 嵌入式数据库调研

## 需求分析

### 当前问题
1. 文件存储（JSON）性能差，不适合生产环境
2. MySQL 需要额外部署，增加运维复杂度
3. 需要一个轻量级、高性能、零配置的嵌入式数据库

### 关键需求
- ✅ 零配置，嵌入式部署
- ✅ 高性能读写
- ✅ 支持 TypeScript/Bun
- ✅ ACID 事务支持
- ✅ SQL 查询能力（可选）
- ✅ 小文件体积
- ✅ 跨平台支持

---

## 候选方案

### 1. **SQLite (bun:sqlite)** ⭐⭐⭐⭐⭐

#### 优势
- ✅ **Bun 内置支持**：`bun:sqlite` 原生模块，零依赖
- ✅ **性能优异**：C 语言实现，极快的读写速度
- ✅ **成熟稳定**：30+ 年历史，被广泛应用
- ✅ **零配置**：单文件数据库，自动创建
- ✅ **完整 SQL**：标准 SQL 语法
- ✅ **ACID 事务**：完整事务支持
- ✅ **小巧轻量**：嵌入式设计，无需独立进程

#### 使用示例
```typescript
import { Database } from "bun:sqlite";

const db = new Database("mydb.sqlite");
db.run("CREATE TABLE IF NOT EXISTS tasks (id INTEGER PRIMARY KEY, name TEXT)");
db.run("INSERT INTO tasks (name) VALUES (?)", ["Task 1"]);
const rows = db.query("SELECT * FROM tasks").all();
```

#### 适用场景
- ✅ 单机部署
- ✅ 中小规模数据（百万级）
- ✅ 读多写少
- ✅ 需要 SQL 查询能力

#### 性能指标
- 插入速度：50,000+ ops/s（事务批量）
- 查询速度：100,000+ ops/s（索引）
- 文件大小：数据库文件动态增长

---

### 2. **DuckDB (duckdb-node)** ⭐⭐⭐⭐

#### 优势
- ✅ **OLAP 优化**：列式存储，适合分析查询
- ✅ **高性能**：比 SQLite 更快的复杂查询
- ✅ **丰富功能**：支持 JSON、Array、Window Functions
- ✅ **零配置**：嵌入式设计
- ✅ **完整 SQL**：PostgreSQL 兼容语法

#### 劣势
- ❌ **非 Bun 原生**：需要安装 npm 包
- ❌ **较大体积**：约 30MB
- ❌ **写入较慢**：优化读取，写入不如 SQLite

#### 使用示例
```typescript
import duckdb from 'duckdb';

const db = new duckdb.Database(':memory:');
db.run('CREATE TABLE tasks (id INTEGER, name VARCHAR)');
db.run('INSERT INTO tasks VALUES (1, "Task 1")');
```

#### 适用场景
- ✅ 分析查询（聚合、统计）
- ✅ 大数据量读取
- ❌ 高频写入

---

### 3. **LevelDB (classic-level)** ⭐⭐⭐

#### 优势
- ✅ **极简 KV 存储**：键值对存储，API 简单
- ✅ **高性能写入**：LSM-tree 设计，写入快
- ✅ **轻量级**：体积小
- ✅ **Google 出品**：稳定可靠

#### 劣势
- ❌ **无 SQL**：只支持 key-value，无查询能力
- ❌ **需要额外抽象**：需要自己设计索引
- ❌ **非 Bun 原生**：需要 npm 包

#### 使用示例
```typescript
import { Level } from 'classic-level';

const db = new Level('./mydb');
await db.put('task:1', JSON.stringify({ name: 'Task 1' }));
const value = await db.get('task:1');
```

#### 适用场景
- ✅ 简单 KV 存储
- ✅ 高频写入
- ❌ 复杂查询

---

### 4. **LMDB (lmdb-js)** ⭐⭐⭐

#### 优势
- ✅ **极快读取**：内存映射，零拷贝
- ✅ **ACID 事务**：完整事务支持
- ✅ **多进程安全**：支持多进程并发访问

#### 劣势
- ❌ **KV 存储**：无 SQL 能力
- ❌ **API 复杂**：相比 SQLite 更难用
- ❌ **非 Bun 原生**

---

### 5. **IndexedDB (fake-indexeddb)** ⭐⭐

#### 优势
- ✅ **浏览器兼容**：Web API 标准
- ✅ **异步设计**：非阻塞

#### 劣势
- ❌ **Node/Bun 需要 polyfill**：不是原生支持
- ❌ **API 复杂**：回调地狱
- ❌ **性能一般**

---

## 综合对比

| 数据库 | Bun原生 | 性能 | SQL | 易用性 | 推荐度 |
|--------|---------|------|-----|--------|--------|
| **SQLite (bun:sqlite)** | ✅ | ⭐⭐⭐⭐⭐ | ✅ | ⭐⭐⭐⭐⭐ | ⭐⭐⭐⭐⭐ |
| DuckDB | ❌ | ⭐⭐⭐⭐⭐ | ✅ | ⭐⭐⭐⭐ | ⭐⭐⭐⭐ |
| LevelDB | ❌ | ⭐⭐⭐⭐ | ❌ | ⭐⭐⭐ | ⭐⭐⭐ |
| LMDB | ❌ | ⭐⭐⭐⭐⭐ | ❌ | ⭐⭐ | ⭐⭐⭐ |
| IndexedDB | ❌ | ⭐⭐ | ❌ | ⭐⭐ | ⭐⭐ |

---

## 推荐方案：**bun:sqlite**

### 选择理由

1. **Bun 原生支持**
   - 无需安装额外依赖
   - API 简洁直观
   - 性能最优（无 JS ↔ Native 开销）

2. **性能优异**
   - 单文件数据库，IO 高效
   - 支持索引和查询优化
   - 事务批量写入速度快

3. **成熟稳定**
   - SQLite 被广泛应用于生产环境
   - 数十亿设备在使用
   - 文档完善，社区活跃

4. **功能完整**
   - 完整 SQL 支持
   - ACID 事务
   - 外键约束
   - 触发器、视图

5. **运维友好**
   - 零配置，自动创建数据库文件
   - 备份简单（复制 .sqlite 文件）
   - 跨平台兼容

### 数据模型设计

#### Tasks 表
```sql
CREATE TABLE IF NOT EXISTS tasks (
  id TEXT PRIMARY KEY,
  type TEXT NOT NULL,
  url TEXT NOT NULL,
  params TEXT, -- JSON string
  cron_expression TEXT,
  interval INTEGER,
  execute_at INTEGER,
  timeout INTEGER,
  retry_count INTEGER,
  retry_interval INTEGER,
  status TEXT NOT NULL,
  payload TEXT, -- JSON string
  next_run_at INTEGER,
  last_run_at INTEGER,
  execution_count INTEGER DEFAULT 0,
  created_at INTEGER NOT NULL,
  updated_at INTEGER NOT NULL
);

CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks(status);
CREATE INDEX IF NOT EXISTS idx_tasks_next_run_at ON tasks(next_run_at);
CREATE INDEX IF NOT EXISTS idx_tasks_type ON tasks(type);
```

#### Executions 表
```sql
CREATE TABLE IF NOT EXISTS executions (
  id INTEGER PRIMARY KEY AUTOINCREMENT,
  task_id TEXT NOT NULL,
  success INTEGER NOT NULL, -- 0/1 (boolean)
  start_time INTEGER NOT NULL,
  end_time INTEGER NOT NULL,
  duration INTEGER NOT NULL,
  error TEXT,
  response TEXT,
  worker_id TEXT NOT NULL,
  FOREIGN KEY (task_id) REFERENCES tasks(id) ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS idx_executions_task_id ON executions(task_id);
CREATE INDEX IF NOT EXISTS idx_executions_start_time ON executions(start_time DESC);
CREATE INDEX IF NOT EXISTS idx_executions_success ON executions(success);
```

---

## 实现计划

### Phase 1: 创建 SQLite Repository
- [ ] 实现 `SqliteTaskRepository`
- [ ] 实现 `SqliteExecutionRepository`
- [ ] 单元测试

### Phase 2: 集成到应用
- [ ] 更新 `createTaskRepository` 工厂函数
- [ ] 更新 `app.ts` 默认配置
- [ ] 迁移测试

### Phase 3: 性能优化
- [ ] 添加事务批处理
- [ ] 优化查询索引
- [ ] 连接池管理

### Phase 4: 数据迁移
- [ ] 提供从文件迁移到 SQLite 的工具
- [ ] 文档更新

---

## 性能预估

基于 `bun:sqlite` 官方 benchmark：

| 操作 | 性能 | 对比文件存储 |
|------|------|-------------|
| 插入 (单条) | ~10,000 ops/s | **100x 快** |
| 插入 (事务批量) | ~50,000 ops/s | **500x 快** |
| 查询 (索引) | ~100,000 ops/s | **1000x 快** |
| 查询 (全表扫描) | ~10,000 ops/s | **100x 快** |
| 数据库大小 | ~1.2x 数据 | vs. ~3x JSON |

---

## 结论

**强烈推荐使用 `bun:sqlite`** 作为默认嵌入式数据库：

✅ Bun 原生支持，零依赖  
✅ 性能优异，生产就绪  
✅ SQL 能力完整  
✅ 运维简单，备份方便  
✅ 成熟稳定，社区活跃  

**下一步**：实现 `SqliteTaskRepository` 和 `SqliteExecutionRepository`
