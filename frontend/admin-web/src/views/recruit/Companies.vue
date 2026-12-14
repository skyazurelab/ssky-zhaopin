<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { adminApproveCompany, adminBatchReviewCompanies, adminListCompanies, adminRejectCompany } from '@recruit/sdk'
import { adminClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import DataTable, { type TableColumn } from '@/components/DataTable.vue'
import StatusTag from '@/components/StatusTag.vue'
import PermissionButton from '@/components/PermissionButton.vue'
import ReasonDialog from '@/components/ReasonDialog.vue'
import { useTable } from '@/composables/useTable'
import { COMPANY_STATUS } from '@/dict/status'
import { formatDateTime } from '@/utils/format'
import { errorMessage } from '@/utils/error'

const route = useRoute()
const router = useRouter()

const keyword = ref(typeof route.query.keyword === 'string' ? route.query.keyword : '')
const status = ref(typeof route.query.status === 'string' ? route.query.status : '')
const selection = ref<Record<string, any>[]>([])
const acting = ref(false)
const stats = ref<{ total?: number; active?: number; pending_review?: number }>({})
const statsLoaded = ref(false)
const reasonDialog = ref<{ open: boolean; mode: 'reject'; row: Record<string, any> | null }>({ open: false, mode: 'reject', row: null })
const batchResult = ref<{ succeeded: number; failed: number; details: { label: string; ok: boolean; msg?: string }[] } | null>(null)

const columns: TableColumn[] = [
  { prop: 'id', label: 'ID', width: 80 },
  { prop: 'name', label: '企业名称', minWidth: 200 },
  { prop: 'industry', label: '行业', width: 110 },
  { prop: 'scale', label: '规模', width: 100 },
  { prop: 'city', label: '城市', width: 90 },
  { prop: 'job_count', label: '在招职位', width: 100 },
  { prop: 'status', label: '状态', width: 100 },
  { prop: 'created_at', label: '入驻时间', width: 140 }
]

const { rows, total, page, pageSize, loading, error, load, reload, setPage, setPageSize } = useTable<any>(
  async (query) => {
    const result = await adminListCompanies(adminClient, {
      query: { keyword: keyword.value || undefined, status: (status.value || undefined) as any, with_total: 1, ...query }
    })
    if (result.stats && !statsLoaded.value) {
      stats.value = result.stats
      statsLoaded.value = true
    }
    return result
  },
  { immediate: false }
)

const statusOptions = Object.entries(COMPANY_STATUS).map(([value, meta]) => ({ value, label: meta.label }))
const selectedIds = computed(() => selection.value.map((row) => Number(row.id)))

function search() {
  router.replace({ query: { keyword: keyword.value || undefined, status: status.value || undefined } })
  reload()
}

function resetFilters() {
  keyword.value = ''
  status.value = ''
  router.replace({ query: {} })
  reload()
}

async function approve(row: Record<string, any>) {
  acting.value = true
  try {
    await adminApproveCompany(adminClient, { id: row.id, body: {} })
    ElMessage.success(`企业「${row.name}」审核通过`)
    await load()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    acting.value = false
  }
}

async function confirmReason(reason: string) {
  const row = reasonDialog.value.row
  if (!row) return
  acting.value = true
  try {
    await adminRejectCompany(adminClient, { id: row.id, body: { remark: reason } })
    ElMessage.success('已驳回该企业')
    reasonDialog.value.open = false
    await load()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    acting.value = false
  }
}

async function batch(action: 'approve' | 'reject') {
  if (!selectedIds.value.length) {
    ElMessage.warning('请先选择企业')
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
    const result = await adminBatchReviewCompanies(adminClient, {
      body: { action, company_ids: selectedIds.value, remark: remark || undefined }
    })
    batchResult.value = {
      succeeded: result.succeeded,
      failed: result.failed,
      details: result.results.map((item) => ({ label: `企业 #${item.id}`, ok: item.ok, msg: item.msg }))
    }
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
    <PageHeader title="企业管理" description="企业入驻审核、停用与批量处理">
      <el-tag v-if="statsLoaded" type="info" effect="plain">
        共 {{ stats.total ?? 0 }} 家 · 正常 {{ stats.active ?? 0 }} · 待审 {{ stats.pending_review ?? 0 }}
      </el-tag>
    </PageHeader>

    <div class="panel">
      <div class="filters">
        <el-input v-model="keyword" placeholder="企业名称关键词" clearable style="width: 220px" @keyup.enter="search" />
        <el-select v-model="status" placeholder="状态" clearable style="width: 150px">
          <el-option v-for="item in statusOptions" :key="item.value" :label="item.label" :value="item.value" />
        </el-select>
        <el-button type="primary" @click="search">查询</el-button>
        <el-button @click="resetFilters">重置</el-button>
      </div>

      <div class="filters">
        <PermissionButton code="company.approve" type="success" plain :disabled="!selectedIds.length || acting" @click="batch('approve')">
          批量通过（{{ selectedIds.length }}）
        </PermissionButton>
        <PermissionButton code="company.reject" type="danger" plain :disabled="!selectedIds.length || acting" @click="batch('reject')">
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
        :action-width="170"
        selectable
        @update:page="setPage"
        @update:page-size="setPageSize"
        @retry="load"
        @selection="(value) => (selection = value)"
      >
        <template #cell-name="{ row }">
          <router-link :to="`/recruit/companies/${row.id}`">{{ row.name }}</router-link>
          <el-tag v-if="row.verified" size="small" type="success" effect="plain" class="ml">已认证</el-tag>
        </template>
        <template #cell-industry="{ row }">{{ row.industry?.name ?? '—' }}</template>
        <template #cell-scale="{ row }">{{ row.scale ?? '—' }}</template>
        <template #cell-city="{ row }">{{ row.city?.name ?? '—' }}</template>
        <template #cell-status="{ row }"><StatusTag :value="row.status" :dict="COMPANY_STATUS" /></template>
        <template #cell-created_at="{ row }">{{ formatDateTime(row.created_at) }}</template>
        <template #actions="{ row }">
          <el-button link type="primary" @click="router.push(`/recruit/companies/${row.id}`)">详情</el-button>
          <PermissionButton code="company.approve" link type="success" :disabled="acting" @click="approve(row)">通过</PermissionButton>
          <PermissionButton code="company.reject" link type="warning" :disabled="acting" @click="reasonDialog = { open: true, mode: 'reject', row }">驳回</PermissionButton>
        </template>
      </DataTable>
    </div>

    <ReasonDialog v-model="reasonDialog.open" title="驳回企业" label="驳回原因" :loading="acting" @confirm="confirmReason" />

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
