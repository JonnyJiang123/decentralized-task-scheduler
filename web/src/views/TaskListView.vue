<template>
  <div class="task-list-container">
    <!-- 全局统计 -->
    <TrendStats :stats="trendStats" :loading="loadingStats" style="margin-bottom: 20px" />

    <!-- 趋势图表 -->
    <TrendChart :stats="trendStats" :loading="loadingStats" style="margin-bottom: 20px" />

    <el-card class="task-card" shadow="hover">
      <template #header>
        <div class="card-header">
          <div class="header-title">
            <el-icon :size="24" color="#667eea"><Document /></el-icon>
            <h2 style="margin: 0 0 0 10px">任务列表</h2>
            <el-tag type="info" effect="plain" style="margin-left: 15px">
              共 {{ store.pagination.total }} 个任务
            </el-tag>
          </div>
          <el-button type="primary" :icon="Plus" @click="showCreate = true" round>
            新建任务
          </el-button>
        </div>
      </template>

      <el-table 
        :data="store.tasks" 
        style="width: 100%" 
        v-loading="store.loading"
        :header-cell-style="{ background: '#f5f7fa', color: '#606266', fontWeight: 'bold' }"
        stripe
      >
        <el-table-column prop="name" label="任务名称" min-width="200" show-overflow-tooltip>
          <template #default="{ row }">
            <div style="display: flex; align-items: center; gap: 10px">
              <el-icon :size="18" :color="getTypeColor(row.type)">
                <Timer v-if="row.type === 'cron'" />
                <Clock v-else-if="row.type === 'periodic'" />
                <DocumentChecked v-else />
              </el-icon>
              <strong>{{ row.name }}</strong>
            </div>
          </template>
        </el-table-column>
        
        <el-table-column prop="type" label="类型" width="120">
          <template #default="{ row }">
            <el-tag :type="getTypeTagType(row.type)" effect="light">
              {{ formatType(row.type) }}
            </el-tag>
          </template>
        </el-table-column>
        
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)" effect="dark" round>
              {{ formatStatus(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        
        <el-table-column prop="nextRunAt" label="下次执行" width="180">
          <template #default="{ row }">
            <span v-if="row.nextRunAt" style="color: #909399">
              <el-icon><Clock /></el-icon>
              {{ formatTime(row.nextRunAt) }}
            </span>
            <span v-else style="color: #c0c4cc">-</span>
          </template>
        </el-table-column>
        
        <el-table-column prop="executionCount" label="执行次数" width="110" align="center">
          <template #default="{ row }">
            <el-tag type="info" effect="plain" round>{{ row.executionCount }}</el-tag>
          </template>
        </el-table-column>
        
        <el-table-column label="操作" width="360" fixed="right">
          <template #default="{ row }">
            <el-button-group>
              <el-button size="small" :icon="View" @click="goDetail(row.id)">详情</el-button>
              <el-button size="small" :icon="List" @click="goHistory(row.id)">历史</el-button>
              <el-button 
                v-if="row.status === 'active'" 
                size="small" 
                type="warning" 
                :icon="VideoPause"
                @click="handlePause(row.id)"
              >
                暂停
              </el-button>
              <el-button 
                v-else-if="row.status === 'paused'" 
                size="small" 
                type="success" 
                :icon="VideoPlay"
                @click="handleResume(row.id)"
              >
                恢复
              </el-button>
              <el-button 
                size="small" 
                type="danger" 
                :icon="Delete"
                @click="handleDelete(row.id)"
              >
                删除
              </el-button>
            </el-button-group>
          </template>
        </el-table-column>
      </el-table>
      
      <div style="margin-top: 20px; display: flex; justify-content: center">
        <el-pagination
          v-model:current-page="store.pagination.page"
          v-model:page-size="store.pagination.pageSize"
          :total="store.pagination.total"
          :page-sizes="[10, 20, 50, 100]"
          layout="total, sizes, prev, pager, next, jumper"
          background
          @current-change="store.loadTasks"
          @size-change="store.loadTasks"
        />
      </div>
    </el-card>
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
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useTaskStore } from '@/stores/task'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import {
  Plus,
  View,
  List,
  Delete,
  VideoPause,
  VideoPlay,
  Timer,
  Clock,
  DocumentChecked,
  Document
} from '@element-plus/icons-vue'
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

function getTypeColor(type: string) {
  switch (type) {
    case 'once':
      return '#409EFF'
    case 'cron':
      return '#67C23A'
    case 'interval':
      return '#E6A23C'
    default:
      return '#909399'
  }
}

function getTypeTagType(type: string) {
  switch (type) {
    case 'once':
      return ''
    case 'cron':
      return 'success'
    case 'interval':
      return 'warning'
    default:
      return 'info'
  }
}

function formatType(type: string) {
  switch (type) {
    case 'once':
      return '一次性'
    case 'cron':
      return 'Cron'
    case 'interval':
      return '间隔'
    default:
      return type
  }
}

function formatStatus(status: string) {
  switch (status) {
    case 'active':
      return '运行中'
    case 'paused':
      return '已暂停'
    case 'completed':
      return '已完成'
    default:
      return status
  }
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
