<template>
  <div>
    <!-- 全局统计 -->
    <TrendStats :stats="trendStats" :loading="loadingStats" style="margin-bottom: 20px" />

    <!-- 趋势图表 -->
    <TrendChart :stats="trendStats" :loading="loadingStats" style="margin-bottom: 20px" />

    <el-card>
      <el-row justify="space-between" align="middle">
        <el-col><h2>任务列表</h2></el-col>
        <el-col><el-button type="primary" @click="showCreate = true">新建任务</el-button></el-col>
      </el-row>
    <el-table :data="store.tasks" style="width: 100%" v-loading="store.loading">
      <el-table-column prop="id" label="ID" width="180" />
      <el-table-column prop="name" label="名称" width="150" />
      <el-table-column prop="type" label="类型" width="100">
        <template #default="{ row }">
          <el-tag>{{ row.type }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="status" label="状态" width="100">
        <template #default="{ row }">
          <el-tag :type="getStatusType(row.status)">{{ row.status }}</el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="nextRunAt" label="下次执行" width="180">
        <template #default="{ row }">{{ formatTime(row.nextRunAt) }}</template>
      </el-table-column>
      <el-table-column prop="executionCount" label="执行次数" width="100" />
      <el-table-column label="操作" width="350">
        <template #default="{ row }">
          <el-button size="small" @click="goDetail(row.id)">详情</el-button>
          <el-button size="small" @click="goHistory(row.id)">调度历史</el-button>
          <el-button 
            v-if="row.status === 'active'" 
            size="small" 
            type="warning" 
            @click="handlePause(row.id)"
          >
            暂停
          </el-button>
          <el-button 
            v-else-if="row.status === 'paused'" 
            size="small" 
            type="success" 
            @click="handleResume(row.id)"
          >
            恢复
          </el-button>
          <el-button size="small" type="danger" @click="handleDelete(row.id)">删除</el-button>
        </template>
      </el-table-column>
    </el-table>
    <el-pagination
      v-model:current-page="store.pagination.page"
      v-model:page-size="store.pagination.pageSize"
      :total="store.pagination.total"
      layout="prev, pager, next"
      @current-change="store.loadTasks"
    />
    <el-dialog v-model="showCreate" title="新建任务">
      <el-form :model="createForm">
        <el-form-item label="名称"><el-input v-model="createForm.name" /></el-form-item>
        <el-form-item label="URL"><el-input v-model="createForm.url" /></el-form-item>
        <el-form-item label="类型">
          <el-select v-model="createForm.type">
            <el-option label="一次性" value="once" />
            <el-option label="延迟" value="delayed" />
            <el-option label="周期" value="periodic" />
            <el-option label="Cron" value="cron" />
          </el-select>
        </el-form-item>
        <el-form-item label="超时(ms)"><el-input-number v-model="createForm.timeout" :min="1000" /></el-form-item>
        <el-form-item label="重试次数"><el-input-number v-model="createForm.retryCount" :min="0" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showCreate = false">取消</el-button>
        <el-button type="primary" @click="submitCreate">创建</el-button>
      </template>
    </el-dialog>
    </el-card>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useTaskStore } from '@/stores/task'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import TrendStats from '@/components/TrendStats.vue'
import TrendChart from '@/components/TrendChart.vue'
import { executionApi } from '@/api/execution'
import type { CreateTaskRequest, TrendStats as TrendStatsType } from '@/types'

const router = useRouter()
const store = useTaskStore()
const showCreate = ref(false)
const trendStats = ref<TrendStatsType | null>(null)
const loadingStats = ref(false)

const createForm = ref<CreateTaskRequest>({
  name: '',
  url: '',
  type: 'once',
  timeout: 10000,
  retryCount: 0
})

onMounted(() => {
  store.loadTasks()
  loadTrendStats()
})

async function loadTrendStats() {
  loadingStats.value = true
  try {
    trendStats.value = await executionApi.getTrendStats()
  } catch (error) {
    console.error('Failed to load trend stats:', error)
  } finally {
    loadingStats.value = false
  }
}

function getStatusType(status: string) {
  switch (status) {
    case 'active':
      return 'success'
    case 'paused':
      return 'warning'
    case 'completed':
      return 'info'
    default:
      return ''
  }
}

function formatTime(time?: string) {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

function goDetail(id: string) {
  router.push(`/tasks/${encodeURIComponent(id)}`)
}

function goHistory(id: string) {
  router.push(`/tasks/${encodeURIComponent(id)}/history`)
}

async function submitCreate() {
  await store.createTask(createForm.value)
  showCreate.value = false
  store.loadTasks()
}

async function handlePause(id: string) {
  try {
    await store.pauseTask(id)
    ElMessage.success('任务已暂停')
    store.loadTasks()
  } catch (error) {
    ElMessage.error('暂停失败')
  }
}

async function handleResume(id: string) {
  try {
    await store.resumeTask(id)
    ElMessage.success('任务已恢复')
    store.loadTasks()
  } catch (error) {
    ElMessage.error('恢复失败')
  }
}

async function handleDelete(id: string) {
  await store.deleteTask(id)
}
</script>
