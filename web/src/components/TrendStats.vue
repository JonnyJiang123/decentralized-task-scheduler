<template>
  <el-row :gutter="20" v-loading="loading">
    <el-col :span="6">
      <el-card shadow="hover">
        <div class="stat-header">
          <span class="stat-label">总执行次数</span>
          <el-icon v-if="(stats?.dod?.totalChange ?? 0) > 0" color="#67C23A"><CaretTop /></el-icon>
          <el-icon v-else-if="(stats?.dod?.totalChange ?? 0) < 0" color="#F56C6C"><CaretBottom /></el-icon>
        </div>
        <div class="stat-value">{{ stats?.today.totalExecutions || 0 }}</div>
        <div class="stat-footer">
          <div class="stat-change">
            <span class="label">较昨日:</span>
            <span :class="getChangeClass(stats?.dod.totalChange || 0)">
              {{ formatChange(stats?.dod.totalChange || 0) }}
              ({{ formatPercent(stats?.dod.totalPercent || 0) }})
            </span>
          </div>
          <div class="stat-change">
            <span class="label">较上周:</span>
            <span :class="getChangeClass(stats?.wow.totalChange || 0)">
              {{ formatChange(stats?.wow.totalChange || 0) }}
              ({{ formatPercent(stats?.wow.totalPercent || 0) }})
            </span>
          </div>
        </div>
      </el-card>
    </el-col>

    <el-col :span="6">
      <el-card shadow="hover">
        <div class="stat-header">
          <span class="stat-label">成功次数</span>
          <el-icon v-if="(stats?.dod?.successChange ?? 0) > 0" color="#67C23A"><CaretTop /></el-icon>
          <el-icon v-else-if="(stats?.dod?.successChange ?? 0) < 0" color="#F56C6C"><CaretBottom /></el-icon>
        </div>
        <div class="stat-value success">{{ stats?.today.successCount || 0 }}</div>
        <div class="stat-footer">
          <div class="stat-change">
            <span class="label">较昨日:</span>
            <span :class="getChangeClass(stats?.dod.successChange || 0)">
              {{ formatChange(stats?.dod.successChange || 0) }}
              ({{ formatPercent(stats?.dod.successPercent || 0) }})
            </span>
          </div>
          <div class="stat-change">
            <span class="label">较上周:</span>
            <span :class="getChangeClass(stats?.wow.successChange || 0)">
              {{ formatChange(stats?.wow.successChange || 0) }}
              ({{ formatPercent(stats?.wow.successPercent || 0) }})
            </span>
          </div>
        </div>
      </el-card>
    </el-col>

    <el-col :span="6">
      <el-card shadow="hover">
        <div class="stat-header">
          <span class="stat-label">失败次数</span>
          <el-icon v-if="(stats?.dod?.failureChange ?? 0) < 0" color="#67C23A"><CaretBottom /></el-icon>
          <el-icon v-else-if="(stats?.dod?.failureChange ?? 0) > 0" color="#F56C6C"><CaretTop /></el-icon>
        </div>
        <div class="stat-value failure">{{ stats?.today.failureCount || 0 }}</div>
        <div class="stat-footer">
          <div class="stat-change">
            <span class="label">较昨日:</span>
            <span :class="getChangeClass(-(stats?.dod.failureChange || 0))">
              {{ formatChange(stats?.dod.failureChange || 0) }}
              ({{ formatPercent(stats?.dod.failurePercent || 0) }})
            </span>
          </div>
          <div class="stat-change">
            <span class="label">较上周:</span>
            <span :class="getChangeClass(-(stats?.wow.failureChange || 0))">
              {{ formatChange(stats?.wow.failureChange || 0) }}
              ({{ formatPercent(stats?.wow.failurePercent || 0) }})
            </span>
          </div>
        </div>
      </el-card>
    </el-col>

    <el-col :span="6">
      <el-card shadow="hover">
        <div class="stat-header">
          <span class="stat-label">超时次数</span>
          <el-icon v-if="(stats?.dod?.timeoutChange ?? 0) < 0" color="#67C23A"><CaretBottom /></el-icon>
          <el-icon v-else-if="(stats?.dod?.timeoutChange ?? 0) > 0" color="#F56C6C"><CaretTop /></el-icon>
        </div>
        <div class="stat-value timeout">{{ stats?.today.timeoutCount || 0 }}</div>
        <div class="stat-footer">
          <div class="stat-change">
            <span class="label">较昨日:</span>
            <span :class="getChangeClass(-(stats?.dod.timeoutChange || 0))">
              {{ formatChange(stats?.dod.timeoutChange || 0) }}
              ({{ formatPercent(stats?.dod.timeoutPercent || 0) }})
            </span>
          </div>
          <div class="stat-change">
            <span class="label">较上周:</span>
            <span :class="getChangeClass(-(stats?.wow.timeoutChange || 0))">
              {{ formatChange(stats?.wow.timeoutChange || 0) }}
              ({{ formatPercent(stats?.wow.timeoutPercent || 0) }})
            </span>
          </div>
        </div>
      </el-card>
    </el-col>
  </el-row>
</template>

<script setup lang="ts">
import { CaretTop, CaretBottom } from '@element-plus/icons-vue'

interface PeriodStats {
  totalExecutions: number
  successCount: number
  failureCount: number
  timeoutCount: number
  successRate: number
}

interface ChangeStats {
  totalChange: number
  totalPercent: number
  successChange: number
  successPercent: number
  failureChange: number
  failurePercent: number
  timeoutChange: number
  timeoutPercent: number
}

interface TrendStats {
  today: PeriodStats
  yesterday: PeriodStats
  lastWeek: PeriodStats
  dod: ChangeStats
  wow: ChangeStats
}

defineProps<{
  stats: TrendStats | null
  loading?: boolean
}>()

function formatChange(value: number) {
  if (value > 0) return `+${value}`
  return value.toString()
}

function formatPercent(value: number) {
  if (value > 0) return `+${value.toFixed(1)}%`
  return `${value.toFixed(1)}%`
}

function getChangeClass(value: number) {
  if (value > 0) return 'positive'
  if (value < 0) return 'negative'
  return 'neutral'
}
</script>

<style scoped>
.stat-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 12px;
}

.stat-label {
  font-size: 14px;
  color: #909399;
}

.stat-value {
  font-size: 32px;
  font-weight: bold;
  color: #303133;
  margin-bottom: 16px;
}

.stat-value.success {
  color: #67C23A;
}

.stat-value.failure {
  color: #F56C6C;
}

.stat-value.timeout {
  color: #E6A23C;
}

.stat-footer {
  border-top: 1px solid #EBEEF5;
  padding-top: 12px;
}

.stat-change {
  display: flex;
  justify-content: space-between;
  font-size: 12px;
  margin-bottom: 4px;
}

.stat-change .label {
  color: #909399;
}

.stat-change .positive {
  color: #67C23A;
  font-weight: 500;
}

.stat-change .negative {
  color: #F56C6C;
  font-weight: 500;
}

.stat-change .neutral {
  color: #909399;
}
</style>
