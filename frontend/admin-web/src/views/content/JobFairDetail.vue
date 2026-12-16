<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { adminGetJobFair, adminListJobFairSignups } from '@recruit/sdk'
import { adminClient, downloadAdminCsv } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import DataTable, { type TableColumn } from '@/components/DataTable.vue'
import StatusTag from '@/components/StatusTag.vue'
import TraceId from '@/components/TraceId.vue'
import PermissionButton from '@/components/PermissionButton.vue'
import { useTable } from '@/composables/useTable'
import { JOB_FAIR_STATUS } from '@/dict/status'
import { formatDateTime } from '@/utils/format'
import { errorMessage, errorTraceId } from '@/utils/error'

const SIGNUP_STATUS: Record<string, { label: string; tone: 'success' | 'warning' | 'danger' | 'info' | 'primary' }> = {
  pending: { label: '待确认', tone: 'warning' },
  confirmed: { label: '已确认', tone: 'success' },
  checked_in: { label: '已签到', tone: 'success' },
  cancelled: { label: '已取消', tone: 'info' },
  rejected: { label: '已驳回', tone: 'danger' }
}

const route = useRoute()
const router = useRouter()
const id = Number(route.params.id)
const detail = ref<any>(null)
const loading = ref(false)
const exporting = ref(false)
const errorText = ref('')
const trace = ref('')

const FAIR_TYPE_LABEL: Record<string, string> = { online: '线上', offline: '线下', hybrid: '线上线下' }

const columns: TableColumn[] = [
  { prop: 'id', label: 'ID', width: 70 },
  { prop: 'name', label: '姓名', minWidth: 120 },
  { prop: 'phone', label: '手机号', width: 140 },
  { prop: 'status', label: '状态', width: 110 },
  { prop: 'source', label: '来源', width: 100 },
  { prop: 'created_at', label: '报名时间', width: 160 }
]

const { rows, total, page, pageSize, loading: listLoading, error: listError, load: loadList, setPage, setPageSize } = useTable<any>(
  (query) => adminListJobFairSignups(adminClient, { id, query: { ...query } }),
  { immediate: false }
)

async function loadDetail() {
  loading.value = true
  try {
    detail.value = await adminGetJobFair(adminClient, { id })
    if (detail.value?.type) {
      detail.value.type = FAIR_TYPE_LABEL[detail.value.type] || detail.value.type
    }
  } catch (error) {
    errorText.value = errorMessage(error)
    trace.value = errorTraceId(error)
  } finally {
    loading.value = false
  }
}

async function exportCsv() {
  exporting.value = true
  try {
    await downloadAdminCsv(`/admin/v1/job-fairs/${id}/signups/export`, `job-fair-${id}-signups.csv`)
    ElMessage.success('报名名单已导出')
  } catch (error) {
    ElMessage.error(errorMessage(error))
  } finally {
    exporting.value = false
  }
}

onMounted(async () => {
  await loadDetail()
  await loadList()
})
</script>

<template>
  <div class="page" v-loading="loading">
    <PageHeader :title="detail?.title || '招聘会详情'" :description="detail ? `招聘会 ID ${id}` : ''">
      <el-button @click="router.back()">返回</el-button>
      <PermissionButton code="job_fair.export" :loading="exporting" @click="exportCsv">导出报名 CSV</PermissionButton>
    </PageHeader>

    <el-alert v-if="errorText" type="error" show-icon :closable="false" :title="errorText">
      <template #default><TraceId :value="trace" /></template>
    </el-alert>

    <div v-if="detail" class="panel">
      <dl class="detail-grid">
        <div class="detail-item"><dt>状态</dt><dd><StatusTag :value="detail.status" :dict="JOB_FAIR_STATUS" /></dd></div>
        <div class="detail-item"><dt>形式</dt><dd>{{ detail.type }}</dd></div>
        <div class="detail-item"><dt>城市 / 场地</dt><dd>{{ detail.city || '—' }} {{ detail.venue || '' }}</dd></div>
        <div class="detail-item"><dt>开始时间</dt><dd>{{ formatDateTime(detail.start_at) }}</dd></div>
        <div class="detail-item"><dt>结束时间</dt><dd>{{ formatDateTime(detail.end_at) }}</dd></div>
        <div class="detail-item"><dt>报名截止</dt><dd>{{ formatDateTime(detail.signup_deadline) }}</dd></div>
        <div class="detail-item"><dt>报名人数 / 上限</dt><dd>{{ detail.signup_count ?? 0 }} / {{ detail.capacity ?? '不限' }}</dd></div>
        <div class="detail-item"><dt>企业 / 职位</dt><dd>{{ detail.company_count ?? 0 }} / {{ detail.job_count ?? 0 }}</dd></div>
      </dl>
      <h3 class="mt">活动介绍</h3>
      <pre class="text">{{ detail.description || '—' }}</pre>
    </div>

    <div class="panel mt">
      <h3>报名名单</h3>
      <DataTable skeleton
        :rows="rows"
        :columns="columns"
        :loading="listLoading"
        :error="listError"
        :total="total"
        :page="page"
        :page-size="pageSize"
        @update:page="setPage"
        @update:page-size="setPageSize"
        @retry="loadList"
      >
        <template #cell-status="{ row }"><StatusTag :value="row.status" :dict="SIGNUP_STATUS as any" /></template>
        <template #cell-source="{ row }">{{ row.source === 'admin' ? '后台导入' : '用户报名' }}</template>
        <template #cell-created_at="{ row }">{{ formatDateTime(row.created_at) }}</template>
      </DataTable>
    </div>
  </div>
</template>

<style scoped>
.mt {
  margin-top: 12px;
}

h3 {
  margin: 0 0 10px;
  font-size: 15px;
}

.text {
  white-space: pre-wrap;
  font-family: inherit;
  color: var(--app-text-sub);
  margin: 0;
}
</style>
