<template>
  <div v-loading="taskStore.loading">
    <!-- 任务趋势统计 -->
    <TrendStats :stats="trendStats" :loading="loadingStats" style="margin-bottom: 20px" />

    <!-- 任务趋势图表 -->
    <TrendChart :stats="trendStats" :loading="loadingStats" style="margin-bottom: 20px" />

    <el-card v-if="taskStore.currentTask">
      <template #header>
        <el-row justify="space-between" align="middle">
          <el-col :span="12">
            <h2>{{ taskStore.currentTask.name }}</h2>
          </el-col>
          <el-col :span="12" style="text-align: right">
            <el-button @click="router.back()">返回</el-button>
            <el-button 
              v-if="taskStore.currentTask.status === 'active'" 
              type="warning" 
              @click="handlePause"
            >
              暂停
            </el-button>
            <el-button 
              v-else-if="taskStore.currentTask.status === 'paused'" 
              type="success" 
              @click="handleResume"
            >
              恢复
            </el-button>
            <el-button type="primary" @click="showEdit = true">编辑</el-button>
            <el-button type="danger" @click="handleDelete">删除</el-button>
          </el-col>
        </el-row>
      </template>

      <!-- 任务基本信息 -->
      <el-descriptions title="基本信息" :column="2" border>
        <el-descriptions-item label="任务 ID">{{ taskStore.currentTask.id }}</el-descriptions-item>
        <el-descriptions-item label="状态">
          <el-tag :type="getStatusType(taskStore.currentTask.status)">{{ taskStore.currentTask.status }}</el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="类型">{{ taskStore.currentTask.type }}</el-descriptions-item>
        <el-descriptions-item label="URL">{{ taskStore.currentTask.url }}</el-descriptions-item>
        <el-descriptions-item label="HTTP 方法">{{ taskStore.currentTask.method || 'POST' }}</el-descriptions-item>
        <el-descriptions-item label="超时时间">{{ taskStore.currentTask.timeout }} ms</el-descriptions-item>
        <el-descriptions-item label="重试次数">{{ taskStore.currentTask.retryCount }}</el-descriptions-item>
        <el-descriptions-item label="重试延迟">{{ taskStore.currentTask.retryDelay || 0 }} ms</el-descriptions-item>
        <el-descriptions-item label="执行次数">{{ taskStore.currentTask.executionCount }}</el-descriptions-item>
        <el-descriptions-item label="下次执行">{{ formatTime(taskStore.currentTask.nextRunAt) }}</el-descriptions-item>
        <el-descriptions-item label="上次执行">{{ formatTime(taskStore.currentTask.lastRunAt) }}</el-descriptions-item>
        <el-descriptions-item label="创建时间">{{ formatTime(taskStore.currentTask.createdAt) }}</el-descriptions-item>
        <el-descriptions-item label="Cron 表达式" v-if="taskStore.currentTask.cronExpr">
          {{ taskStore.currentTask.cronExpr }}
        </el-descriptions-item>
        <el-descriptions-item label="间隔时间" v-if="taskStore.currentTask.interval">
          {{ taskStore.currentTask.interval }} ms
        </el-descriptions-item>
        <el-descriptions-item label="描述" :span="2">
          {{ taskStore.currentTask.description || '无' }}
        </el-descriptions-item>
        <el-descriptions-item label="请求头" :span="2" v-if="taskStore.currentTask.headers">
          <pre>{{ taskStore.currentTask.headers }}</pre>
        </el-descriptions-item>
        <el-descriptions-item label="请求体" :span="2" v-if="taskStore.currentTask.body">
          <pre>{{ taskStore.currentTask.body }}</pre>
        </el-descriptions-item>
      </el-descriptions>

      <!-- 执行统计 -->
      <el-card style="margin-top: 20px">
        <template #header><h3>执行统计</h3></template>
        <el-row :gutter="20" v-if="taskStats">
          <el-col :span="6">
            <el-statistic title="总执行次数" :value="taskStats.stats.totalExecutions" />
          </el-col>
          <el-col :span="6">
            <el-statistic title="成功率" :value="(taskStats.stats.successRate * 100).toFixed(2)" suffix="%" />
          </el-col>
          <el-col :span="6">
            <el-statistic title="执行次数" :value="taskStats.stats.executionCount" />
          </el-col>
        </el-row>
      </el-card>

      <!-- 最近执行记录 -->
      <el-card style="margin-top: 20px">
        <template #header><h3>最近执行记录</h3></template>
        <el-table :data="taskStats?.latestExecutions || []" style="width: 100%">
          <el-table-column prop="id" label="ID" width="80" />
          <el-table-column label="状态" width="100">
            <template #default="{ row }">
              <el-tag :type="row.success ? 'success' : 'danger'">
                {{ row.success ? '成功' : '失败' }}
              </el-tag>
            </template>
          </el-table-column>
          <el-table-column label="开始时间" width="180">
            <template #default="{ row }">{{ formatTimestamp(row.startTime) }}</template>
          </el-table-column>
          <el-table-column label="耗时" width="100">
            <template #default="{ row }">{{ row.duration }} ms</template>
          </el-table-column>
          <el-table-column prop="workerId" label="Worker ID" width="150" />
          <el-table-column prop="error" label="错误信息" show-overflow-tooltip />
        </el-table>
      </el-card>
    </el-card>

    <!-- 编辑对话框 -->
    <el-dialog v-model="showEdit" title="编辑任务" width="600px">
      <el-form :model="editForm" label-width="100px">
        <el-form-item label="名称">
          <el-input v-model="editForm.name" />
        </el-form-item>
        <el-form-item label="URL">
          <el-input v-model="editForm.url" />
        </el-form-item>
        <el-form-item label="HTTP 方法">
          <el-select v-model="editForm.method">
            <el-option label="GET" value="GET" />
            <el-option label="POST" value="POST" />
            <el-option label="PUT" value="PUT" />
            <el-option label="DELETE" value="DELETE" />
          </el-select>
        </el-form-item>
        <el-form-item label="超时(ms)">
          <el-input-number v-model="editForm.timeout" :min="1000" />
        </el-form-item>
        <el-form-item label="重试次数">
          <el-input-number v-model="editForm.retryCount" :min="0" />
        </el-form-item>
        <el-form-item label="重试延迟(ms)">
          <el-input-number v-model="editForm.retryDelay" :min="0" />
        </el-form-item>
        <el-form-item label="Cron 表达式" v-if="taskStore.currentTask?.type === 'cron'">
          <el-input v-model="editForm.cronExpr" />
        </el-form-item>
        <el-form-item label="间隔(ms)" v-if="taskStore.currentTask?.type === 'periodic'">
          <el-input-number v-model="editForm.interval" :min="1000" />
        </el-form-item>
        <el-form-item label="描述">
          <el-input v-model="editForm.description" type="textarea" :rows="3" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="showEdit = false">取消</el-button>
        <el-button type="primary" @click="handleUpdate">更新</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { useTaskStore } from '@/stores/task'
import { taskApi } from '@/api/task'
import { ElMessage, ElMessageBox } from 'element-plus'
import TrendStats from '@/components/TrendStats.vue'
import TrendChart from '@/components/TrendChart.vue'
import type { UpdateTaskRequest, TrendStats as TrendStatsType } from '@/types'

const props = defineProps<{ id: string }>()
const router = useRouter()
const taskStore = useTaskStore()

const showEdit = ref(false)
const taskStats = ref<any>(null)
const trendStats = ref<TrendStatsType | null>(null)
const loadingStats = ref(false)

const editForm = ref<UpdateTaskRequest>({})

onMounted(async () => {
  await taskStore.loadTask(props.id)
  if (taskStore.currentTask) {
    editForm.value = {
      name: taskStore.currentTask.name,
      url: taskStore.currentTask.url,
      method: taskStore.currentTask.method,
      timeout: taskStore.currentTask.timeout,
      retryCount: taskStore.currentTask.retryCount,
      retryDelay: taskStore.currentTask.retryDelay,
      cronExpr: taskStore.currentTask.cronExpr,
      interval: taskStore.currentTask.interval,
      description: taskStore.currentTask.description
    }
  }
  loadStats()
  loadTrendStats()
})

async function loadStats() {
  try {
    taskStats.value = await taskApi.getStats(props.id)
  } catch (error) {
    console.error('Failed to load stats:', error)
  }
}

async function loadTrendStats() {
  loadingStats.value = true
  try {
    trendStats.value = await taskApi.getTrendStats(props.id)
  } catch (error) {
    console.error('Failed to load trend stats:', error)
  } finally {
    loadingStats.value = false
  }
}

function getStatusType(status: string) {
  const types: Record<string, any> = {
    active: 'success',
    paused: 'warning',
    completed: 'info',
    failed: 'danger'
  }
  return types[status] || ''
}

function formatTime(time?: string) {
  if (!time) return '-'
  return new Date(time).toLocaleString('zh-CN')
}

function formatTimestamp(ts: number) {
  return new Date(ts).toLocaleString('zh-CN')
}

async function handlePause() {
  try {
    await taskStore.pauseTask(props.id)
    ElMessage.success('任务已暂停')
    await taskStore.loadTask(props.id)
  } catch (error) {
    ElMessage.error('暂停任务失败')
  }
}

async function handleResume() {
  try {
    await taskStore.resumeTask(props.id)
    ElMessage.success('任务已恢复')
    await taskStore.loadTask(props.id)
  } catch (error) {
    ElMessage.error('恢复任务失败')
  }
}

async function handleUpdate() {
  try {
    await taskStore.updateTask(props.id, editForm.value)
    showEdit.value = false
    ElMessage.success('任务更新成功')
    await taskStore.loadTask(props.id)
  } catch (error) {
    ElMessage.error('更新任务失败')
  }
}

async function handleDelete() {
  try {
    await ElMessageBox.confirm('确定要删除这个任务吗？', '警告', {
      confirmButtonText: '确定',
      cancelButtonText: '取消',
      type: 'warning'
    })
    await taskStore.deleteTask(props.id)
    ElMessage.success('任务已删除')
    router.push('/tasks')
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('删除任务失败')
    }
  }
}
</script>

<style scoped>
pre {
  background: #f5f5f5;
  padding: 10px;
  border-radius: 4px;
  overflow-x: auto;
}
</style>
