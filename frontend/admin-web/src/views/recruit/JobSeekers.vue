<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { adminListJobSeekers, adminSetJobSeekerStatus, adminUpdateJobSeeker } from '@recruit/sdk'
import { adminClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import DataTable, { type TableColumn } from '@/components/DataTable.vue'
import StatusTag from '@/components/StatusTag.vue'
import PermissionButton from '@/components/PermissionButton.vue'
import ReasonDialog from '@/components/ReasonDialog.vue'
import { useTable } from '@/composables/useTable'
import { JOB_SEEKER_STATUS } from '@/dict/status'
import { EDUCATION_LEVEL, JOB_INTENT_STATUS, profileLabel } from '@/dict/profile'
import { formatDateTime } from '@/utils/format'
import { errorMessage } from '@/utils/error'

const route = useRoute()
const router = useRouter()

const keyword = ref(typeof route.query.keyword === 'string' ? route.query.keyword : '')
const status = ref(typeof route.query.status === 'string' ? route.query.status : '')
const hasResume = ref(typeof route.query.has_resume === 'string' ? route.query.has_resume : '')
const acting = ref(false)
const countsLoaded = ref(false)
const counts = ref({ total: 0, active: 0, disabled: 0, with_resume: 0 })
const banDialog = ref<{ open: boolean; row: Record<string, any> | null }>({ open: false, row: null })
const editDialog = ref<{ open: boolean; row: Record<string, any> | null }>({ open: false, row: null })
const editForm = ref({ nickname: '', mobile: '', email: '' })
const editErrors = ref<Record<string, string>>({})

const columns: TableColumn[] = [
  { prop: 'id', label: 'ID', width: 80 },
  { prop: 'mobile', label: '手机号', width: 130 },
  { prop: 'nickname', label: '昵称', minWidth: 120 },
  { prop: 'resume_name', label: '默认简历', minWidth: 160 },
  { prop: 'education_level', label: '学历', width: 90 },
  { prop: 'work_years', label: '经验', width: 90 },
  { prop: 'job_status', label: '求职状态', width: 100 },
  { prop: 'status', label: '账号状态', width: 100 },
  { prop: 'last_login_at', label: '最近登录', width: 140 },
  { prop: 'created_at', label: '注册时间', width: 140 }
]

const { rows, total, page, pageSize, loading, error, load, reload, setPage, setPageSize } = useTable<any>(
  async (query) => {
    const result = await adminListJobSeekers(adminClient, {
      query: {
        keyword: keyword.value || undefined,
        status: (status.value || undefined) as any,
        has_resume: (hasResume.value || undefined) as any,
        ...query
      }
    })
    // counts 与当前筛选口径一致（后端按筛选条件统计），每次查询都刷新。
    counts.value = {
      total: result.counts?.total ?? 0,
      active: result.counts?.active ?? 0,
      disabled: result.counts?.disabled ?? 0,
      with_resume: result.counts?.with_resume ?? 0
    }
    countsLoaded.value = true
    return result as { list: any[]; total?: number }
  },
  { immediate: false }
)

function search() {
  router.replace({
    query: {
      keyword: keyword.value || undefined,
      status: status.value || undefined,
      has_resume: hasResume.value || undefined
    }
  })
  reload()
}

function resetFilters() {
  keyword.value = ''
  status.value = ''
  hasResume.value = ''
  router.replace({ query: {} })
  reload()
}

function openEdit(row: Record<string, any>) {
  editForm.value = {
    nickname: row.nickname ?? '',
    mobile: row.mobile ?? '',
    email: row.email ?? ''
  }
  editErrors.value = {}
  editDialog.value = { open: true, row }
}

async function saveEdit() {
  const row = editDialog.value.row
  if (!row) return
  acting.value = true
  editErrors.value = {}
  try {
    const body: Record<string, any> = {}
    if (editForm.value.nickname !== row.nickname) body.nickname = editForm.value.nickname
    if (editForm.value.mobile !== row.mobile) body.mobile = editForm.value.mobile
    if (editForm.value.email !== row.email) body.email = editForm.value.email || null
    if (Object.keys(body).length > 0) {
      await adminUpdateJobSeeker(adminClient, { id: row.id, body })
    }
    ElMessage.success('资料已更新')
    editDialog.value = { open: false, row: null }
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
  const row = banDialog.value.row
  if (!row) return
  acting.value = true
  try {
    await adminSetJobSeekerStatus(adminClient, { id: row.id, body: { status: 'disabled', reason } })
    ElMessage.success(`已封禁「${row.nickname || row.mobile}」，该账号已强制下线`)
    banDialog.value.open = false
    await load()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    acting.value = false
  }
}

async function unban(row: Record<string, any>) {
  try {
    await ElMessageBox.confirm(`确认解封「${row.nickname || row.mobile}」？解封后该账号可重新登录。`, '解封账号', {
      type: 'warning'
    })
  } catch {
    return
  }
  acting.value = true
  try {
    await adminSetJobSeekerStatus(adminClient, { id: row.id, body: { status: 'active' } })
    ElMessage.success('已解封')
    await load()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    acting.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="page">
    <PageHeader title="求职者管理" description="C 端求职者账号管理：封禁即时踢下线，封禁原因全程留痕">
      <el-tag v-if="countsLoaded" type="info" effect="plain">
        当前筛选 {{ counts.total }} 人 · 正常 {{ counts.active }} · 已封禁 {{ counts.disabled }} · 有简历 {{ counts.with_resume }}
      </el-tag>
    </PageHeader>

    <div class="panel">
      <div class="filters">
        <el-input v-model="keyword" placeholder="手机号 / 昵称 / 邮箱" clearable style="width: 240px" @keyup.enter="search" />
        <el-select v-model="status" placeholder="账号状态" clearable style="width: 140px">
          <el-option label="正常" value="active" />
          <el-option label="已封禁" value="disabled" />
        </el-select>
        <el-select v-model="hasResume" placeholder="有无简历" clearable style="width: 140px">
          <el-option label="有简历" value="true" />
          <el-option label="无简历" value="false" />
        </el-select>
        <el-button type="primary" @click="search">查询</el-button>
        <el-button @click="resetFilters">重置</el-button>
      </div>

      <DataTable skeleton
        :rows="rows"
        :columns="columns"
        :loading="loading"
        :error="error"
        :total="total"
        :page="page"
        :page-size="pageSize"
        :action-width="130"
        @update:page="setPage"
        @update:page-size="setPageSize"
        @retry="load"
      >
        <template #cell-nickname="{ row }">
          <router-link :to="`/recruit/job-seekers/${row.id}`">{{ row.nickname || '未设置昵称' }}</router-link>
        </template>
        <template #cell-resume_name="{ row }">
          <router-link v-if="row.resume_id" :to="`/recruit/resumes/${row.resume_id}`">{{ row.resume_name || '未命名简历' }}</router-link>
          <span v-else class="muted">暂无简历</span>
        </template>
        <template #cell-education_level="{ row }">{{ profileLabel(EDUCATION_LEVEL, row.education_level) }}</template>
        <template #cell-work_years="{ row }">{{ row.work_years === null || row.work_years === undefined ? '—' : `${row.work_years} 年` }}</template>
        <template #cell-job_status="{ row }">{{ profileLabel(JOB_INTENT_STATUS, row.job_status) }}</template>
        <template #cell-status="{ row }"><StatusTag :value="row.status" :dict="JOB_SEEKER_STATUS" /></template>
        <template #cell-last_login_at="{ row }">{{ formatDateTime(row.last_login_at) }}</template>
        <template #cell-created_at="{ row }">{{ formatDateTime(row.created_at) }}</template>
        <template #actions="{ row }">
          <el-button link type="primary" @click="router.push(`/recruit/job-seekers/${row.id}`)">详情</el-button>
          <PermissionButton code="user.update" link type="primary" @click="openEdit(row)">编辑</PermissionButton>
          <PermissionButton
            v-if="row.status !== 'disabled'"
            code="user.status"
            link
            type="danger"
            :disabled="acting"
            @click="banDialog = { open: true, row }"
          >
            封禁
          </PermissionButton>
          <PermissionButton v-else code="user.status" link type="success" :disabled="acting" @click="unban(row)">
            解封
          </PermissionButton>
        </template>
      </DataTable>
    </div>

    <ReasonDialog
      v-model="banDialog.open"
      title="封禁账号"
      label="封禁原因"
      :min-length="2"
      :loading="acting"
      @confirm="confirmBan"
    />

    <el-dialog v-model="editDialog.open" title="编辑资料" width="480px" :close-on-click-modal="false">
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
        <el-button @click="editDialog = { open: false, row: null }">取消</el-button>
        <el-button type="primary" :loading="acting" @click="saveEdit">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.muted {
  color: var(--app-text-sub);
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
