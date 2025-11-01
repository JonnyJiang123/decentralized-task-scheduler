export type TaskType = 'once' | 'delayed' | 'periodic' | 'cron'
export type TaskStatus = 'active' | 'paused' | 'completed' | 'failed'

export interface Task {
  id: string
  name: string
  url: string
  method?: string
  headers?: string
  body?: string
  type: TaskType
  cronExpr?: string
  interval?: number
  timeout: number
  retryCount: number
  retryDelay?: number
  status: TaskStatus
  description?: string
  nextRunAt?: string
  lastRunAt?: string
  executionCount: number
  createdAt: string
  updatedAt: string
}

export interface CreateTaskRequest {
  id?: string
  name: string
  url: string
  method?: string
  headers?: string
  body?: string
  type: TaskType
  cronExpr?: string
  interval?: number
  timeout: number
  retryCount: number
  retryDelay?: number
  description?: string
  startTime?: string
}

export interface UpdateTaskRequest {
  name?: string
  url?: string
  method?: string
  headers?: string
  body?: string
  cronExpr?: string
  interval?: number
  timeout?: number
  retryCount?: number
  retryDelay?: number
  description?: string
}

export interface Execution {
  id: number
  taskId: string
  taskName: string
  success: boolean
  startTime: number
  endTime: number
  duration: number
  error?: string
  response?: string
  workerId: string
  createdAt: string
}

export interface ExecutionStats {
  totalExecutions: number
  successCount: number
  failureCount: number
  averageDuration: number
}

export interface Pagination {
  page: number
  pageSize: number
  total: number
  totalPage: number
}

export interface TaskListResponse {
  tasks: Task[]
  pagination: Pagination
}

export interface ExecutionListResponse {
  executions: Execution[]
  pagination: Pagination
}
