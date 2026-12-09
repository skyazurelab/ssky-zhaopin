<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { adminGetFeedback, adminReplyFeedback } from '@recruit/sdk'
import { adminClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import StatusTag from '@/components/StatusTag.vue'
import TraceId from '@/components/TraceId.vue'
import PermissionButton from '@/components/PermissionButton.vue'
import { FEEDBACK_STATUS } from '@/dict/status'
import { formatDateTime } from '@/utils/format'
import { errorMessage, errorTraceId } from '@/utils/error'

const route = useRoute()
const router = useRouter()
const id = Number(route.params.id)

const item = ref<any>(null)
const loading = ref(false)
const saving = ref(false)
const errorText = ref('')
const trace = ref('')
const reply = ref('')
const nextStatus = ref('resolved')
const dialogOpen = ref(false)

async function load() {
  loading.value = true
  try {
    item.value = await adminGetFeedback(adminClient, { id })
  } catch (error) {
    errorText.value = errorMessage(error)
    trace.value = errorTraceId(error)
  } finally {
    loading.value = false
  }
}

async function submit() {
  if (reply.value.trim().length < 2) {
    ElMessage.warning('请填写回复内容')
    return
  }
  saving.value = true
  try {
    await adminReplyFeedback(adminClient, { id, body: { reply: reply.value.trim(), status: nextStatus.value as any } })
    ElMessage.success('回复已发送')
    dialogOpen.value = false
    await load()
  } catch (error) {
    ElMessage.error(errorMessage(error))
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="page" v-loading="loading">
    <PageHeader :title="`反馈详情 #${id}`">
      <el-button @click="router.back()">返回</el-button>
      <PermissionButton code="feedback.reply" type="primary" @click="dialogOpen = true">回复</PermissionButton>
    </PageHeader>

    <el-alert v-if="errorText" type="error" show-icon :closable="false" :title="errorText">
      <template #default><TraceId :value="trace" /></template>
    </el-alert>

    <div v-if="item" class="panel">
      <dl class="detail-grid">
        <div class="detail-item"><dt>状态</dt><dd><StatusTag :value="item.status" :dict="FEEDBACK_STATUS" /></dd></div>
        <div class="detail-item"><dt>类型</dt><dd>{{ item.type }}</dd></div>
        <div class="detail-item"><dt>用户</dt><dd>{{ item.user?.nickname || '匿名' }}</dd></div>
        <div class="detail-item"><dt>联系方式</dt><dd>{{ item.contact || '—' }}</dd></div>
        <div class="detail-item"><dt>页面</dt><dd>{{ item.page_url || '—' }}</dd></div>
        <div class="detail-item"><dt>设备</dt><dd>{{ item.device || '—' }} {{ item.app_version || '' }}</dd></div>
        <div class="detail-item"><dt>提交时间</dt><dd>{{ formatDateTime(item.created_at) }}</dd></div>
        <div class="detail-item"><dt>SLA</dt><dd>{{ item.sla_breached ? '已超时' : '正常' }}</dd></div>
      </dl>
      <h3 class="mt">反馈内容</h3>
      <pre class="text">{{ item.content }}</pre>
      <div v-if="item.images?.length">
        <el-image v-for="url in item.images" :key="url" :src="url" :preview-src-list="item.images" class="thumb" fit="cover" />
      </div>
      <template v-if="item.reply">
        <h3 class="mt">回复记录</h3>
        <pre class="text">{{ item.reply }}</pre>
        <div class="muted">回复时间：{{ formatDateTime(item.replied_at) }}</div>
      </template>
      <template v-if="item.internal_note">
        <h3 class="mt">内部备注</h3>
        <pre class="text">{{ item.internal_note }}</pre>
      </template>
    </div>

    <el-dialog v-model="dialogOpen" title="回复反馈" width="520px">
      <el-form label-width="80px">
        <el-form-item label="处理状态">
          <el-select v-model="nextStatus" style="width: 180px">
            <el-option v-for="(meta, value) in FEEDBACK_STATUS" :key="value" :label="meta.label" :value="value" />
          </el-select>
        </el-form-item>
        <el-form-item label="回复内容" required>
          <el-input v-model="reply" type="textarea" :rows="4" maxlength="500" show-word-limit />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialogOpen = false">取消</el-button>
        <el-button type="primary" :loading="saving" @click="submit">发送回复</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
h3 {
  margin: 16px 0 8px;
  font-size: 15px;
}

.mt {
  margin-top: 16px;
}

.text {
  white-space: pre-wrap;
  font-family: inherit;
  color: var(--app-text-sub);
  margin: 0;
}

.thumb {
  width: 96px;
  height: 96px;
  border-radius: 6px;
  margin-right: 8px;
}
</style>
