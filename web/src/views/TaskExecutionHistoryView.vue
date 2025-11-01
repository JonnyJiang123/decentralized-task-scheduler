<template>
  <div>
    <el-card>
      <template #header>
        <el-row justify="space-between" align="middle">
          <el-col :span="12">
            <h2>{{ taskName || taskId }} - 调度历史</h2>
          </el-col>
          <el-col :span="12" style="text-align: right">
            <el-button @click="router.back()">返回</el-button>
          </el-col>
        </el-row>
      </template>

      <!-- 筛选器 -->
      <el-row :gutter="20" style="margin-bottom: 20px;">
        <el-col :span="6">
          <el-select v-model="filterStatus" placeholder="执行状态" clearable @change="loadExecutions">
            <el-option label="全部" value="" />
            <el-option label="成功" value="success" />
            <el-option label="失败" value="failure" />
            <el-option label="超时" value="timeout" />
          </el-select>
        </el-col>
        <el-col :span="18">
          <el-text type="info">
            共 {{ pagination.total }} 条记录
          </el-text>
        </el-col>
      </el-row>

      <!-- 执行记录表格 -->
      <el-table :data="executions" v-loading="loading" style="width: 100%">
        <el-table-column prop="id" label="ID" width="80" />
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag v-if="row.success" type="success">成功</el-tag>
            <el-tag v-else-if="row.isTimeout" type="warning">超时</el-tag>
            <el-tag v-else type="danger">失败</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="开始时间" width="180">
          <template #default="{ row }">{{ formatTime(row.startTime) }}</template>
        </el-table-column>
        <el-table-column label="结束时间" width="180">
          <template #default="{ row }">{{ formatTime(row.endTime) }}</template>
        </el-table-column>
        <el-table-column label="耗时" width="100">
          <template #default="{ row }">{{ row.duration }} ms</template>
        </el-table-column>
        <el-table-column prop="workerId" label="Worker ID" width="120" />
        <el-table-column label="错误信息" min-width="200">
          <template #default="{ row }">
            <el-text v-if="row.error" type="danger" truncated>{{ row.error }}</el-text>
            <el-text v-else type="success">-</el-text>
          </template>
        </el-table-column>
        <el-table-column label="操作" width="120">
          <template #default="{ row }">
            <el-button size="small" @click="showDetail(row)">详情</el-button>
          </template>
        </el-table-column>
      </el-table>

      <!-- 分页 -->
      <el-pagination
        v-model:current-page="pagination.page"
        v-model:page-size="pagination.pageSize"
        :total="pagination.total"
        :page-sizes="[10, 20, 50, 100]"
        layout="total, sizes, prev, pager, next, jumper"
        @size-change="loadExecutions"
        @current-change="loadExecutions"
        style="margin-top: 20px; justify-content: center;"
      />
    </el-card>

    <!-- 详情对话框 -->
    <el-dialog v-model="showDetailDialog" title="执行详情" width="60%">
      <el-descriptions :column="2" border v-if="selectedExecution">
        <el-descriptions-item label="执行ID">{{ selectedExecution.id }}</el-descriptions-item>
        <el-descriptions-item label="任务ID">{{ selectedExecution.taskId }}</el-descriptions-item>
        <el-descriptions-item label="任务名称">{{ selectedExecution.taskName }}</el-descriptions-item>
        <el-descriptions-item label="Worker ID">{{ selectedExecution.workerId }}</el-descriptions-item>
        <el-descriptions-item label="状态">
          <el-tag v-if="selectedExecution.success" type="success">成功</el-tag>
          <el-tag v-else-if="selectedExecution.isTimeout" type="warning">超时</el-tag>
          <el-tag v-else type="danger">失败</el-tag>
        </el-descriptions-item>
        <el-descriptions-item label="耗时">{{ selectedExecution.duration }} ms</el-descriptions-item>
        <el-descriptions-item label="开始时间" :span="2">{{ formatTime(selectedExecution.startTime) }}</el-descriptions-item>
        <el-descriptions-item label="结束时间" :span="2">{{ formatTime(selectedExecution.endTime) }}</el-descriptions-item>
        <el-descriptions-item label="创建时间" :span="2">{{ selectedExecution.createdAt }}</el-descriptions-item>
        <el-descriptions-item label="错误信息" :span="2" v-if="selectedExecution.error">
          <el-text type="danger">{{ selectedExecution.error }}</el-text>
        </el-descriptions-item>
        <el-descriptions-item label="响应内容" :span="2" v-if="selectedExecution.response">
          <el-input
            type="textarea"
            :value="selectedExecution.response"
            :rows="10"
            readonly
          />
        </el-descriptions-item>
      </el-descriptions>
    </el-dialog>
  </div>
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useRouter } from 'vue-router'
import { executionApi } from '@/api/execution'
import type { Execution } from '@/types'

const props = defineProps<{ id: string }>()
const router = useRouter()

const taskId = ref(props.id)
const taskName = ref('')
const executions = ref<Execution[]>([])
const loading = ref(false)
const filterStatus = ref('')
const pagination = ref({
  page: 1,
  pageSize: 20,
  total: 0,
  totalPage: 0
})

const showDetailDialog = ref(false)
const selectedExecution = ref<Execution | null>(null)

onMounted(() => {
  loadExecutions()
})

async function loadExecutions() {
  loading.value = true
  try {
    const params: any = {
      page: pagination.value.page,
      pageSize: pagination.value.pageSize,
      taskId: taskId.value
    }

    // 根据筛选状态添加参数
    if (filterStatus.value === 'success') {
      params.success = true
    } else if (filterStatus.value === 'failure') {
      params.success = false
      params.isTimeout = false
    } else if (filterStatus.value === 'timeout') {
      params.isTimeout = true
    }

    const response = await executionApi.list(params)
    executions.value = response.executions
    pagination.value = response.pagination

    // 获取任务名称（从第一条记录）
    if (executions.value.length > 0 && executions.value[0]) {
      taskName.value = executions.value[0].taskName
    }
  } catch (error) {
    console.error('Failed to load executions:', error)
  } finally {
    loading.value = false
  }
}

function formatTime(timestamp: number) {
  return new Date(timestamp).toLocaleString('zh-CN')
}

function showDetail(execution: Execution) {
  selectedExecution.value = execution
  showDetailDialog.value = true
}
</script>

<style scoped>
:deep(.el-card__header) {
  padding: 16px 20px;
}
</style>
