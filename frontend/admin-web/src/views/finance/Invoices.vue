<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { adminIssueInvoice, adminListInvoices, adminRejectInvoice } from '@recruit/sdk'
import { adminClient } from '@/api/client'
import { API_BASE_URL } from '@/config'
import PageHeader from '@/components/PageHeader.vue'
import DataTable, { type TableColumn } from '@/components/DataTable.vue'
import StatusTag from '@/components/StatusTag.vue'
import PermissionButton from '@/components/PermissionButton.vue'
import { useTable } from '@/composables/useTable'
import { INVOICE_STATUS } from '@/dict/status'
import { formatDateTime, formatMoney, orderTypeLabel } from '@/utils/format'
import { errorMessage } from '@/utils/error'

const status = ref('')

const columns: TableColumn[] = [
  { prop: 'id', label: 'ID', width: 70 },
  { prop: 'company_name', label: '企业', minWidth: 160 },
  { prop: 'title', label: '发票抬头', minWidth: 160 },
  { prop: 'type', label: '类型', width: 100 },
  { prop: 'amount_cent', label: '金额', width: 130 },
  { prop: 'status', label: '状态', width: 100 },
  { prop: 'invoice_no', label: '发票号', minWidth: 140 },
  { prop: 'created_at', label: '申请时间', width: 140 }
]

const { rows, total, page, pageSize, loading, error, load, reload, setPage, setPageSize } = useTable<any>(
  (query) => adminListInvoices(adminClient, { query: { status: (status.value || undefined) as any, ...query } }),
  { immediate: false }
)

const issueDialog = reactive({ open: false, saving: false, row: null as Record<string, any> | null, invoice_no: '', file_url: '' })
const rejectDialog = reactive({ open: false, saving: false, row: null as Record<string, any> | null, reason: '' })

function openIssue(row: Record<string, any>) {
  Object.assign(issueDialog, { open: true, row, invoice_no: '', file_url: '' })
}

async function submitIssue() {
  if (!issueDialog.row) return
  if (!issueDialog.invoice_no.trim()) {
    ElMessage.warning('请填写发票号')
    return
  }
  issueDialog.saving = true
  try {
    const fileUrl = issueDialog.file_url.trim()
    await adminIssueInvoice(adminClient, {
      id: issueDialog.row.id,
      body: { invoice_no: issueDialog.invoice_no.trim(), ...(fileUrl ? { file_url: fileUrl } : {}) }
    })
    ElMessage.success('开票完成')
    issueDialog.open = false
    await load()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    issueDialog.saving = false
  }
}

function fileHref(url: string): string {
  if (!url) return ''
  return url.startsWith('/') ? `${API_BASE_URL}${url}` : url
}

function openReject(row: Record<string, any>) {
  Object.assign(rejectDialog, { open: true, row, reason: '' })
}

async function submitReject() {
  if (!rejectDialog.row) return
  if (rejectDialog.reason.trim().length < 5) {
    ElMessage.warning('请填写至少 5 个字的驳回原因')
    return
  }
  rejectDialog.saving = true
  try {
    await adminRejectInvoice(adminClient, { id: rejectDialog.row.id, body: { reason: rejectDialog.reason.trim() } })
    ElMessage.success('已驳回')
    rejectDialog.open = false
    await load()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    rejectDialog.saving = false
  }
}

onMounted(load)
</script>

<template>
  <div class="page">
    <PageHeader title="发票管理" description="企业开票申请审核与发票回填" />
    <div class="panel">
      <div class="filters">
        <el-select v-model="status" placeholder="状态" clearable style="width: 140px">
          <el-option v-for="(meta, value) in INVOICE_STATUS" :key="value" :label="meta.label" :value="value" />
        </el-select>
        <el-button type="primary" @click="reload">查询</el-button>
      </div>

      <DataTable skeleton
        :rows="rows"
        :columns="columns"
        :loading="loading"
        :error="error"
        :total="total"
        :page="page"
        :page-size="pageSize"
        @update:page="setPage"
        @update:page-size="setPageSize"
        @retry="load"
      >
        <template #cell-amount_cent="{ row }">{{ formatMoney(row.amount_cent) }}</template>
        <template #cell-status="{ row }"><StatusTag :value="row.status" :dict="INVOICE_STATUS" /></template>
        <template #cell-type="{ row }">{{ orderTypeLabel(row.type) }}</template>
        <template #cell-created_at="{ row }">{{ formatDateTime(row.created_at) }}</template>
        <template #actions="{ row }">
          <PermissionButton v-if="row.status === 'pending'" code="invoice.issue" link type="success" @click="openIssue(row)">开票</PermissionButton>
          <PermissionButton v-if="row.status === 'pending'" code="invoice.reject" link type="danger" @click="openReject(row)">驳回</PermissionButton>
          <el-link v-if="row.file_url" :href="fileHref(row.file_url)" target="_blank" type="primary">发票文件</el-link>
        </template>
      </DataTable>
    </div>

    <el-dialog v-model="issueDialog.open" title="开具发票" width="480px">
      <el-descriptions :column="1" border size="small" class="mb">
        <el-descriptions-item label="企业">{{ issueDialog.row?.company_name || '—' }}</el-descriptions-item>
        <el-descriptions-item label="抬头">{{ issueDialog.row?.title }}</el-descriptions-item>
        <el-descriptions-item label="金额">{{ formatMoney(issueDialog.row?.amount_cent) }}</el-descriptions-item>
      </el-descriptions>
      <el-form label-width="92px">
        <el-form-item label="发票号" required><el-input v-model="issueDialog.invoice_no" /></el-form-item>
        <el-form-item label="文件地址">
          <el-input v-model="issueDialog.file_url" placeholder="留空则由系统生成 PDF 开票凭证" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="issueDialog.open = false">取消</el-button>
        <el-button type="primary" :loading="issueDialog.saving" @click="submitIssue">确认开票</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="rejectDialog.open" title="驳回开票申请" width="440px">
      <el-input v-model="rejectDialog.reason" type="textarea" :rows="4" maxlength="200" show-word-limit placeholder="请填写驳回原因（不少于 5 个字）" />
      <template #footer>
        <el-button @click="rejectDialog.open = false">取消</el-button>
        <el-button type="danger" :loading="rejectDialog.saving" @click="submitReject">确认驳回</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.mb {
  margin-bottom: 12px;
}
</style>
