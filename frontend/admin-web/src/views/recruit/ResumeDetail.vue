<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { adminGetResume, adminUpdateResumeStatus } from '@recruit/sdk'
import { adminClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import StatusTag from '@/components/StatusTag.vue'
import TraceId from '@/components/TraceId.vue'
import PermissionButton from '@/components/PermissionButton.vue'
import ReasonDialog from '@/components/ReasonDialog.vue'
import { RESUME_STATUS } from '@/dict/status'
import { educationLabel, formatDate, formatDateTime, formatSalary, maskMobile } from '@/utils/format'
import { errorMessage, errorTraceId } from '@/utils/error'

const route = useRoute()
const router = useRouter()
const id = Number(route.params.id)

const resume = ref<any>(null)
const loading = ref(false)
const acting = ref(false)
const errorText = ref('')
const trace = ref('')
const dialog = ref<{ open: boolean; next: 'active' | 'blocked' }>({ open: false, next: 'blocked' })

async function load() {
  loading.value = true
  errorText.value = ''
  try {
    resume.value = await adminGetResume(adminClient, { id })
  } catch (error) {
    errorText.value = errorMessage(error)
    trace.value = errorTraceId(error)
  } finally {
    loading.value = false
  }
}

async function confirmStatus(reason: string) {
  acting.value = true
  try {
    await adminUpdateResumeStatus(adminClient, { id, body: { status: dialog.value.next, reason } })
    ElMessage.success('简历状态已更新')
    dialog.value.open = false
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
    <PageHeader :title="resume?.title || '简历详情'" :description="resume ? `简历 ID ${id}` : ''">
      <el-button @click="router.back()">返回</el-button>
      <PermissionButton
        code="resume.status"
        :type="resume?.status === 'blocked' ? 'success' : 'danger'"
        :disabled="acting"
        @click="dialog = { open: true, next: resume?.status === 'blocked' ? 'active' : 'blocked' }"
      >
        {{ resume?.status === 'blocked' ? '恢复简历' : '屏蔽简历' }}
      </PermissionButton>
    </PageHeader>

    <el-alert v-if="errorText" type="error" show-icon :closable="false" :title="errorText">
      <template #default><TraceId :value="trace" /></template>
    </el-alert>

    <template v-if="resume">
      <div class="panel">
        <dl class="detail-grid">
          <div class="detail-item"><dt>状态</dt><dd><StatusTag :value="resume.status" :dict="RESUME_STATUS" /></dd></div>
          <div class="detail-item"><dt>姓名</dt><dd>{{ resume.name || '—' }}</dd></div>
          <div class="detail-item"><dt>性别</dt><dd>{{ resume.gender === 'male' ? '男' : resume.gender === 'female' ? '女' : '—' }}</dd></div>
          <div class="detail-item"><dt>年龄</dt><dd>{{ resume.age ?? '—' }}</dd></div>
          <div class="detail-item"><dt>手机号</dt><dd>{{ maskMobile(resume.mobile) }}</dd></div>
          <div class="detail-item"><dt>邮箱</dt><dd>{{ resume.email || '—' }}</dd></div>
          <div class="detail-item"><dt>学历</dt><dd>{{ educationLabel(resume.education_level) }}</dd></div>
          <div class="detail-item"><dt>工作经验</dt><dd>{{ resume.work_years ?? '—' }} 年</dd></div>
          <div class="detail-item"><dt>期望城市</dt><dd>{{ resume.current_city?.name || '—' }}</dd></div>
          <div class="detail-item">
            <dt>期望薪资</dt>
            <dd>{{ formatSalary({ min_cent: resume.expect?.salary_min_cent, max_cent: resume.expect?.salary_max_cent }) }}</dd>
          </div>
          <div class="detail-item"><dt>公开状态</dt><dd>{{ resume.is_public ? '公开' : '仅自己与投递方' }}</dd></div>
          <div class="detail-item"><dt>更新时间</dt><dd>{{ formatDateTime(resume.updated_at) }}</dd></div>
        </dl>
      </div>

      <div class="panel mt">
        <h3>自我介绍</h3>
        <pre class="text">{{ resume.self_intro || '—' }}</pre>
      </div>

      <div class="panel mt">
        <h3>教育经历</h3>
        <el-empty v-if="!(resume.educations ?? []).length" description="暂无" :image-size="50" />
        <el-table v-else :data="resume.educations" border size="small">
          <el-table-column prop="school" label="学校" min-width="160" />
          <el-table-column prop="major" label="专业" min-width="140" />
          <el-table-column label="学历" width="110">
            <template #default="{ row }">{{ educationLabel(row.degree) }}</template>
          </el-table-column>
          <el-table-column label="时间" width="200">
            <template #default="{ row }">{{ formatDate(row.start_on) }} ~ {{ formatDate(row.end_on) }}</template>
          </el-table-column>
        </el-table>

        <h3 class="mt">工作经历</h3>
        <el-empty v-if="!(resume.works ?? []).length" description="暂无" :image-size="50" />
        <el-table v-else :data="resume.works" border size="small">
          <el-table-column prop="company_name" label="公司" min-width="160" />
          <el-table-column prop="position" label="职位" min-width="140" />
          <el-table-column label="时间" width="200">
            <template #default="{ row }">{{ formatDate(row.start_on) }} ~ {{ row.is_current ? '至今' : formatDate(row.end_on) }}</template>
          </el-table-column>
          <el-table-column prop="description" label="职责" min-width="240" show-overflow-tooltip />
        </el-table>

        <h3 class="mt">项目经历</h3>
        <el-empty v-if="!(resume.projects ?? []).length" description="暂无" :image-size="50" />
        <el-table v-else :data="resume.projects" border size="small">
          <el-table-column prop="name" label="项目" min-width="180" />
          <el-table-column prop="role" label="角色" width="140" />
          <el-table-column prop="description" label="描述" min-width="240" show-overflow-tooltip />
        </el-table>
      </div>
    </template>

    <ReasonDialog
      v-model="dialog.open"
      :title="dialog.next === 'blocked' ? '屏蔽简历' : '恢复简历'"
      :label="dialog.next === 'blocked' ? '屏蔽原因' : '恢复原因'"
      :loading="acting"
      @confirm="confirmStatus"
    />
  </div>
</template>

<style scoped>
h3 {
  margin: 0 0 10px;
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
</style>
