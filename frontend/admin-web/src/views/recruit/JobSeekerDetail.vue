<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { adminGetJobSeeker, adminSetJobSeekerStatus } from '@recruit/sdk'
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
</style>
