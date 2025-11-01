<template>
  <el-card>
    <template #header>
      <el-row justify="space-between" align="middle">
        <el-col :span="12">
          <h2>执行记录</h2>
        </el-col>
        <el-col :span="12" style="text-align: right">
          <el-button type="primary" @click="executionStore.loadStats()">刷新统计</el-button>
          <el-button type="warning" @click="showCleanup = true">清理旧记录</el-button>
        </el-col>
      </el-row>
    </template>

    <!-- 统计卡片 -->
    <el-row :gutter="20" style="margin-bottom: 20px" v-if="executionStore.stats">
      <el-col :span="6">
        <el-card>
          <el-statistic title="总执行次数" :value="executionStore.stats.totalExecutions" />
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card>
          <el-statistic title="成功次数" :value="executionStore.stats.successCount" />
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card>
          <el-statistic title="失败次数" :value="executionStore.stats.failureCount" />
        </el-card>
      </el-col>
      <el-col :span="6">
        <el-card>
          <el-statistic title="平均耗时" :value="executionStore.stats.averageDuration.toFixed(2)" suffix="ms" />
        </el-card>
      </el-col>
    </el-row>

    <!-- 筛选器 -->
    <el-form :inline="true" style="margin-bottom: 20px">
      <el-form-item label="任务 ID">
        <el-input v-model="filterTaskId" placeholder="输入任务 ID" clearable />
      </el-form-item>
      <el-form-item>
        <el-button type="primary" @click="handleFilter">筛选</el-button>
        <el-button @click="handleReset">重置</el-button>
      </el-form-item>
    </el-form>

    <!-- 执行记录表格 -->
    <el-table :data="executionStore.executions" style="width: 100%" v-loading="executionStore.loading">
      <el-table-column prop="id" label="ID" width="80" />
      <el-table-column prop="taskId" label="任务 ID" width="120" />
      <el-table-column prop="taskName" label="任务名称" width="150" />
      <el-table-column label="状态" width="100">
        <template #default="{ row }">
          <el-tag :type="row.success ? 'success' : 'danger'">
            {{ row.success ? '成功' : '失败' }}
          </el-tag>
        </template>
      </el-table-column>
      <el-table-column label="开始时间" width="180">
        <template #default="{ row }">
          {{ formatTimestamp(row.startTime) }}
        </template>
      </el-table-column>
      <el-table-column label="结束时间" width="180">
        <template #default="{ row }">
          {{ formatTimestamp(row.endTime) }}
        </template>
      </el-table-column>
      <el-table-column label="耗时" width="100">
        <template #default="{ row }">
          {{ row.duration }} ms
        </template>
      </el-table-column>
      <el-table-column prop="workerId" label="Worker ID" width="150" />
      <el-table-column prop="error" label="错误信息" show-overflow-tooltip />
      <el-table-column label="操作" width="100" fixed="right">
        <template #default="{ row }">
          <el-button size="small" @click="showDetail(row)">详情</el-button>
        </template>
      </el-table-column>
    </el-table>

    <!-- 分页 -->
    <el-pagination
      v-model:current-page="executionStore.pagination.page"
      v-model:page-size="executionStore.pagination.pageSize"
      :total="executionStore.pagination.total"
      :page-sizes="[20, 50, 100]"
      layout="total, sizes, prev, pager, next"
      style="margin-top: 20px"
      @current-change="handlePageChange"
      @size-change="handleSizeChange"
    />

    <!-- 详情对话框 -->
    <el-dialog v-model="showDetailDialog" title="执行详情" width="700px">
      <el-descriptions :column="1" border v-if="selectedExecution">
        <el-descriptions-item label="执行 ID">{{ selectedExecution.id }}</el-descriptions-item>
        <el-descriptions-item label="任务 ID">{{ selectedExecution.taskId }}</el-descriptions-item>
        <el-descriptions-item label="任务名称">{{ selectedExecution.taskName }}</el-descriptions-item>
        <el-descriptions-item label="状态">
          <el-tag :type="selectedExecution.success ? 'success' : 'danger'">
            {{ selectedExecution.success ? '成功' : '失败' }}
          </el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="开始时间">
          {{ formatTimestamp(selectedExecution.startTime) }}
        </el-descriptions-item>
        <el-descriptions-item label="结束时间">
          {{ formatTimestamp(selectedExecution.endTime) }}
        </el-descriptions-item>
        <el-descriptions-item label="耗时">{{ selectedExecution.duration }} ms</el-descriptions-item>
        <el-descriptions-item label="Worker ID">{{ selectedExecution.workerId }}</el-descriptions-item>
        <el-descriptions-item label="错误信息" v-if="selectedExecution.error">
          <pre>{{ selectedExecution.error }}</pre>
        </el-descriptions-item>
        <el-descriptions-item label="响应内容" v-if="selectedExecution.response">
          <pre>{{ formatResponse(selectedExecution.response) }}</pre>
        </el-descriptions-item>
      </el-descriptions>
    </el-dialog>

    <!-- 清理对话框 -->
    <el-dialog v-model="showCleanup" title="清理旧记录" width="400px">
      <el-form>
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
        <el-button @click="showCleanup = false">取消</el-button>
        <el-button type="danger" @click="handleCleanup">确认清理</el-button>
      </template>
    </el-dialog>
  </el-card>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useExecutionStore } from '@/stores/execution'
import { ElMessage, ElMessageBox } from 'element-plus'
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
pre {
  background: #f5f5f5;
  padding: 10px;
  border-radius: 4px;
  overflow-x: auto;
  max-height: 300px;
}
</style>
