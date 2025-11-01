// 任务类型定义
export type TaskType = 'once' | 'delayed' | 'periodic' | 'cron';

export interface Task {
  id: string; // 使用字符串ID以便在分布式环境中唯一标识
  name: string; // 任务名称
  type: TaskType;
  url: string; // HTTP请求URL
  params?: Record<string, string>; // HTTP请求参数
  delay?: number; // 延迟执行的毫秒数
  interval?: number; // 定期执行的时间间隔（毫秒）
  cronExpression?: string; // cron表达式
  createdAt: number; // 创建时间戳
  updatedAt: number; // 更新时间戳
  lastRunAt?: number; // 上次运行时间
  nextRunAt: number; // 下次运行时间
  executionCount: number; // 执行次数
  status: 'active' | 'paused'; // 任务状态
  timeout?: number; // 任务超时时间（毫秒）
  retryCount?: number; // 重试次数
  retryInterval?: number; // 重试间隔
  workerId?: string; // 执行任务的worker ID
}

// 任务执行结果
export interface TaskResult {
  taskId: string;
  taskName: string; // 任务名称，方便在日志中显示
  success: boolean;
  startTime: number;
  endTime: number;
  duration: number;
  error?: string;
  response?: string;
  workerId: string;
}

// 调度器接口
export interface TaskScheduler {
  addTask(task: Omit<Task, 'id' | 'createdAt' | 'updatedAt' | 'executionCount' | 'nextRunAt'>): Promise<string>;
  updateTask(taskId: string, task: Partial<Task>): Promise<boolean>;
  deleteTask(taskId: string): Promise<boolean>;
  getTask(taskId: string): Promise<Task | null>;
  getAllTasks(status?: 'active' | 'paused'): Promise<Task[]>;
  pauseTask(taskId: string): Promise<boolean>;
  resumeTask(taskId: string): Promise<boolean>;
  start(): Promise<void>;
  stop(): Promise<void>;
}

// 工作节点接口
export interface WorkerNode {
  id: string;
  status: 'online' | 'offline';
  lastHeartbeat: number;
  load: number; // 0-100的负载值
  tasksRunning: number;
  tasksQueued: number;
}

// 集群管理器接口
export interface ClusterManager {
  registerWorker(worker: WorkerNode): Promise<void>;
  unregisterWorker(workerId: string): Promise<void>;
  updateWorkerStatus(workerId: string, status: Partial<WorkerNode>): Promise<void>;
  getWorkers(): Promise<WorkerNode[]>;
  getAvailableWorkers(): Promise<WorkerNode[]>;
  assignTask(taskId: string): Promise<string | null>; // 返回分配的worker ID
}

// 日志级别
export type LogLevel = 'info' | 'warn' | 'error' | 'debug' | 'off';

// 日志处理器接口
export interface Logger {
  log(level: LogLevel, message: string, metadata?: Record<string, any>): void;
}