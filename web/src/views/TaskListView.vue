<template>
  <el-card>
    <el-row justify="space-between" align="middle">
      <el-col><h2>任务列表</h2></el-col>
      <el-col><el-button type="primary" @click="showCreate = true">新建任务</el-button></el-col>
    </el-row>
    <el-table :data="store.tasks" style="width: 100%" v-loading="store.loading">
      <el-table-column prop="id" label="ID" width="120" />
      <el-table-column prop="name" label="名称" />
      <el-table-column prop="type" label="类型" />
      <el-table-column prop="status" label="状态" />
      <el-table-column prop="nextRunAt" label="下次执行" />
      <el-table-column prop="executionCount" label="执行次数" />
      <el-table-column label="操作">
        <template #default="{ row }">
          <el-button size="small" @click="goDetail(row.id)">详情</el-button>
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
</template>

<script setup lang="ts">
import { ref, onMounted } from 'vue'
import { useTaskStore } from '@/stores/task'
import { useRouter } from 'vue-router'
import type { CreateTaskRequest } from '@/types'

const router = useRouter()
const store = useTaskStore()
const showCreate = ref(false)
const createForm = ref<CreateTaskRequest>({
  name: '',
  url: '',
  type: 'once',
  timeout: 10000,
  retryCount: 0
})

onMounted(() => {
  store.loadTasks()
})

function goDetail(id: string) {
  router.push(`/tasks/${id}`)
}

async function submitCreate() {
  await store.createTask(createForm.value)
  showCreate.value = false
  store.loadTasks()
}

async function handleDelete(id: string) {
  await store.deleteTask(id)
}
</script>
