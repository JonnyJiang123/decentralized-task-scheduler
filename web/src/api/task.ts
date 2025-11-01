import api from './index'
import type {
  Task,
  CreateTaskRequest,
  UpdateTaskRequest,
  TaskListResponse,
  TrendStats,
} from "@/types";

export const taskApi = {
  // 获取任务列表
  list(params?: { page?: number; pageSize?: number; status?: string; type?: string }) {
    return api.get<any, TaskListResponse>('/tasks', { params })
  },

  // 获取任务详情
  get(id: string) {
    return api.get<any, Task>(`/tasks/${id}`)
  },

  // 创建任务
  create(data: CreateTaskRequest) {
    return api.post<any, Task>('/tasks', data)
  },

  // 更新任务
  update(id: string, data: UpdateTaskRequest) {
    return api.put<any, Task>(`/tasks/${id}`, data)
  },

  // 删除任务
  delete(id: string) {
    return api.delete(`/tasks/${id}`)
  },

  // 暂停任务
  pause(id: string) {
    return api.post(`/tasks/${id}/pause`)
  },

  // 恢复任务
  resume(id: string) {
    return api.post(`/tasks/${id}/resume`)
  },

  // 获取任务执行记录
  getExecutions(taskId: string, params?: { page?: number; pageSize?: number }) {
    return api.get(`/tasks/${taskId}/executions`, { params })
  },

  // 获取任务统计
  getStats(taskId: string) {
    return api.get(`/tasks/${taskId}/stats`)
  },

  // 获取任务趋势统计
  getTrendStats(taskId: string) {
    return api.get<any, TrendStats>(`/tasks/${taskId}/trend`)
  }
}
