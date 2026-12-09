<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { adminGetTask, type AsyncTask } from '@recruit/sdk'
import { adminClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import StatusTag from '@/components/StatusTag.vue'
import TraceId from '@/components/TraceId.vue'
import { TASK_STATUS } from '@/dict/status'
import { formatDateTime } from '@/utils/format'
import { errorMessage, errorTraceId } from '@/utils/error'

const route = useRoute()
const router = useRouter()
const id = String(route.params.id ?? '')

const task = ref<AsyncTask | null>(null)
const loading = ref(false)
const errorText = ref('')
const trace = ref('')
let timer: number | null = null

function stopPolling() {
  if (timer !== null) {
    window.clearInterval(timer)
    timer = null
  }
}

function schedule() {
  if (!task.value) return
  if (task.value.status === 'pending' || task.value.status === 'running') {
    if (timer === null) timer = window.setInterval(load, 3000)
  } else {
    stopPolling()
  }
}

async function load() {
  loading.value = true
  errorText.value = ''
  try {
    task.value = await adminGetTask(adminClient, { id })
    schedule()
  } catch (error) {
    errorText.value = errorMessage(error)
    trace.value = errorTraceId(error)
    stopPolling()
  } finally {
    loading.value = false
  }
}

onMounted(load)
onBeforeUnmount(stopPolling)
</script>

<template>
  <div class="page">
    <PageHeader :title="`异步任务 ${id}`" description="导出、批量处理等耗时任务的状态与结果">
      <el-button @click="router.back()">返回</el-button>
      <el-button type="primary" :loading="loading" @click="load">刷新</el-button>
    </PageHeader>

    <el-alert v-if="errorText" type="error" show-icon :closable="false" :title="errorText">
      <template #default><TraceId :value="trace" /></template>
    </el-alert>

    <div v-if="task" class="panel">
      <dl class="detail-grid">
        <div class="detail-item"><dt>任务 ID</dt><dd class="mono">{{ task.id }}</dd></div>
        <div class="detail-item"><dt>类型</dt><dd>{{ task.type }}</dd></div>
        <div class="detail-item"><dt>状态</dt><dd><StatusTag :value="task.status" :dict="TASK_STATUS" /></dd></div>
        <div class="detail-item"><dt>进度</dt><dd>{{ task.progress }}%</dd></div>
        <div class="detail-item"><dt>创建时间</dt><dd>{{ formatDateTime(task.created_at) }}</dd></div>
        <div class="detail-item"><dt>开始时间</dt><dd>{{ formatDateTime(task.started_at) }}</dd></div>
        <div class="detail-item"><dt>结束时间</dt><dd>{{ formatDateTime(task.finished_at) }}</dd></div>
        <div class="detail-item"><dt>可重试</dt><dd>{{ task.retryable ? '是' : '否' }}</dd></div>
      </dl>

      <el-progress :percentage="task.progress" :status="task.status === 'failed' ? 'exception' : task.status === 'succeeded' ? 'success' : undefined" class="mt12" />

      <el-alert v-if="task.error" class="mt12" type="error" :closable="false" show-icon :title="task.error" />

      <div v-if="task.result_url" class="mt12">
        <el-link :href="task.result_url" target="_blank" type="primary">下载结果文件</el-link>
      </div>
      <div v-if="task.status === 'pending' || task.status === 'running'" class="muted mt12">任务执行中，页面每 3 秒自动刷新。</div>
    </div>
  </div>
</template>

<style scoped>
.mt12 {
  margin-top: 12px;
}
</style>
