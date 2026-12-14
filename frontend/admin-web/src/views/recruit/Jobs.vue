<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  adminApproveJobPost,
  adminBatchReviewJobPosts,
  adminDeleteJobPost,
  adminListJobPosts,
  adminOfflineJobPost,
  adminRejectJobPost
} from '@recruit/sdk'
import { adminClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import DataTable, { type TableColumn } from '@/components/DataTable.vue'
import StatusTag from '@/components/StatusTag.vue'
import PermissionButton from '@/components/PermissionButton.vue'
import ReasonDialog from '@/components/ReasonDialog.vue'
import { useTable } from '@/composables/useTable'
import { JOB_POST_STATUS } from '@/dict/status'
import { formatDateTime, formatSalary } from '@/utils/format'
import { errorMessage, errorTraceId } from '@/utils/error'
import { downloadCsv } from '@/utils/download'

const route = useRoute()
const router = useRouter()

const keyword = ref(typeof route.query.keyword === 'string' ? route.query.keyword : '')
const status = ref(typeof route.query.status === 'string' ? route.query.status : '')
const companyId = ref<number | undefined>(
  typeof route.query.company_id === 'string' ? Number(route.query.company_id) : undefined
)
const selection = ref<Record<string, any>[]>([])
const acting = ref(false)

const columns: TableColumn[] = [
  { prop: 'title', label: '职位名称', minWidth: 200 },
  { prop: 'company', label: '企业', minWidth: 140 },
  { prop: 'city', label: '城市', width: 90 },
  { prop: 'salary', label: '薪资', width: 110 },
  { prop: 'status', label: '状态', width: 100 },
  { prop: 'counts', label: '浏览/投递', width: 90 },
  { prop: 'published_at', label: '发布时间', width: 120 }
]

const { rows, total, page, pageSize, loading, error, load, reload, setPage, setPageSize } = useTable<any>(
  (query) =>
    adminListJobPosts(adminClient, {
      query: {
        keyword: keyword.value || undefined,
        status: (status.value || undefined) as any,
        company_id: companyId.value || undefined,
        with_total: 1,
        ...query
      }
    }),
  { immediate: false }
)

const statusOptions = Object.entries(JOB_POST_STATUS).map(([value, meta]) => ({ value, label: meta.label }))

const reasonDialog = ref<{ open: boolean; mode: 'reject' | 'offline'; row: Record<string, any> | null }>({
  open: false,
  mode: 'reject',
  row: null
})

const batchResult = ref<{ succeeded: number; failed: number; details: { label: string; ok: boolean; msg?: string }[] } | null>(null)

const selectedIds = computed(() => selection.value.map((row) => Number(row.id)))

function search() {
  router.replace({ query: { ...route.query, keyword: keyword.value || undefined, status: status.value || undefined } })
  reload()
}

function resetFilters() {
  keyword.value = ''
  status.value = ''
  companyId.value = undefined
  router.replace({ query: {} })
  reload()
}

async function approve(row: Record<string, any>) {
  acting.value = true
  try {
    await adminApproveJobPost(adminClient, { id: row.id, body: {} })
    ElMessage.success(`职位「${row.title}」审核通过`)
    await load()
  } catch (err) {
    ElMessage.error(`${errorMessage(err)}${errorTraceId(err) ? `（trace_id: ${errorTraceId(err)}）` : ''}`)
  } finally {
    acting.value = false
  }
}

function openReason(row: Record<string, any>, mode: 'reject' | 'offline') {
  reasonDialog.value = { open: true, mode, row }
}

async function confirmReason(reason: string) {
  const row = reasonDialog.value.row
  if (!row) return
  acting.value = true
  try {
    if (reasonDialog.value.mode === 'reject') {
      await adminRejectJobPost(adminClient, { id: row.id, body: { remark: reason } })
      ElMessage.success('已驳回该职位')
    } else {
      await adminOfflineJobPost(adminClient, { id: row.id, body: { reason } })
      ElMessage.success('已强制下架该职位')
    }
    reasonDialog.value.open = false
    await load()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    acting.value = false
  }
}

async function remove(row: Record<string, any>) {
  try {
    await ElMessageBox.confirm(`确认删除职位「${row.title}」？删除后不可恢复。`, '删除确认', { type: 'warning' })
  } catch {
    return
  }
  acting.value = true
  try {
    await adminDeleteJobPost(adminClient, { id: row.id })
    ElMessage.success('已删除')
    await load()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    acting.value = false
  }
}

async function batch(action: 'approve' | 'reject') {
  if (!selectedIds.value.length) {
    ElMessage.warning('请先选择职位')
    return
  }
  let remark = ''
  if (action === 'reject') {
    try {
      const result = await ElMessageBox.prompt('请输入批量驳回原因（不少于 5 个字）', '批量驳回', {
        inputValidator: (value) => (value && value.trim().length >= 5) || '原因至少 5 个字'
      })
      remark = result.value
    } catch {
      return
    }
  }
  acting.value = true
  try {
    const result = await adminBatchReviewJobPosts(adminClient, {
      body: { action, job_ids: selectedIds.value, remark: remark || undefined }
    })
    batchResult.value = {
      succeeded: result.succeeded,
      failed: result.failed,
      details: result.results.map((item) => ({ label: `职位 #${item.job_id}`, ok: item.ok, msg: item.msg }))
    }
    await load()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    acting.value = false
  }
}

function exportCurrent() {
  downloadCsv(
    `职位列表-${new Date().toISOString().slice(0, 10)}.csv`,
    rows.value.map((row) => ({
      ID: row.id,
      职位: row.title,
      企业: row.company?.name ?? '',
      城市: row.city?.name ?? '',
      薪资: formatSalary(row.salary),
      状态: JOB_POST_STATUS[row.status]?.label ?? row.status,
      发布时间: formatDateTime(row.published_at)
    }))
  )
}

onMounted(load)
</script>

<template>
  <div class="page">
    <PageHeader title="职位管理" description="审核、下架与批量处理企业发布的职位">
      <el-button @click="exportCurrent">导出当前页</el-button>
    </PageHeader>

    <div class="panel">
      <div class="filters">
        <el-input v-model="keyword" placeholder="职位 / 企业关键词" clearable style="width: 220px" @keyup.enter="search" />
        <el-select v-model="status" placeholder="状态" clearable style="width: 150px">
          <el-option v-for="item in statusOptions" :key="item.value" :label="item.label" :value="item.value" />
        </el-select>
        <el-input-number v-model="companyId" :min="1" :controls="false" placeholder="企业 ID" style="width: 130px" />
        <el-button type="primary" @click="search">查询</el-button>
        <el-button @click="resetFilters">重置</el-button>
      </div>

      <div class="filters">
        <PermissionButton code="job_post.approve" type="success" plain :disabled="!selectedIds.length || acting" @click="batch('approve')">
          批量通过（{{ selectedIds.length }}）
        </PermissionButton>
        <PermissionButton code="job_post.reject" type="danger" plain :disabled="!selectedIds.length || acting" @click="batch('reject')">
          批量驳回
        </PermissionButton>
      </div>

      <DataTable skeleton
        :rows="rows"
        :columns="columns"
        :loading="loading"
        :error="error"
        :total="total"
        :page="page"
        :page-size="pageSize"
        selectable
        :action-width="240"
        @update:page="setPage"
        @update:page-size="setPageSize"
        @retry="load"
        @selection="(value) => (selection = value)"
      >
        <template #cell-title="{ row }">
          <router-link :to="`/recruit/jobs/${row.id}`">{{ row.title }}</router-link>
          <el-tag v-if="row.is_top" size="small" type="danger" effect="plain" class="ml">置顶</el-tag>
        </template>
        <template #cell-company="{ row }">{{ row.company?.name ?? '—' }}</template>
        <template #cell-city="{ row }">{{ row.city?.name ?? '—' }}</template>
        <template #cell-salary="{ row }">{{ formatSalary(row.salary) }}</template>
        <template #cell-status="{ row }"><StatusTag :value="row.status" :dict="JOB_POST_STATUS" /></template>
        <template #cell-counts="{ row }">{{ row.view_count ?? 0 }} / {{ row.application_count ?? 0 }}</template>
        <template #cell-published_at="{ row }">{{ formatDateTime(row.published_at) }}</template>
        <template #actions="{ row }">
          <el-button link type="primary" @click="router.push(`/recruit/jobs/${row.id}`)">详情</el-button>
          <PermissionButton code="job_post.approve" link type="success" :disabled="acting" @click="approve(row)">通过</PermissionButton>
          <PermissionButton code="job_post.reject" link type="warning" :disabled="acting" @click="openReason(row, 'reject')">驳回</PermissionButton>
          <PermissionButton code="job_post.offline" link type="danger" :disabled="acting" @click="openReason(row, 'offline')">下架</PermissionButton>
          <PermissionButton code="job_post.delete" link type="danger" :disabled="acting" @click="remove(row)">删除</PermissionButton>
        </template>
      </DataTable>
    </div>

    <ReasonDialog
      v-model="reasonDialog.open"
      :title="reasonDialog.mode === 'reject' ? '驳回职位' : '强制下架职位'"
      :label="reasonDialog.mode === 'reject' ? '驳回原因' : '下架原因'"
      :loading="acting"
      @confirm="confirmReason"
    />

    <el-dialog :model-value="Boolean(batchResult)" title="批量审核结果" width="480px" @update:model-value="batchResult = null">
      <template v-if="batchResult">
        <p>成功 {{ batchResult.succeeded }} 条，失败 {{ batchResult.failed }} 条</p>
        <el-table :data="batchResult.details.filter((item) => !item.ok)" size="small" border>
          <el-table-column prop="label" label="对象" width="140" />
          <el-table-column prop="msg" label="失败原因" />
        </el-table>
      </template>
      <template #footer>
        <el-button type="primary" @click="batchResult = null">知道了</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.ml {
  margin-left: 6px;
}
</style>
