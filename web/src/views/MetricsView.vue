<template>
  <el-card shadow="hover" style="border-radius: 12px">
    <template #header>
      <div style="display: flex; justify-content: space-between; align-items: center">
        <span style="font-weight: bold; font-size: 18px; background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); -webkit-background-clip: text; -webkit-text-fill-color: transparent">
          <el-icon style="margin-right: 8px; vertical-align: middle"><Monitor /></el-icon>
          系统监控
        </span>
        <el-button type="primary" :icon="Refresh" @click="loadMetrics" :loading="loading" round>刷新</el-button>
      </div>
    </template>

    <div v-if="metrics">
      <!-- 基础信息 -->
      <el-descriptions :column="3" border style="margin-bottom: 20px; border-radius: 8px; overflow: hidden">
        <el-descriptions-item label="Worker ID">
          <el-tag v-if="metrics.workerId" type="primary" effect="light" round>{{ metrics.workerId }}</el-tag>
          <el-text v-else type="info">未配置</el-text>
        </el-descriptions-item>
        <el-descriptions-item label="实例名称">
          <el-text type="primary" style="font-weight: 500">{{ metrics.workerName }}</el-text>
        </el-descriptions-item>
        <el-descriptions-item label="运行时长">
          <el-text type="success" style="font-weight: 500">{{ formatUptime(metrics.uptime) }}</el-text>
        </el-descriptions-item>
      </el-descriptions>

      <!-- 资源使用 -->
      <el-row :gutter="20" style="margin-bottom: 20px">
        <el-col :span="8">
          <el-card shadow="hover" class="metric-card">
            <el-statistic title="CPU 使用率" :value="metrics.cpuUsage" :precision="2" suffix="%" />
            <el-progress
              :percentage="Math.min(metrics.cpuUsage, 100)"
              :color="getProgressColor(metrics.cpuUsage)"
              :stroke-width="12"
              striped
              striped-flow
              style="margin-top: 10px"
            />
          </el-card>
        </el-col>
        <el-col :span="8">
          <el-card shadow="hover" class="metric-card">
            <el-statistic title="内存使用率" :value="metrics.memoryUsage" :precision="2" suffix="%" />
            <el-progress
              :percentage="Math.min(metrics.memoryUsage, 100)"
              :color="getProgressColor(metrics.memoryUsage)"
              :stroke-width="12"
              striped
              striped-flow
              style="margin-top: 10px"
            />
            <div style="margin-top: 10px; font-size: 12px; color: #909399">
              <el-text type="info">{{ metrics.memoryUsedMB }} MB / {{ metrics.memoryTotalMB }} MB</el-text>
            </div>
          </el-card>
        </el-col>
        <el-col :span="8">
          <el-card shadow="hover" class="metric-card">
            <el-statistic title="Goroutines" :value="metrics.goroutines" />
            <div style="margin-top: 10px; font-size: 12px; color: #909399">
              <el-tag type="success" effect="light" size="small" round>
                <el-icon style="margin-right: 4px"><VideoPlay /></el-icon>
                正在运行: {{ metrics.runningTasks }}
              </el-tag>
            </div>
          </el-card>
        </el-col>
      </el-row>

      <!-- 任务执行统计 -->
      <el-row :gutter="20">
        <el-col :span="6">
          <el-card shadow="hover" class="stat-card stat-primary">
            <el-statistic title="总执行次数" :value="metrics.totalExecutions">
              <template #prefix>
                <el-icon color="#409eff" :size="24"><DataAnalysis /></el-icon>
              </template>
            </el-statistic>
          </el-card>
        </el-col>
        <el-col :span="6">
          <el-card shadow="hover" class="stat-card stat-success">
            <el-statistic title="成功次数" :value="metrics.successCount">
              <template #prefix>
                <el-icon color="#67c23a" :size="24"><CircleCheck /></el-icon>
              </template>
            </el-statistic>
          </el-card>
        </el-col>
        <el-col :span="6">
          <el-card shadow="hover" class="stat-card stat-danger">
            <el-statistic title="失败次数" :value="metrics.failureCount">
              <template #prefix>
                <el-icon color="#f56c6c" :size="24"><CircleClose /></el-icon>
              </template>
            </el-statistic>
          </el-card>
        </el-col>
        <el-col :span="6">
          <el-card shadow="hover" class="stat-card stat-warning">
            <el-statistic title="超时次数" :value="metrics.timeoutCount">
              <template #prefix>
                <el-icon color="#e6a23c" :size="24"><Clock /></el-icon>
              </template>
            </el-statistic>
          </el-card>
        </el-col>
      </el-row>

      <!-- 性能指标 -->
      <el-row :gutter="20" style="margin-top: 20px">
        <el-col :span="12">
          <el-card shadow="hover" class="metric-card">
            <el-statistic
              title="平均执行时长"
              :value="metrics.avgDuration"
              :precision="2"
              suffix="ms"
            >
              <template #prefix>
                <el-icon color="#409eff" :size="20"><Timer /></el-icon>
              </template>
            </el-statistic>
          </el-card>
        </el-col>
        <el-col :span="12">
          <el-card shadow="hover" class="metric-card">
            <el-statistic
              title="平均调度延迟"
              :value="metrics.avgScheduleDelay"
              :precision="2"
              suffix="ms"
            >
              <template #prefix>
                <el-icon color="#e6a23c" :size="20"><Clock /></el-icon>
              </template>
            </el-statistic>
          </el-card>
        </el-col>
      </el-row>

      <!-- 成功率 -->
      <el-card shadow="hover" class="success-rate-card" style="margin-top: 20px">
        <template #header>
          <span style="font-weight: bold; font-size: 16px">
            <el-icon style="margin-right: 6px"><DataAnalysis /></el-icon>
            任务成功率
          </span>
        </template>
        <div style="text-align: center; padding: 20px">
          <el-progress
            type="dashboard"
            :percentage="successRate"
            :color="getSuccessRateColor(successRate)"
            :width="220"
            :stroke-width="16"
          >
            <template #default="{ percentage }">
              <span style="font-size: 32px; font-weight: bold; background: linear-gradient(135deg, #667eea 0%, #764ba2 100%); -webkit-background-clip: text; -webkit-text-fill-color: transparent">{{ percentage }}%</span>
              <div style="font-size: 14px; color: #909399; margin-top: 8px">
                {{ metrics.successCount }} / {{ metrics.totalExecutions }}
              </div>
            </template>
          </el-progress>
        </div>
      </el-card>

      <!-- 自动刷新提示 -->
      <el-alert
        type="info"
        :closable="false"
        style="margin-top: 20px; border-radius: 8px"
        :title="`数据每 ${refreshInterval / 1000} 秒自动刷新`"
        show-icon
      />
    </div>

    <el-empty v-else description="加载中..." />
  </el-card>
</template>

<script setup lang="ts">
import { ref, onMounted, onUnmounted, computed } from 'vue'
import {
  Monitor,
  Refresh,
  DataAnalysis,
  CircleCheck,
  CircleClose,
  Clock,
  Timer,
  VideoPlay,
} from '@element-plus/icons-vue'
import api from '@/api'

interface SystemMetrics {
  workerId: string
  workerName: string
  uptime: number
  cpuUsage: number
  memoryUsage: number
  memoryUsedMB: number
  memoryTotalMB: number
  goroutines: number
  runningTasks: number
  totalExecutions: number
  successCount: number
  failureCount: number
  timeoutCount: number
  avgDuration: number
  avgScheduleDelay: number
}

const metrics = ref<SystemMetrics | null>(null)
const loading = ref(false)
const refreshInterval = 5000 // 5秒刷新一次
let timer: number | null = null

// 计算成功率
const successRate = computed(() => {
  if (!metrics.value || metrics.value.totalExecutions === 0) return 0
  return Math.round((metrics.value.successCount / metrics.value.totalExecutions) * 100)
})

// 加载监控数据
const loadMetrics = async () => {
  loading.value = true
  try {
    const response = await api.get<any, SystemMetrics>('/metrics')
    metrics.value = response
  } catch (error) {
    console.error('Failed to load metrics:', error)
  } finally {
    loading.value = false
  }
}

// 格式化运行时长
const formatUptime = (seconds: number): string => {
  const days = Math.floor(seconds / 86400)
  const hours = Math.floor((seconds % 86400) / 3600)
  const minutes = Math.floor((seconds % 3600) / 60)
  const secs = Math.floor(seconds % 60)

  const parts = []
  if (days > 0) parts.push(`${days}天`)
  if (hours > 0) parts.push(`${hours}小时`)
  if (minutes > 0) parts.push(`${minutes}分钟`)
  if (secs > 0 || parts.length === 0) parts.push(`${secs}秒`)

  return parts.join(' ')
}

// 获取进度条颜色
const getProgressColor = (value: number): string => {
  if (value < 50) return '#67c23a'
  if (value < 80) return '#e6a23c'
  return '#f56c6c'
}

// 获取成功率颜色
const getSuccessRateColor = (rate: number): string => {
  if (rate >= 95) return '#67c23a'
  if (rate >= 80) return '#e6a23c'
  return '#f56c6c'
}

// 启动自动刷新
const startAutoRefresh = () => {
  timer = window.setInterval(() => {
    loadMetrics()
  }, refreshInterval)
}

// 停止自动刷新
const stopAutoRefresh = () => {
  if (timer) {
    clearInterval(timer)
    timer = null
  }
}

onMounted(() => {
  loadMetrics()
  startAutoRefresh()
})

onUnmounted(() => {
  stopAutoRefresh()
})
</script>

<style scoped>
:deep(.el-statistic__head) {
  font-size: 14px;
  color: #909399;
}

:deep(.el-statistic__content) {
  font-size: 24px;
  font-weight: bold;
}

.metric-card {
  border-radius: 12px;
  transition: all 0.3s ease;
}

.metric-card:hover {
  transform: translateY(-4px);
  box-shadow: 0 8px 16px rgba(102, 126, 234, 0.15);
}

.stat-card {
  border-radius: 12px;
  transition: all 0.3s ease;
  border-left: 4px solid transparent;
}

.stat-card:hover {
  transform: translateY(-4px);
}

.stat-primary {
  border-left-color: #409eff;
}

.stat-primary:hover {
  box-shadow: 0 8px 16px rgba(64, 158, 255, 0.2);
}

.stat-success {
  border-left-color: #67c23a;
}

.stat-success:hover {
  box-shadow: 0 8px 16px rgba(103, 194, 58, 0.2);
}

.stat-danger {
  border-left-color: #f56c6c;
}

.stat-danger:hover {
  box-shadow: 0 8px 16px rgba(245, 108, 108, 0.2);
}

.stat-warning {
  border-left-color: #e6a23c;
}

.stat-warning:hover {
  box-shadow: 0 8px 16px rgba(230, 162, 60, 0.2);
}

.success-rate-card {
  border-radius: 12px;
  background: linear-gradient(135deg, rgba(102, 126, 234, 0.05) 0%, rgba(118, 75, 162, 0.05) 100%);
}
</style>
