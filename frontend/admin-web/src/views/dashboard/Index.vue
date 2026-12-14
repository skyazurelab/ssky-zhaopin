<script setup lang="ts">
import { computed, nextTick, onBeforeUnmount, onMounted, ref, watch } from 'vue'
import { useRouter } from 'vue-router'
import {
  ArrowRight,
  Briefcase,
  ChatDotRound,
  OfficeBuilding,
  Promotion,
  Shop,
  Tickets,
  WarningFilled
} from '@element-plus/icons-vue'
import * as echarts from 'echarts/core'
import type { ECharts } from 'echarts/core'
import { LineChart } from 'echarts/charts'
import { GridComponent, LegendComponent, TooltipComponent } from 'echarts/components'
import { CanvasRenderer } from 'echarts/renderers'
import { adminGetDashboard, type AdminDashboard } from '@recruit/sdk'
import { adminClient } from '@/api/client'
import { useAppStore } from '@/stores/app'
import PageHeader from '@/components/PageHeader.vue'
import TraceId from '@/components/TraceId.vue'
import { errorMessage, errorTraceId } from '@/utils/error'
import { formatDateTime } from '@/utils/format'

echarts.use([LineChart, GridComponent, TooltipComponent, LegendComponent, CanvasRenderer])

const router = useRouter()
const app = useAppStore()
const data = ref<AdminDashboard | null>(null)
const loading = ref(false)
const errorText = ref('')
const trace = ref('')
const days = ref<7 | 30 | 90>(7)
const chartRef = ref<HTMLDivElement | null>(null)
let chart: ECharts | null = null

/** 图表画在 canvas 上读不到 CSS 变量，渲染时把当前主题的色值取出来用 */
function themeColor(name: string) {
  return getComputedStyle(document.documentElement).getPropertyValue(name).trim()
}

const cards = computed(() => {
  const counts = data.value?.counts
  if (!counts) return []
  return [
    { key: 'pending_job_posts', label: '待审职位', value: counts.pending_job_posts, path: '/recruit/jobs?status=pending_review', tone: 'warning', icon: Tickets },
    { key: 'pending_companies', label: '待审企业', value: counts.pending_companies, path: '/recruit/companies?status=pending_review', tone: 'warning', icon: OfficeBuilding },
    { key: 'pending_complaints', label: '待处理投诉', value: counts.pending_complaints, path: '/service/complaints?status=pending', tone: 'danger', icon: WarningFilled },
    { key: 'open_feedback', label: '待回复反馈', value: counts.open_feedback ?? 0, path: '/service/feedback?status=pending', tone: 'primary', icon: ChatDotRound },
    { key: 'applications_today', label: '今日投递', value: counts.applications_today, path: '/recruit/applications', tone: 'primary', icon: Promotion },
    { key: 'active_job_posts', label: '在招职位', value: counts.active_job_posts, path: '/recruit/jobs?status=published', tone: 'success', icon: Briefcase },
    { key: 'active_companies', label: '正常企业', value: counts.active_companies, path: '/recruit/companies?status=active', tone: 'success', icon: Shop }
  ]
})

function renderChart() {
  if (!chartRef.value || !data.value) return
  if (!chart) chart = echarts.init(chartRef.value)
  const applications = data.value.applications_trend ?? []
  const companies = data.value.new_companies_trend ?? []
  const dates = Array.from(new Set([...applications, ...companies].map((item) => item.date))).sort()
  const axisLabel = themeColor('--app-text-weak')
  const axisLine = themeColor('--app-border')
  chart.setOption(
    {
      tooltip: { trigger: 'axis' },
      legend: { data: ['投递量', '新增企业'], textStyle: { color: themeColor('--app-text-sub') } },
      grid: { left: 40, right: 20, top: 40, bottom: 30 },
      xAxis: {
        type: 'category',
        data: dates,
        axisLabel: { color: axisLabel },
        axisLine: { lineStyle: { color: axisLine } }
      },
      yAxis: {
        type: 'value',
        minInterval: 1,
        axisLabel: { color: axisLabel },
        splitLine: { lineStyle: { color: axisLine } }
      },
      series: [
        {
          name: '投递量',
          type: 'line',
          smooth: true,
          data: dates.map((date) => applications.find((item) => item.date === date)?.count ?? 0),
          itemStyle: { color: themeColor('--app-primary') }
        },
        {
          name: '新增企业',
          type: 'line',
          smooth: true,
          data: dates.map((date) => companies.find((item) => item.date === date)?.count ?? 0),
          itemStyle: { color: themeColor('--app-success') }
        }
      ]
    },
    true
  )
}

async function load() {
  loading.value = true
  errorText.value = ''
  trace.value = ''
  try {
    data.value = await adminGetDashboard(adminClient, { query: { days: days.value } })
    await nextTick()
    renderChart()
  } catch (error) {
    errorText.value = errorMessage(error)
    trace.value = errorTraceId(error)
  } finally {
    loading.value = false
  }
}

function changeDays(value: number | string | boolean) {
  days.value = Number(value) as 7 | 30 | 90
  load()
}

function resize() {
  chart?.resize()
}

onMounted(() => {
  load()
  window.addEventListener('resize', resize)
})

onBeforeUnmount(() => {
  window.removeEventListener('resize', resize)
  chart?.dispose()
  chart = null
})

// canvas 里的颜色不会跟着 CSS 变量自动变，切换主题后重绘一次
watch(
  () => app.resolvedTheme,
  () => nextTick(renderChart)
)
</script>

<template>
  <div class="page">
    <PageHeader title="工作台" :description="`数据生成于 ${formatDateTime(data?.generated_at)} · 近 ${days} 日`">
      <el-radio-group :model-value="days" size="default" @change="changeDays">
        <el-radio-button :value="7">近 7 日</el-radio-button>
        <el-radio-button :value="30">近 30 日</el-radio-button>
        <el-radio-button :value="90">近 90 日</el-radio-button>
      </el-radio-group>
      <el-button :loading="loading" @click="load">刷新</el-button>
    </PageHeader>

    <el-alert v-if="errorText" type="error" show-icon :closable="false" :title="errorText" class="mb">
      <template #default>
        <TraceId :value="trace" />
      </template>
    </el-alert>

    <div v-loading="loading" class="stat-grid">
      <div
        v-for="card in cards"
        :key="card.key"
        class="stat"
        :class="`tone-${card.tone}`"
        role="button"
        tabindex="0"
        @click="router.push(card.path)"
        @keyup.enter="router.push(card.path)"
      >
        <div class="stat-head">
          <span class="label">{{ card.label }}</span>
          <el-icon class="stat-icon"><component :is="card.icon" /></el-icon>
        </div>
        <div class="value" :class="card.tone">{{ card.value }}</div>
        <div class="stat-foot">
          <span>查看明细</span>
          <el-icon><ArrowRight /></el-icon>
        </div>
      </div>
    </div>

    <div class="dash-row">
      <div class="panel">
        <div class="panel-head">
          <span>近 {{ days }} 日趋势</span>
          <span class="muted">投递量与新增企业</span>
        </div>
        <div ref="chartRef" class="chart"></div>
      </div>
      <div class="panel">
        <div class="panel-head"><span>待办事项</span></div>
        <el-empty v-if="!(data?.todos ?? []).length" description="暂无待办" :image-size="60" />
        <div v-for="todo in data?.todos ?? []" :key="todo.type" class="todo" @click="router.push(todo.path)">
          <div class="todo-title">
            <el-badge :value="todo.count" :type="todo.priority === 'high' ? 'danger' : 'warning'" />
            <span>{{ todo.title }}</span>
          </div>
          <el-icon class="todo-arrow"><ArrowRight /></el-icon>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.mb {
  margin-bottom: 12px;
}

/* ---------- 统计卡片 ---------- */
.stat-grid {
  display: grid;
  grid-template-columns: repeat(4, minmax(0, 1fr));
  gap: 14px;
}

.stat {
  background: var(--app-panel);
  border: 1px solid var(--app-border);
  border-radius: var(--app-radius-lg);
  padding: 16px 18px;
  cursor: pointer;
  transition: box-shadow 0.18s ease, transform 0.18s ease, border-color 0.18s ease;
  box-shadow: var(--app-shadow-sm);
  outline: none;
}

.stat:hover {
  box-shadow: var(--app-shadow);
  transform: translateY(-1px);
  border-color: var(--app-border-strong);
}

.stat:focus-visible {
  border-color: var(--app-primary);
  box-shadow: var(--app-focus-ring);
}

/* 让第 7 张卡片补满剩余列，避免末行出现空档 */
.stat-grid > .stat:nth-child(7) {
  grid-column: span 2;
}

.stat-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.stat .label {
  color: var(--app-text-weak);
  font-size: 13px;
  font-weight: 500;
}

.stat-icon {
  width: 28px;
  height: 28px;
  flex: none;
  border-radius: 8px;
  font-size: 15px;
  display: inline-flex;
  align-items: center;
  justify-content: center;
  background: var(--app-primary-soft);
  color: var(--app-primary);
}

.tone-warning .stat-icon {
  background: var(--app-warning-soft);
  color: var(--app-warning);
}

.tone-danger .stat-icon {
  background: var(--app-danger-soft);
  color: var(--app-danger);
}

.tone-success .stat-icon {
  background: var(--app-success-soft);
  color: var(--app-success);
}

.stat .value {
  margin-top: 10px;
  font-size: 30px;
  font-weight: 700;
  line-height: 1.1;
  letter-spacing: -0.5px;
  font-variant-numeric: tabular-nums;
}

.value.warning {
  color: var(--app-warning);
}

.value.danger {
  color: var(--app-danger);
}

.value.success {
  color: var(--app-success);
}

.value.primary {
  color: var(--app-primary);
}

.stat-foot {
  display: flex;
  align-items: center;
  gap: 4px;
  margin-top: 8px;
  font-size: 12px;
  color: var(--app-text-weak);
  transition: color 0.15s ease;
}

.stat:hover .stat-foot {
  color: var(--app-primary);
}

/* ---------- 趋势 + 待办 ---------- */
.dash-row {
  display: grid;
  grid-template-columns: minmax(0, 2fr) minmax(0, 1fr);
  gap: 14px;
  margin-top: 14px;
  align-items: stretch;
}

.dash-row > .panel {
  display: flex;
  flex-direction: column;
  box-shadow: var(--app-shadow-sm);
}

.panel-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  font-weight: 600;
  font-size: 15px;
  margin-bottom: 12px;
}

.panel-head .muted {
  font-weight: 400;
  font-size: 12px;
}

.chart {
  flex: 1;
  min-height: 300px;
  height: 320px;
}

.todo {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 12px;
  padding: 10px 12px;
  border-radius: var(--app-radius);
  cursor: pointer;
  transition: background 0.15s ease;
  font-size: 13.5px;
}

.todo:hover {
  background: var(--app-bg-deep);
}

.todo-title {
  display: flex;
  align-items: center;
  gap: 10px;
}

.todo-arrow {
  color: var(--app-text-weak);
  transition: transform 0.15s ease, color 0.15s ease;
}

.todo:hover .todo-arrow {
  color: var(--app-primary);
  transform: translateX(2px);
}

@media (max-width: 1200px) {
  .stat-grid {
    grid-template-columns: repeat(4, minmax(0, 1fr));
  }
}

@media (max-width: 1023px) {
  .stat-grid {
    grid-template-columns: repeat(2, minmax(0, 1fr));
  }

  .dash-row {
    grid-template-columns: minmax(0, 1fr);
  }
}
</style>
