<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import TraceId from '@/components/TraceId.vue'
import { useSessionStore } from '@/stores/session'
import { errorMessage, errorTraceId } from '@/utils/error'

const route = useRoute()
const router = useRouter()
const session = useSessionStore()

const status = ref<'loading' | 'done' | 'error'>('loading')
const message = ref('')
const trace = ref('')

onMounted(async () => {
  const ticket = typeof route.query.ticket === 'string' ? route.query.ticket : ''
  if (!ticket) {
    status.value = 'error'
    message.value = '缺少代登录票据（ticket）'
    return
  }
  try {
    await session.startImpersonation(ticket)
    status.value = 'done'
    router.replace('/dashboard')
  } catch (error) {
    status.value = 'error'
    message.value = errorMessage(error)
    trace.value = errorTraceId(error)
  }
})
</script>

<template>
  <div class="wrap">
    <el-result v-if="status === 'loading'" icon="info" title="正在验证代登录票据" sub-title="验证完成后将进入只读会话" />
    <el-result v-else-if="status === 'error'" icon="error" title="代登录失败" :sub-title="message">
      <template #extra>
        <TraceId :value="trace" />
        <el-button type="primary" @click="router.replace('/login')">返回登录</el-button>
      </template>
    </el-result>
    <el-result v-else icon="success" title="已进入只读会话" sub-title="即将跳转到工作台" />
  </div>
</template>

<style scoped>
.wrap {
  min-height: 100%;
  display: flex;
  align-items: center;
  justify-content: center;
}
</style>
