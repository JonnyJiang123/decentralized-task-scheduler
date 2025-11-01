<template>
  <el-card shadow="never" style="border-radius: 4px; border: 1px solid #e8e8e8">
    <template #header>
      <el-row justify="space-between" align="middle">
        <el-col :span="12">
          <span style="font-weight: 600; font-size: 16px; color: #333">
            <el-icon style="margin-right: 8px; vertical-align: middle" :size="20" color="#1890ff"><Document /></el-icon>
            执行记录
          </span>
        </el-col>
        <el-col :span="12" style="text-align: right">
          <el-button type="primary" :icon="Refresh" @click="executionStore.loadStats()">刷新统计</el-button>
          <el-button type="warning" :icon="Delete" @click="showCleanup = true">清理旧记录</el-button>
        </el-col>
      </el-row>
    </template>

    <!-- 统计卡片 -->
    <el-row :gutter="16" style="margin-bottom: 24px" v-if="executionStore.stats">
      <el-col :span="6">
        <el-card shadow="hover" class="stat-card stat-primary">
          <el-statistic title="总执行次数" :value="executionStore.stats.totalExecutions">
            <template #prefix>
              <el-icon color="#409eff" :size="24"><DataAnalysis /></el-icon>
            </template>
          </el-statistic>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover" class="stat-card stat-success">
          <el-statistic title="成功次数" :value="executionStore.stats.successCount">
            <template #prefix>
              <el-icon color="#67c23a" :size="24"><CircleCheck /></el-icon>
            </template>
          </el-statistic>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover" class="stat-card stat-danger">
          <el-statistic title="失败次数" :value="executionStore.stats.failureCount">
            <template #prefix>
              <el-icon color="#f56c6c" :size="24"><CircleClose /></el-icon>
            </template>
          </el-statistic>
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card shadow="hover" class="stat-card stat-warning">
          <el-statistic title="平均耗时" :value="executionStore.stats.averageDuration.toFixed(2)" suffix="ms">
            <template #prefix>
              <el-icon color="#e6a23c" :size="24"><Timer /></el-icon>
            </template>
          </el-statistic>
        </el-card>
      </el-col>
    </el-row>

    <!-- 筛选器 -->
    <el-form :inline="true" style="margin-bottom: 20px">
      <el-form-item label="任务 ID">
        <el-input v-model="filterTaskId" placeholder="输入任务 ID" clearable :prefix-icon="Search" style="width: 200px" />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" :icon="Search" @click="handleFilter">筛选</el-button>
        <el-button :icon="RefreshLeft" @click="handleReset">重置</el-button>
      </el-form-item>
    </el-form>

    <!-- 执行记录表格 -->
    <el-table
      :data="executionStore.executions"
      style="width: 100%"
      v-loading="executionStore.loading"
      stripe
      :header-cell-style="{ background: '#fafafa', color: '#333', fontWeight: '600', fontSize: '14px' }"
    >
      <el-table-column prop="id" label="ID" width="80" />
      <el-table-column prop="taskId" label="任务 ID" width="120" show-overflow-tooltip />
      <el-table-column prop="taskName" label="任务名称" width="150" show-overflow-tooltip />
      <el-table-column label="状态" width="100">
        <template #default="{ row }">
          <el-tag :type="row.success ? 'success' : 'danger'" effect="plain" size="small">
            <el-icon style="margin-right: 4px" :size="12">
              <CircleCheck v-if="row.success" />
              <CircleClose v-else />
            </el-icon>
            {{ row.success ? '成功' : '失败' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="开始时间" width="180">
        <template #default="{ row }">
          <el-text type="info" size="small">{{ formatTimestamp(row.startTime) }}</el-text>
        </template>
      </el-table-column>
      <el-table-column label="结束时间" width="180">
        <template #default="{ row }">
          <el-text type="info" size="small">{{ formatTimestamp(row.endTime) }}</el-text>
        </template>
      </el-table-column>
      <el-table-column label="耗时" width="100">
        <template #default="{ row }">
          <el-tag :type="getDurationTagType(row.duration)" effect="plain" size="small">
            {{ row.duration }} ms
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column prop="workerId" label="Worker ID" width="150" show-overflow-tooltip />
      <el-table-column prop="error" label="错误信息" show-overflow-tooltip />
      <el-table-column label="操作" width="100" fixed="right">
        <template #default="{ row }">
          <el-button type="primary" size="small" :icon="View" @click="showDetail(row)">详情</el-button>
        </template>
      </el-table-column>
    </el-table>

    <!-- 分页 -->
    <el-pagination
      v-model:current-page="executionStore.pagination.page"
      v-model:page-size="executionStore.pagination.pageSize"
      :total="executionStore.pagination.total"
      :page-sizes="[20, 50, 100]"
      layout="total, sizes, prev, pager, next, jumper"
      style="margin-top: 24px; justify-content: center"
      background
      @current-change="handlePageChange"
      @size-change="handleSizeChange"
    />

    <!-- 详情对话框 -->
    <el-dialog v-model="showDetailDialog" title="执行详情" width="700px" class="detail-dialog">
      <el-descriptions :column="1" border v-if="selectedExecution" style="border-radius: 8px; overflow: hidden">
        <el-descriptions-item label="执行 ID">
          <el-text type="primary" style="font-weight: 500">{{ selectedExecution.id }}</el-text>
        </el-descriptions-item>
        <el-descriptions-item label="任务 ID">{{ selectedExecution.taskId }}</el-descriptions-item>
        <el-descriptions-item label="任务名称">{{ selectedExecution.taskName }}</el-descriptions-item>
        <el-descriptions-item label="状态">
          <el-tag :type="selectedExecution.success ? 'success' : 'danger'" effect="light" round>
            <el-icon style="margin-right: 4px">
              <CircleCheck v-if="selectedExecution.success" />
              <CircleClose v-else />
            </el-icon>
            {{ selectedExecution.success ? '成功' : '失败' }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="开始时间">
          {{ formatTimestamp(selectedExecution.startTime) }}
        </el-descriptions-item>
        <el-descriptions-item label="结束时间">
          {{ formatTimestamp(selectedExecution.endTime) }}
        </el-descriptions-item>
        <el-descriptions-item label="耗时">
          <el-tag :type="getDurationTagType(selectedExecution.duration)" effect="plain" round>
            {{ selectedExecution.duration }} ms
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="Worker ID">{{ selectedExecution.workerId }}</el-descriptions-item>
        <el-descriptions-item label="错误信息" v-if="selectedExecution.error">
          <pre class="error-pre">{{ selectedExecution.error }}</pre>
        </el-descriptions-item>
        <el-descriptions-item label="响应内容" v-if="selectedExecution.response">
          <pre class="response-pre">{{ formatResponse(selectedExecution.response) }}</pre>
        </el-descriptions-item>
      </el-descriptions>
    </el-dialog>

    <!-- 清理对话框 -->
    <el-dialog v-model="showCleanup" title="清理旧记录" width="400px">
      <el-form label-width="80px">
        <el-form-item label="保留天数">
          <el-input-number v-model="cleanupDays" :min="1" :max="365" />
        </el-form-item>
        <el-alert
          title="警告"
          type="warning"
          :closable="false"
          style="margin-top: 10px"
        >
          将删除 {{ cleanupDays }} 天前的所有执行记录，此操作不可撤销！
        </el-alert>
      </el-form>
      <template #footer>
        <el-button @click="showCleanup = false" round>取消</el-button>
        <el-button type="danger" :icon="Delete" @click="handleCleanup" round>确认清理</el-button>
      </template>
    </el-dialog>
  </el-card>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useExecutionStore } from '@/stores/execution'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  Document,
  Refresh,
  Delete,
  DataAnalysis,
  CircleCheck,
  CircleClose,
  Timer,
  Search,
  RefreshLeft,
  View,
} from '@element-plus/icons-vue'
import type { Execution } from '@/types'

const executionStore = useExecutionStore()

const filterTaskId = ref('')
const showDetailDialog = ref(false)
const showCleanup = ref(false)
const selectedExecution = ref<Execution | null>(null)
const cleanupDays = ref(30)

onMounted(() => {
  executionStore.loadExecutions()
  executionStore.loadStats()
})

function handleFilter() {
  executionStore.loadExecutions({ taskId: filterTaskId.value })
}

function handleReset() {
  filterTaskId.value = ''
  executionStore.loadExecutions()
}

function handlePageChange(page: number) {
  executionStore.loadExecutions({ page, pageSize: executionStore.pagination.pageSize, taskId: filterTaskId.value })
}

function handleSizeChange(size: number) {
  executionStore.loadExecutions({ page: 1, pageSize: size, taskId: filterTaskId.value })
}

function showDetail(execution: Execution) {
  selectedExecution.value = execution
  showDetailDialog.value = true
}

function formatTimestamp(ts: number) {
  return new Date(ts).toLocaleString('zh-CN')
}

function formatResponse(response: string) {
  try {
    return JSON.stringify(JSON.parse(response), null, 2)
  } catch {
    return response
  }
}

function getDurationTagType(duration: number) {
  if (duration < 100) return 'success'
  if (duration < 1000) return ''
  if (duration < 5000) return 'warning'
  return 'danger'
}

async function handleCleanup() {
  try {
    await ElMessageBox.confirm(
      `确定要删除 ${cleanupDays.value} 天前的所有执行记录吗？`,
      '警告',
      {
        confirmButtonText: '确定',
        cancelButtonText: '取消',
        type: 'warning'
      }
    )
    await executionStore.cleanup(cleanupDays.value)
    showCleanup.value = false
    ElMessage.success('清理成功')
    await executionStore.loadStats()
  } catch (error) {
    if (error !== 'cancel') {
      ElMessage.error('清理失败')
    }
  }
}
</script>

<style scoped>
.stat-card {
  border-radius: 4px;
  transition: all 0.3s ease;
  border: 1px solid #e8e8e8;
}

.stat-card:hover {
  box-shadow: 0 2px 8px rgba(0,0,0,0.08);
}

.stat-primary {
  border-left: 3px solid #1890ff;
}

.stat-success {
  border-left: 3px solid #52c41a;
}

.stat-danger {
  border-left: 3px solid #f5222d;
}

.stat-warning {
  border-left: 3px solid #faad14;
}

pre {
  background: #f5f5f5;
  padding: 12px;
  border-radius: 4px;
  overflow-x: auto;
  max-height: 300px;
  font-family: 'Courier New', monospace;
  font-size: 13px;
  line-height: 1.5;
}

.error-pre {
  background: #fff1f0;
  color: #cf1322;
  border: 1px solid #ffa39e;
}

.response-pre {
  background: #e6f7ff;
  color: #0050b3;
  border: 1px solid #91d5ff;
}

:deep(.el-pagination) {
  display: flex;
  justify-content: center;
}
</style>
