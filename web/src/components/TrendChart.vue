<template>
  <el-card shadow="hover">
    <template #header>
      <div style="display: flex; justify-content: space-between; align-items: center;">
        <h3 style="margin: 0;">执行趋势对比</h3>
        <el-tag>DOD & WOW</el-tag>
      </div>
    </template>
    <div ref="chartRef" style="width: 100%; height: 300px;"></div>
  </el-card>
</template>

<script setup lang="ts">
import { ref, onMounted, watch, onUnmounted } from 'vue'
import * as echarts from 'echarts'
import type { ECharts } from 'echarts'

interface PeriodStats {
  totalExecutions: number
  successCount: number
  failureCount: number
  timeoutCount: number
  successRate: number
}

interface TrendStats {
  today: PeriodStats
  yesterday: PeriodStats
  lastWeek: PeriodStats
}

const props = defineProps<{
  stats: TrendStats | null
  loading?: boolean
}>()

const chartRef = ref<HTMLElement>()
let chartInstance: ECharts | null = null

onMounted(() => {
  if (chartRef.value) {
    chartInstance = echarts.init(chartRef.value)
    updateChart()
    
    // 响应式调整
    window.addEventListener('resize', handleResize)
  }
})

onUnmounted(() => {
  window.removeEventListener('resize', handleResize)
  if (chartInstance) {
    chartInstance.dispose()
  }
})

watch(() => props.stats, () => {
  updateChart()
}, { deep: true })

function handleResize() {
  if (chartInstance) {
    chartInstance.resize()
  }
}

function updateChart() {
  if (!chartInstance || !props.stats) return

  const option = {
    tooltip: {
      trigger: 'axis',
      axisPointer: {
        type: 'shadow'
      },
      formatter: (params: any) => {
        let result = `<div style="font-weight: bold; margin-bottom: 8px;">${params[0].axisValue}</div>`
        const total = params.reduce((sum: number, item: any) => sum + item.value, 0)
        params.forEach((item: any) => {
          const value = item.value
          const percent = total > 0 ? ((value / total) * 100).toFixed(1) : '0.0'
          result += `
            <div style="display: flex; justify-content: space-between; align-items: center; margin: 4px 0;">
              <span>${item.marker} ${item.seriesName}</span>
              <span style="margin-left: 20px; font-weight: bold;">${value} (${percent}%)</span>
            </div>
          `
        })
        return result
      }
    },
    legend: {
      data: ['成功数', '失败数', '超时数'],
      top: 0
    },
    grid: {
      left: '3%',
      right: '4%',
      bottom: '3%',
      containLabel: true
    },
    xAxis: {
      type: 'category',
      data: ['上周同日', '昨天', '今天'],
      axisLabel: {
        fontSize: 12
      }
    },
    yAxis: {
      type: 'value',
      name: '执行次数',
      minInterval: 1,
      axisLabel: {
        fontSize: 12
      }
    },
    series: [
      {
        name: '成功数',
        type: 'line',
        smooth: true,
        data: [
          props.stats.lastWeek.successCount,
          props.stats.yesterday.successCount,
          props.stats.today.successCount
        ],
        itemStyle: {
          color: '#67C23A'
        },
        areaStyle: {
          color: {
            type: 'linear',
            x: 0,
            y: 0,
            x2: 0,
            y2: 1,
            colorStops: [
              { offset: 0, color: 'rgba(103, 194, 58, 0.3)' },
              { offset: 1, color: 'rgba(103, 194, 58, 0.1)' }
            ]
          }
        },
        emphasis: {
          focus: 'series'
        }
      },
      {
        name: '失败数',
        type: 'line',
        smooth: true,
        data: [
          props.stats.lastWeek.failureCount,
          props.stats.yesterday.failureCount,
          props.stats.today.failureCount
        ],
        itemStyle: {
          color: '#F56C6C'
        },
        areaStyle: {
          color: {
            type: 'linear',
            x: 0,
            y: 0,
            x2: 0,
            y2: 1,
            colorStops: [
              { offset: 0, color: 'rgba(245, 108, 108, 0.3)' },
              { offset: 1, color: 'rgba(245, 108, 108, 0.1)' }
            ]
          }
        },
        emphasis: {
          focus: 'series'
        }
      },
      {
        name: '超时数',
        type: 'line',
        smooth: true,
        data: [
          props.stats.lastWeek.timeoutCount,
          props.stats.yesterday.timeoutCount,
          props.stats.today.timeoutCount
        ],
        itemStyle: {
          color: '#E6A23C'
        },
        areaStyle: {
          color: {
            type: 'linear',
            x: 0,
            y: 0,
            x2: 0,
            y2: 1,
            colorStops: [
              { offset: 0, color: 'rgba(230, 162, 60, 0.3)' },
              { offset: 1, color: 'rgba(230, 162, 60, 0.1)' }
            ]
          }
        },
        emphasis: {
          focus: 'series'
        }
      }
    ]
  }

  chartInstance.setOption(option)
}
</script>

<style scoped>
:deep(.el-card__header) {
  padding: 16px 20px;
}

:deep(.el-card__body) {
  padding: 20px;
}
</style>
