import { defineStore } from 'pinia'
import { ref } from 'vue'
import { taskApi } from '@/api/task'
import type { Task, CreateTaskRequest, UpdateTaskRequest, Pagination } from '@/types'

export const useTaskStore = defineStore('task', () => {
  const tasks = ref<Task[]>([])
  const currentTask = ref<Task | null>(null)
  const pagination = ref<Pagination>({
    page: 1,
    pageSize: 10,
    total: 0,
    totalPage: 0
  })
  const loading = ref(false)

  // 加载任务列表
  async function loadTasks(params?: { page?: number; pageSize?: number; status?: string; type?: string }) {
    loading.value = true
    try {
      const response = await taskApi.list(params)
      tasks.value = response.tasks
      pagination.value = response.pagination
    } catch (error) {
      console.error('Failed to load tasks:', error)
      throw error
    } finally {
      loading.value = false
    }
  }

  // 加载任务详情
  async function loadTask(id: string) {
    loading.value = true
    try {
      currentTask.value = await taskApi.get(id)
    } catch (error) {
      console.error('Failed to load task:', error)
      throw error
    } finally {
      loading.value = false
    }
  }

  // 创建任务
  async function createTask(data: CreateTaskRequest) {
    loading.value = true
    try {
      const task = await taskApi.create(data)
      tasks.value.unshift(task)
      return task
    } catch (error) {
      console.error('Failed to create task:', error)
      throw error
    } finally {
      loading.value = false
    }
  }

  // 更新任务
  async function updateTask(id: string, data: UpdateTaskRequest) {
    loading.value = true
    try {
      const task = await taskApi.update(id, data)
      const index = tasks.value.findIndex(t => t.id === id)
      if (index !== -1) {
        tasks.value[index] = task
      }
      if (currentTask.value?.id === id) {
        currentTask.value = task
      }
      return task
    } catch (error) {
      console.error('Failed to update task:', error)
      throw error
    } finally {
      loading.value = false
    }
  }

  // 删除任务
  async function deleteTask(id: string) {
    loading.value = true
    try {
      await taskApi.delete(id)
      tasks.value = tasks.value.filter(t => t.id !== id)
    } catch (error) {
      console.error('Failed to delete task:', error)
      throw error
    } finally {
      loading.value = false
    }
  }

  // 暂停任务
  async function pauseTask(id: string) {
    try {
      await taskApi.pause(id)
      const task = tasks.value.find(t => t.id === id)
      if (task) {
        task.status = 'paused'
      }
    } catch (error) {
      console.error('Failed to pause task:', error)
      throw error
    }
  }

  // 恢复任务
  async function resumeTask(id: string) {
    try {
      await taskApi.resume(id)
      const task = tasks.value.find(t => t.id === id)
      if (task) {
        task.status = 'active'
      }
    } catch (error) {
      console.error('Failed to resume task:', error)
      throw error
    }
  }

  return {
    tasks,
    currentTask,
    pagination,
    loading,
    loadTasks,
    loadTask,
    createTask,
    updateTask,
    deleteTask,
    pauseTask,
    resumeTask
  }
})
