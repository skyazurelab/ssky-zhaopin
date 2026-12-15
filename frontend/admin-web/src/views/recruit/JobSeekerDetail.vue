<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { adminGetJobSeeker, adminSetJobSeekerStatus, adminUpdateJobSeeker } from '@recruit/sdk'
import { adminClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import StatusTag from '@/components/StatusTag.vue'
import TraceId from '@/components/TraceId.vue'
import PermissionButton from '@/components/PermissionButton.vue'
import ReasonDialog from '@/components/ReasonDialog.vue'
import { JOB_SEEKER_STATUS, RESUME_STATUS } from '@/dict/status'
import { EDUCATION_LEVEL, GENDER, JOB_INTENT_STATUS, profileLabel } from '@/dict/profile'
import { formatDateTime } from '@/utils/format'
import { errorMessage, errorTraceId } from '@/utils/error'

const route = useRoute()
const router = useRouter()
const id = Number(route.params.id)

const detail = ref<Record<string, any> | null>(null)
const loading = ref(false)
const acting = ref(false)
const errorText = ref('')
const trace = ref('')
const banDialog = ref(false)
const editDialog = ref(false)
const editForm = ref({ nickname: '', mobile: '', email: '' })
const editErrors = ref<Record<string, string>>({})

async function load() {
  loading.value = true
  errorText.value = ''
  try {
    detail.value = await adminGetJobSeeker(adminClient, { id })
  } catch (error) {
    errorText.value = errorMessage(error)
    trace.value = errorTraceId(error)
  } finally {
    loading.value = false
  }
}

function openEdit() {
  if (!detail.value) return
  editForm.value = {
    nickname: detail.value.nickname ?? '',
    mobile: detail.value.mobile ?? '',
    email: detail.value.email ?? ''
  }
  editErrors.value = {}
  editDialog.value = true
}

async function saveEdit() {
  acting.value = true
  editErrors.value = {}
  try {
    const body: Record<string, any> = {}
    if (editForm.value.nickname !== detail.value?.nickname) body.nickname = editForm.value.nickname
    if (editForm.value.mobile !== detail.value?.mobile) body.mobile = editForm.value.mobile
    if (editForm.value.email !== detail.value?.email) body.email = editForm.value.email || null
    if (Object.keys(body).length > 0) {
      await adminUpdateJobSeeker(adminClient, { id, body })
    }
    ElMessage.success('资料已更新')
    editDialog.value = false
    await load()
  } catch (error: any) {
    if (error.data?.errors) {
      for (const e of error.data.errors) {
        editErrors.value[e.field] = e.message
      }
    } else {
      ElMessage.error(errorMessage(error))
    }
  } finally {
    acting.value = false
  }
}

async function confirmBan(reason: string) {
  acting.value = true
  try {
    await adminSetJobSeekerStatus(adminClient, { id, body: { status: 'disabled', reason } })
    ElMessage.success('已封禁，该账号已强制下线')
    banDialog.value = false
    await load()
  } catch (error) {
    ElMessage.error(errorMessage(error))
  } finally {
    acting.value = false
  }
}

async function unban() {
  try {
    await ElMessageBox.confirm('确认解封该账号？解封后该用户可重新登录。', '解封账号', { type: 'warning' })
  } catch {
    return
  }
  acting.value = true
  try {
    await adminSetJobSeekerStatus(adminClient, { id, body: { status: 'active' } })
    ElMessage.success('已解封')
    await load()
  } catch (error) {
    ElMessage.error(errorMessage(error))
  } finally {
    acting.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="page" v-loading="loading">
    <PageHeader :title="detail?.nickname || detail?.mobile || '求职者详情'" :description="detail ? `求职者 ID ${id}` : ''">
      <el-button @click="router.back()">返回</el-button>
      <PermissionButton code="user.update" type="primary" plain @click="openEdit">
        编辑资料
      </PermissionButton>
      <PermissionButton
        v-if="detail && detail.status !== 'disabled'"
        code="user.status"
        type="danger"
        plain
        :disabled="acting"
        @click="banDialog = true"
      >
        封禁账号
      </PermissionButton>
      <PermissionButton v-else-if="detail" code="user.status" type="success" plain :disabled="acting" @click="unban">
        解封账号
      </PermissionButton>
    </PageHeader>

    <el-alert v-if="errorText" type="error" show-icon :closable="false" :title="errorText">
      <template #default><TraceId :value="trace" /></template>
    </el-alert>

    <template v-if="detail">
      <div class="panel">
        <h3>账号信息</h3>
        <dl class="detail-grid">
          <div class="detail-item"><dt>账号状态</dt><dd><StatusTag :value="detail.status" :dict="JOB_SEEKER_STATUS" /></dd></div>
          <div class="detail-item"><dt>手机号</dt><dd>{{ detail.mobile || '—' }}</dd></div>
          <div class="detail-item"><dt>昵称</dt><dd>{{ detail.nickname || '—' }}</dd></div>
          <div class="detail-item"><dt>性别</dt><dd>{{ profileLabel(GENDER, detail.gender) }}</dd></div>
          <div class="detail-item"><dt>邮箱</dt><dd>{{ detail.email || '—' }}</dd></div>
          <div class="detail-item"><dt>注册时间</dt><dd>{{ formatDateTime(detail.created_at) }}</dd></div>
          <div class="detail-item"><dt>最近登录</dt><dd>{{ formatDateTime(detail.last_login_at) }}</dd></div>
          <div class="detail-item"><dt>简历总数</dt><dd>{{ detail.resume_count ?? 0 }} 份</dd></div>
        </dl>
      </div>

      <div class="panel mt">
        <h3>默认简历</h3>
        <template v-if="detail.resume_id">
          <dl class="detail-grid">
            <div class="detail-item"><dt>简历名称</dt><dd>{{ detail.resume_name || '未命名简历' }}</dd></div>
            <div class="detail-item"><dt>简历状态</dt><dd><StatusTag :value="detail.resume_status" :dict="RESUME_STATUS" /></dd></div>
            <div class="detail-item"><dt>学历</dt><dd>{{ profileLabel(EDUCATION_LEVEL, detail.education_level) }}</dd></div>
            <div class="detail-item"><dt>工作年限</dt><dd>{{ detail.work_years ?? 0 }} 年</dd></div>
            <div class="detail-item"><dt>求职状态</dt><dd>{{ profileLabel(JOB_INTENT_STATUS, detail.job_status) }}</dd></div>
            <div class="detail-item"><dt>期望城市</dt><dd>{{ detail.expect_city_code || '—' }}</dd></div>
            <div class="detail-item"><dt>简历更新时间</dt><dd>{{ formatDateTime(detail.resume_updated_at) }}</dd></div>
          </dl>
          <el-button class="mt8" @click="router.push(`/recruit/resumes/${detail.resume_id}`)">查看该简历</el-button>
        </template>
        <el-empty v-else description="该账号暂无默认简历（未创建或简历已被屏蔽）" :image-size="72" />
      </div>
    </template>

    <ReasonDialog
      v-model="banDialog"
      title="封禁账号"
      label="封禁原因"
      :min-length="2"
      :loading="acting"
      @confirm="confirmBan"
    />

    <el-dialog v-model="editDialog" title="编辑资料" width="480px" :close-on-click-modal="false">
      <el-form label-width="80px">
        <el-form-item label="昵称">
          <el-input v-model="editForm.nickname" placeholder="2-40字" :class="{ 'is-error': editErrors.nickname }" />
          <div v-if="editErrors.nickname" class="field-error">{{ editErrors.nickname }}</div>
        </el-form-item>
        <el-form-item label="手机号">
          <el-input v-model="editForm.mobile" placeholder="11位手机号" :class="{ 'is-error': editErrors.mobile }" />
          <div v-if="editErrors.mobile" class="field-error">{{ editErrors.mobile }}</div>
        </el-form-item>
        <el-form-item label="邮箱">
          <el-input v-model="editForm.email" placeholder="选填，留空则清除" :class="{ 'is-error': editErrors.email }" />
          <div v-if="editErrors.email" class="field-error">{{ editErrors.email }}</div>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="editDialog = false">取消</el-button>
        <el-button type="primary" :loading="acting" @click="saveEdit">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
h3 {
  margin: 0 0 10px;
  font-size: 15px;
}

.mt {
  margin-top: 12px;
}

.mt8 {
  margin-top: 8px;
}

.field-error {
  color: var(--el-color-danger);
  font-size: 12px;
  margin-top: 4px;
}

.is-error :deep(.el-input__wrapper) {
  box-shadow: 0 0 0 1px var(--el-color-danger) inset;
}
</style>
