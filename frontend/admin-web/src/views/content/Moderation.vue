<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ElMessage } from 'element-plus'
import {
  adminApproveModeration,
  adminListModerationQueue,
  adminListModerationRecords,
  adminRejectModeration
} from '@recruit/sdk'
import { adminClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import DataTable, { type TableColumn } from '@/components/DataTable.vue'
import StatusTag from '@/components/StatusTag.vue'
import PermissionButton from '@/components/PermissionButton.vue'
import { useTable } from '@/composables/useTable'
import { MODERATION_STATUS } from '@/dict/status'
import { formatDateTime, moderationPriorityLabel } from '@/utils/format'
import { errorMessage } from '@/utils/error'

const TARGET_LABEL: Record<string, string> = {
  job_post: '职位',
  company: '企业',
  article: '资讯',
  resume: '简历',
  message: '消息',
  comment: '评论'
}

const tab = ref<'queue' | 'records'>('queue')
const targetType = ref('')
const keyword = ref('')
const status = ref('')
const acting = ref(false)
const rejectDialog = ref<{ open: boolean; row: Record<string, any> | null; penalty: string; reason: string }>({
  open: false,
  row: null,
  penalty: 'none',
  reason: ''
})

const columns: TableColumn[] = [
  { prop: 'id', label: 'ID', width: 60 },
  { prop: 'target', label: '对象', minWidth: 200 },
  { prop: 'priority', label: '优先级', width: 80 },
  { prop: 'status', label: '状态', width: 100 },
  { prop: 'submitter', label: '提交人', width: 110 },
  { prop: 'reason', label: '提交原因', minWidth: 180 },
  { prop: 'created_at', label: '提交时间', width: 140 },
  { prop: 'reviewed_at', label: '审核时间', width: 140 }
]

const queue = useTable<any>(
  (query) =>
    adminListModerationQueue(adminClient, {
      query: { target_type: targetType.value || undefined, keyword: keyword.value || undefined, ...query }
    }),
  { immediate: false }
)

const records = useTable<any>(
  (query) =>
    adminListModerationRecords(adminClient, {
      query: {
        target_type: (targetType.value || undefined) as any,
        status: (status.value || undefined) as any,
        ...query
      }
    }),
  { immediate: false }
)

function search() {
  if (tab.value === 'queue') queue.reload()
  else records.reload()
}

async function approve(row: Record<string, any>) {
  acting.value = true
  try {
    await adminApproveModeration(adminClient, { target_type: row.target_type, target_id: String(row.target_id) })
    ElMessage.success('已通过')
    await (tab.value === 'queue' ? queue.load() : records.load())
  } catch (error) {
    ElMessage.error(errorMessage(error))
  } finally {
    acting.value = false
  }
}

async function confirmReject() {
  const row = rejectDialog.value.row
  if (!row) return
  const reason = rejectDialog.value.reason.trim()
  if (reason.length < 5) {
    ElMessage.warning('请填写至少 5 个字的驳回原因')
    return
  }
  acting.value = true
  try {
    await adminRejectModeration(adminClient, {
      target_type: row.target_type,
      target_id: String(row.target_id),
      body: { reason, penalty: rejectDialog.value.penalty as any }
    })
    ElMessage.success('已驳回')
    rejectDialog.value.open = false
    await (tab.value === 'queue' ? queue.load() : records.load())
  } catch (error) {
    ElMessage.error(errorMessage(error))
  } finally {
    acting.value = false
  }
}

onMounted(() => queue.load())
</script>

<template>
  <div class="page">
    <PageHeader title="内容审核" description="职位、企业、资讯等内容的机器与人工审核队列" />

    <div class="panel">
      <el-tabs v-model="tab" @tab-change="search">
        <el-tab-pane label="待审队列" name="queue" />
        <el-tab-pane label="审核记录" name="records" />
      </el-tabs>

      <div class="filters">
        <el-select v-model="targetType" placeholder="对象类型" clearable style="width: 140px">
          <el-option v-for="(label, value) in TARGET_LABEL" :key="value" :label="label" :value="value" />
        </el-select>
        <el-input v-if="tab === 'queue'" v-model="keyword" placeholder="关键词" clearable style="width: 200px" @keyup.enter="search" />
        <el-select v-if="tab === 'records'" v-model="status" placeholder="审核结果" clearable style="width: 140px">
          <el-option v-for="(meta, value) in MODERATION_STATUS" :key="value" :label="meta.label" :value="value" />
        </el-select>
        <el-button type="primary" @click="search">查询</el-button>
      </div>

      <DataTable skeleton
        v-if="tab === 'queue'"
        :rows="queue.rows.value"
        :columns="columns"
        :loading="queue.loading.value"
        :error="queue.error.value"
        :total="queue.total.value"
        :page="queue.page.value"
        :page-size="queue.pageSize.value"
        @update:page="queue.setPage"
        @update:page-size="queue.setPageSize"
        @retry="queue.load"
      >
        <template #cell-target="{ row }">
          {{ TARGET_LABEL[row.target_type] || row.target_type }} #{{ row.target_id }}
          <span class="muted">{{ row.target_title || '' }}</span>
        </template>
        <template #cell-status="{ row }"><StatusTag :value="row.status" :dict="MODERATION_STATUS" /></template>
        <template #cell-priority="{ row }">{{ moderationPriorityLabel(row.priority) }}</template>
        <template #cell-submitter="{ row }">{{ row.submitter?.nickname || row.submitter?.name || '系统' }}</template>
        <template #cell-created_at="{ row }">{{ formatDateTime(row.created_at) }}</template>
        <template #cell-reviewed_at="{ row }">{{ formatDateTime(row.reviewed_at) }}</template>
        <template #actions="{ row }">
          <PermissionButton code="moderation.approve" link type="success" :disabled="acting" @click="approve(row)">通过</PermissionButton>
          <PermissionButton
            code="moderation.reject"
            link
            type="danger"
            :disabled="acting"
            @click="rejectDialog = { open: true, row, penalty: 'none', reason: '' }"
          >
            驳回
          </PermissionButton>
        </template>
      </DataTable>

      <DataTable skeleton
        v-else
        :rows="records.rows.value"
        :columns="columns"
        :loading="records.loading.value"
        :error="records.error.value"
        :total="records.total.value"
        :page="records.page.value"
        :page-size="records.pageSize.value"
        @update:page="records.setPage"
        @update:page-size="records.setPageSize"
        @retry="records.load"
      >
        <template #cell-target="{ row }">
          {{ TARGET_LABEL[row.target_type] || row.target_type }} #{{ row.target_id }}
        </template>
        <template #cell-status="{ row }"><StatusTag :value="row.status" :dict="MODERATION_STATUS" /></template>
        <template #cell-priority="{ row }">{{ moderationPriorityLabel(row.priority) }}</template>
        <template #cell-submitter="{ row }">{{ row.submitter?.nickname || '系统' }}</template>
        <template #cell-created_at="{ row }">{{ formatDateTime(row.created_at) }}</template>
        <template #cell-reviewed_at="{ row }">{{ formatDateTime(row.reviewed_at) }}</template>
      </DataTable>
    </div>

    <el-dialog v-model="rejectDialog.open" title="驳回内容" width="480px">
      <el-form label-position="top">
        <el-form-item label="处罚方式">
          <el-select v-model="rejectDialog.penalty" style="width: 100%">
            <el-option label="仅驳回" value="none" />
            <el-option label="警告" value="warning" />
            <el-option label="下架职位" value="offline_job" />
            <el-option label="停用企业" value="disable_company" />
            <el-option label="封禁用户" value="ban_user" />
          </el-select>
        </el-form-item>
        <el-form-item label="驳回原因" required>
          <el-input v-model="rejectDialog.reason" type="textarea" :rows="4" maxlength="200" show-word-limit />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="rejectDialog.open = false">取消</el-button>
        <el-button type="danger" :loading="acting" @click="confirmReject">确认驳回</el-button>
      </template>
    </el-dialog>
  </div>
</template>
