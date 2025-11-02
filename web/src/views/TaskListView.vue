<template>
  <div class="task-list-container">
    <!-- 全局统计 -->
    <TrendStats :stats="trendStats" :loading="loadingStats" style="margin-bottom: 20px" />

    <!-- 趋势图表 -->
    <TrendChart :stats="trendStats" :loading="loadingStats" style="margin-bottom: 20px" />

    <el-card class="task-card" shadow="never">
      <template #header>
        <div class="card-header">
          <div class="header-title">
            <el-icon :size="20" color="#1890ff"><Document /></el-icon>
            <h2 style="margin: 0 0 0 10px; font-size: 16px; font-weight: 600; color: #333">任务列表</h2>
            <el-tag type="info" effect="plain" style="margin-left: 12px; font-size: 13px">
              共 {{ store.pagination.total }} 个任务
            </el-tag>
          </div>
          <div style="display: flex; gap: 16px; align-items: center">
            <el-input 
              v-model="searchKeyword" 
              placeholder="搜索任务名称..."
              clearable
              :prefix-icon="Search"
              size="large"
              style="width: 260px"
              @clear="handleSearch"
              @keyup.enter="handleSearch"
            />
            <el-button 
              :icon="Search" 
              @click="handleSearch"
              size="large"
              style="border-radius: 8px; font-size: 15px; padding: 12px 24px"
            >
              搜索
            </el-button>
            <el-button 
              type="danger" 
              :icon="Delete" 
              @click="handleBatchDelete"
              :disabled="selectedRows.length === 0"
              size="large"
              style="border-radius: 8px; font-size: 15px; padding: 12px 24px"
            >
              批量删除 ({{ selectedRows.length }})
            </el-button>
            <el-button 
              type="primary" 
              :icon="Plus" 
              @click="showCreate = true"
              size="large"
              style="border-radius: 8px; font-size: 15px; padding: 12px 24px"
            >
              新建任务
            </el-button>
          </div>
        </div>
      </template>

      <el-table 
        :data="store.tasks" 
        style="width: 100%" 
        v-loading="store.loading"
        :header-cell-style="{ background: '#fafafa', color: '#333', fontWeight: '600', fontSize: '14px' }"
        stripe
        @selection-change="handleSelectionChange"
      >
        <el-table-column type="selection" width="55" />
        
        <el-table-column prop="name" label="任务名称" min-width="200" show-overflow-tooltip>
          <template #default="{ row }">
            <div style="display: flex; align-items: center; gap: 8px">
              <el-icon :size="16" :color="getTypeColor(row.type)">
                <Timer v-if="row.type === 'cron'" />
                <Clock v-else-if="row.type === 'interval'" />
                <DocumentChecked v-else />
              </el-icon>
              <span style="font-size: 14px; color: #333">{{ row.name }}</span>
            </div>
          </template>
        </el-table-column>
        
        <el-table-column prop="type" label="类型" width="110">
          <template #default="{ row }">
            <el-tag :type="getTypeTagType(row.type)" effect="plain" size="small">
              {{ formatType(row.type) }}
            </el-tag>
          </template>
        </el-table-column>
        
        <el-table-column prop="status" label="状态" width="100">
          <template #default="{ row }">
            <el-tag :type="getStatusType(row.status)" effect="plain" size="small">
              {{ formatStatus(row.status) }}
            </el-tag>
          </template>
        </el-table-column>
        
        <el-table-column prop="nextRunAt" label="下次执行" width="180">
          <template #default="{ row }">
            <span v-if="row.nextRunAt" style="color: #666; font-size: 13px">
              <el-icon :size="14"><Clock /></el-icon>
              {{ formatTime(row.nextRunAt) }}
            </span>
            <span v-else style="color: #bbb">-</span>
          </template>
        </el-table-column>
        
        <el-table-column prop="executionCount" label="执行次数" width="100" align="center">
          <template #default="{ row }">
            <el-tag type="info" effect="plain" size="small">{{ row.executionCount }}</el-tag>
          </template>
        </el-table-column>
        
        <el-table-column label="操作" width="400" fixed="right">
          <template #default="{ row }">
            <div style="display: flex; gap: 8px; flex-wrap: wrap">
              <el-button 
                size="default" 
                :icon="View" 
                @click="goDetail(row.id)"
                style="border-radius: 6px; font-size: 14px"
              >
                详情
              </el-button>
              <el-button 
                size="default" 
                :icon="List" 
                @click="goHistory(row.id)"
                style="border-radius: 6px; font-size: 14px"
              >
                历史
              </el-button>
              <el-button 
                v-if="row.status === 'active'" 
                size="default" 
                type="warning" 
                :icon="VideoPause"
                @click="handlePause(row.id)"
                style="border-radius: 6px; font-size: 14px"
              >
                暂停
              </el-button>
              <el-button 
                v-else-if="row.status === 'paused'" 
                size="default" 
                type="success" 
                :icon="VideoPlay"
                @click="handleResume(row.id)"
                style="border-radius: 6px; font-size: 14px"
              >
                恢复
              </el-button>
              <el-button 
                size="default" 
                type="danger" 
                :icon="Delete"
                @click="handleDelete(row.id)"
                style="border-radius: 6px; font-size: 14px"
              >
                删除
              </el-button>
            </div>
          </template>
        </el-table-column>
      </el-table>
      
      <div style="margin-top: 24px; display: flex; justify-content: center">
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
import { ElMessage, ElMessageBox } from 'element-plus'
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
  Document,
  Search
} from '@element-plus/icons-vue'
import TrendStats from '@/components/TrendStats.vue'
import TrendChart from '@/components/TrendChart.vue'
import { executionApi } from '@/api/execution'
import type { CreateTaskRequest, TrendStats as TrendStatsType, Task } from '@/types'

const router = useRouter()
const store = useTaskStore()
const showCreate = ref(false)
const trendStats = ref<TrendStatsType | null>(null)
const loadingStats = ref(false)
const searchKeyword = ref('')
const selectedRows = ref<Task[]>([])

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

function handleSearch() {
  // 过滤任务列表
  if (searchKeyword.value.trim()) {
    store.tasks = store.tasks.filter(task => 
      task.name.toLowerCase().includes(searchKeyword.value.toLowerCase())
    )
  } else {
    store.loadTasks()
  }
}

function handleSelectionChange(rows: Task[]) {
  selectedRows.value = rows
}

async function handleBatchDelete() {
  if (selectedRows.value.length === 0) {
    ElMessage.warning('请先选择要删除的任务')
    return
  }
  
  try {
    await ElMessageBox.confirm(
      `确定要删除选中的 ${selectedRows.value.length} 个任务吗？`,
      '批量删除',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    
    for (const task of selectedRows.value) {
      await store.deleteTask(task.id)
    }
    
    ElMessage.success(`成功删除 ${selectedRows.value.length} 个任务`)
    selectedRows.value = []
    store.loadTasks()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('批量删除失败')
    }
  }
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

<style scoped>
.task-list-container {
  max-width: 100%;
}

.task-card {
  border-radius: 4px;
  border: 1px solid #e8e8e8;
}

.card-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  flex-wrap: wrap;
  gap: 16px;
}

.header-title {
  display: flex;
  align-items: center;
  flex: 1;
  min-width: 300px;
}

:deep(.el-button) {
  font-size: 15px;
  padding: 10px 20px;
  border-radius: 8px;
  font-weight: 500;
  transition: all 0.3s ease;
}

:deep(.el-button:hover) {
  transform: translateY(-2px);
  box-shadow: 0 4px 12px rgba(0, 0, 0, 0.15);
}

:deep(.el-button--small) {
  padding: 6px 14px;
  font-size: 14px;
  border-radius: 6px;
}

:deep(.el-button--large) {
  padding: 12px 24px;
  font-size: 16px;
  border-radius: 8px;
}

:deep(.el-input__inner) {
  font-size: 14px;
}

:deep(.el-table) {
  font-size: 14px;
}

:deep(.el-table td) {
  padding: 12px 0;
}

:deep(.el-pagination) {
  font-size: 14px;
}

:deep(.el-tag) {
  font-size: 13px;
  padding: 3px 8px;
}

:deep(.el-card__header) {
  background-color: #fafafa;
  border-bottom: 1px solid #e8e8e8;
}
</style>
