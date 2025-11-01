import api from './index'
import type {
  ExecutionListResponse,
  ExecutionStats,
  TrendStats,
} from "@/types";

export const executionApi = {
  // 获取执行记录列表
  list(params?: { page?: number; pageSize?: number; taskId?: string }) {
    return api.get<any, ExecutionListResponse>("/executions", { params });
  },

  // 获取执行记录详情
  get(id: string) {
    return api.get(`/executions/${id}`);
  },

  // 获取统计数据
  getStats(params?: { startTime?: string; endTime?: string }) {
    return api.get<any, ExecutionStats>("/executions/stats", { params });
  },

  // 获取全局趋势统计
  getTrendStats() {
    return api.get<any, TrendStats>("/executions/trend");
  },

  // 清理旧记录
  cleanup(days: number = 30) {
    return api.post(`/executions/cleanup?days=${days}`);
  },
};
