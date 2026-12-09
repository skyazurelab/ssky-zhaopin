<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { adminApproveJobPost, adminDeleteJobPost, adminGetJobPost, adminOfflineJobPost, adminRejectJobPost } from '@recruit/sdk'
import { adminClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import StatusTag from '@/components/StatusTag.vue'
import TraceId from '@/components/TraceId.vue'
import PermissionButton from '@/components/PermissionButton.vue'
import ReasonDialog from '@/components/ReasonDialog.vue'
import { JOB_POST_STATUS } from '@/dict/status'
import { formatDateTime, formatSalary } from '@/utils/format'
import { errorMessage, errorTraceId } from '@/utils/error'

const route = useRoute()
const router = useRouter()
const id = Number(route.params.id)

const job = ref<any>(null)
const loading = ref(false)
const acting = ref(false)
const errorText = ref('')
const trace = ref('')
const reasonDialog = ref<{ open: boolean; mode: 'reject' | 'offline' }>({ open: false, mode: 'reject' })

async function load() {
  loading.value = true
  errorText.value = ''
  try {
    job.value = await adminGetJobPost(adminClient, { id })
  } catch (error) {
    errorText.value = errorMessage(error)
    trace.value = errorTraceId(error)
  } finally {
    loading.value = false
  }
}

async function approve() {
  acting.value = true
  try {
    await adminApproveJobPost(adminClient, { id, body: {} })
    ElMessage.success('审核通过')
    await load()
  } catch (error) {
    ElMessage.error(errorMessage(error))
  } finally {
    acting.value = false
  }
}

async function confirmReason(reason: string) {
  acting.value = true
  try {
    if (reasonDialog.value.mode === 'reject') {
      await adminRejectJobPost(adminClient, { id, body: { remark: reason } })
      ElMessage.success('已驳回')
    } else {
      await adminOfflineJobPost(adminClient, { id, body: { reason } })
      ElMessage.success('已下架')
    }
    reasonDialog.value.open = false
    await load()
  } catch (error) {
    ElMessage.error(errorMessage(error))
  } finally {
    acting.value = false
  }
}

async function remove() {
  try {
    await ElMessageBox.confirm('确认删除该职位？删除后不可恢复。', '删除确认', { type: 'warning' })
  } catch {
    return
  }
  try {
    await adminDeleteJobPost(adminClient, { id })
    ElMessage.success('已删除')
    router.replace('/recruit/jobs')
  } catch (error) {
    ElMessage.error(errorMessage(error))
  }
}

onMounted(load)
</script>

<template>
  <div class="page" v-loading="loading">
    <PageHeader :title="job?.title || '职位详情'" :description="job ? `职位 ID ${job.id}` : ''">
      <el-button @click="router.back()">返回</el-button>
      <PermissionButton code="job_post.approve" type="success" :disabled="acting" @click="approve">审核通过</PermissionButton>
      <PermissionButton code="job_post.reject" type="warning" :disabled="acting" @click="reasonDialog = { open: true, mode: 'reject' }">驳回</PermissionButton>
      <PermissionButton code="job_post.offline" type="danger" plain :disabled="acting" @click="reasonDialog = { open: true, mode: 'offline' }">强制下架</PermissionButton>
      <PermissionButton code="job_post.delete" type="danger" :disabled="acting" @click="remove">删除</PermissionButton>
    </PageHeader>

    <el-alert v-if="errorText" type="error" show-icon :closable="false" :title="errorText">
      <template #default><TraceId :value="trace" /></template>
    </el-alert>

    <template v-if="job">
      <div class="panel">
        <div class="head">
          <div>
            <h3>{{ job.title }}</h3>
            <div class="muted">
              {{ job.company?.name }} · {{ job.city?.name }} · {{ formatSalary(job.salary) }}
            </div>
          </div>
          <StatusTag :value="job.status" :dict="JOB_POST_STATUS" />
        </div>

        <dl class="detail-grid">
          <div class="detail-item"><dt>企业</dt><dd><router-link :to="`/recruit/companies/${job.company?.id}`">{{ job.company?.name }}</router-link></dd></div>
          <div class="detail-item"><dt>城市</dt><dd>{{ job.city?.name || '—' }}</dd></div>
          <div class="detail-item"><dt>地址</dt><dd>{{ job.address || '—' }}</dd></div>
          <div class="detail-item"><dt>招聘人数</dt><dd>{{ job.headcount ?? '—' }}</dd></div>
          <div class="detail-item"><dt>浏览 / 投递</dt><dd>{{ job.view_count ?? 0 }} / {{ job.application_count ?? 0 }}</dd></div>
          <div class="detail-item"><dt>发布时间</dt><dd>{{ formatDateTime(job.published_at) }}</dd></div>
          <div class="detail-item"><dt>到期时间</dt><dd>{{ formatDateTime(job.expires_at) }}</dd></div>
          <div class="detail-item"><dt>创建时间</dt><dd>{{ formatDateTime(job.created_at) }}</dd></div>
        </dl>
      </div>

      <div class="panel mt">
        <h3>职位描述</h3>
        <pre class="text">{{ job.description || '—' }}</pre>
        <h3>任职要求</h3>
        <pre class="text">{{ job.requirement || '—' }}</pre>
        <template v-if="job.benefit_tags?.length">
          <h3>福利标签</h3>
          <el-tag v-for="tag in job.benefit_tags" :key="tag" class="mr" effect="plain">{{ tag }}</el-tag>
        </template>
      </div>

      <div v-if="job.audit" class="panel mt">
        <h3>最近审核</h3>
        <dl class="detail-grid">
          <div class="detail-item"><dt>审核结果</dt><dd><StatusTag :value="job.audit.status" :dict="JOB_POST_STATUS" /></dd></div>
          <div class="detail-item"><dt>审核人</dt><dd>{{ job.audit.reviewer_name || '—' }}</dd></div>
          <div class="detail-item"><dt>审核时间</dt><dd>{{ formatDateTime(job.audit.reviewed_at) }}</dd></div>
          <div class="detail-item"><dt>备注</dt><dd>{{ job.audit.remark || '—' }}</dd></div>
        </dl>
      </div>
    </template>

    <ReasonDialog
      v-model="reasonDialog.open"
      :title="reasonDialog.mode === 'reject' ? '驳回职位' : '强制下架职位'"
      :loading="acting"
      @confirm="confirmReason"
    />
  </div>
</template>

<style scoped>
.head {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 12px;
}

h3 {
  margin: 0 0 8px;
  font-size: 15px;
}

.mt {
  margin-top: 12px;
}

.text {
  white-space: pre-wrap;
  font-family: inherit;
  color: var(--app-text-sub);
  margin: 0 0 12px;
}

.mr {
  margin-right: 6px;
}
</style>
