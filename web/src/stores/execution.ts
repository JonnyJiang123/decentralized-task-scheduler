import { defineStore } from 'pinia'
import { ref } from 'vue'
import { executionApi } from '@/api/execution'
import type { Execution, ExecutionStats, Pagination } from '@/types'

export const useExecutionStore = defineStore('execution', () => {
  const executions = ref<Execution[]>([])
  const stats = ref<ExecutionStats | null>(null)
  const pagination = ref<Pagination>({
    page: 1,
    pageSize: 20,
    total: 0,
    totalPage: 0
  })
  const loading = ref(false)

  // 加载执行记录列表
  async function loadExecutions(params?: { page?: number; pageSize?: number; taskId?: string }) {
    loading.value = true
    try {
      const response = await executionApi.list(params)
      executions.value = response.executions
      pagination.value = response.pagination
    } catch (error) {
      console.error('Failed to load executions:', error)
      throw error
    } finally {
      loading.value = false
    }
  }

  // 加载统计数据
  async function loadStats(params?: { startTime?: string; endTime?: string }) {
    loading.value = true
    try {
      stats.value = await executionApi.getStats(params)
    } catch (error) {
      console.error('Failed to load stats:', error)
      throw error
    } finally {
      loading.value = false
    }
  }

  // 清理旧记录
  async function cleanup(days: number = 30) {
    loading.value = true
    try {
      await executionApi.cleanup(days)
      await loadExecutions()
    } catch (error) {
      console.error('Failed to cleanup:', error)
      throw error
    } finally {
      loading.value = false
    }
  }

  return {
    executions,
    stats,
    pagination,
    loading,
    loadExecutions,
    loadStats,
    cleanup
  }
})
