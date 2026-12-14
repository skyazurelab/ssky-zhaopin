<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { adminListFeedback, adminReplyFeedback } from '@recruit/sdk'
import { adminClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import DataTable, { type TableColumn } from '@/components/DataTable.vue'
import StatusTag from '@/components/StatusTag.vue'
import PermissionButton from '@/components/PermissionButton.vue'
import { useTable } from '@/composables/useTable'
import { FEEDBACK_STATUS } from '@/dict/status'
import { formatDateTime, truncate } from '@/utils/format'
import { errorMessage } from '@/utils/error'

const route = useRoute()
const router = useRouter()

const TYPE_LABEL: Record<string, string> = { suggestion: '功能建议', bug: '问题反馈', experience: '体验问题', other: '其他' }

const keyword = ref(typeof route.query.keyword === 'string' ? route.query.keyword : '')
const status = ref(typeof route.query.status === 'string' ? route.query.status : '')
const type = ref(typeof route.query.type === 'string' ? route.query.type : '')
const sla = ref(false)

const columns: TableColumn[] = [
  { prop: 'id', label: 'ID', width: 70 },
  { prop: 'type', label: '类型', width: 110 },
  { prop: 'content', label: '内容', minWidth: 220 },
  { prop: 'user', label: '用户', width: 120 },
  { prop: 'contact', label: '联系方式', width: 130 },
  { prop: 'status', label: '状态', width: 100 },
  { prop: 'sla', label: 'SLA', width: 90 },
  { prop: 'created_at', label: '提交时间', width: 140 }
]

const { rows, total, page, pageSize, loading, error, load, reload, setPage, setPageSize } = useTable<any>(
  (query) =>
    adminListFeedback(adminClient, {
      query: {
        keyword: keyword.value || undefined,
        status: (status.value || undefined) as any,
        type: (type.value || undefined) as any,
        sla_breached: sla.value || undefined,
        ...query
      }
    }),
  { immediate: false }
)

const replyDialog = reactive({ open: false, saving: false, row: null as Record<string, any> | null, reply: '', status: 'resolved' })

function openReply(row: Record<string, any>) {
  Object.assign(replyDialog, { open: true, row, reply: '', status: 'resolved' })
}

async function submitReply() {
  if (!replyDialog.row) return
  if (replyDialog.reply.trim().length < 2) {
    ElMessage.warning('请填写回复内容')
    return
  }
  replyDialog.saving = true
  try {
    await adminReplyFeedback(adminClient, {
      id: replyDialog.row.id,
      body: { reply: replyDialog.reply.trim(), status: replyDialog.status as any }
    })
    ElMessage.success('回复已发送')
    replyDialog.open = false
    await load()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    replyDialog.saving = false
  }
}

function search() {
  router.replace({
    query: { keyword: keyword.value || undefined, status: status.value || undefined, type: type.value || undefined }
  })
  reload()
}

onMounted(load)
</script>

<template>
  <div class="page">
    <PageHeader title="意见反馈" description="用户反馈处理与回复，SLA 超时需要优先处理" />
    <div class="panel">
      <div class="filters">
        <el-input v-model="keyword" placeholder="内容关键词" clearable style="width: 200px" @keyup.enter="search" />
        <el-select v-model="type" placeholder="类型" clearable style="width: 130px">
          <el-option v-for="(label, value) in TYPE_LABEL" :key="value" :label="label" :value="value" />
        </el-select>
        <el-select v-model="status" placeholder="状态" clearable style="width: 130px">
          <el-option v-for="(meta, value) in FEEDBACK_STATUS" :key="value" :label="meta.label" :value="value" />
        </el-select>
        <el-checkbox v-model="sla">仅看超时</el-checkbox>
        <el-button type="primary" @click="search">查询</el-button>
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
        <template #cell-type="{ row }">{{ TYPE_LABEL[row.type] || row.type }}</template>
        <template #cell-content="{ row }">
          <router-link :to="`/service/feedback/${row.id}`">{{ truncate(row.content, 60) }}</router-link>
        </template>
        <template #cell-user="{ row }">{{ row.user?.nickname || '匿名' }}</template>
        <template #cell-status="{ row }"><StatusTag :value="row.status" :dict="FEEDBACK_STATUS" /></template>
        <template #cell-sla="{ row }">
          <el-tag v-if="row.sla_breached" type="danger" size="small">超时</el-tag>
          <span v-else class="muted">正常</span>
        </template>
        <template #cell-created_at="{ row }">{{ formatDateTime(row.created_at) }}</template>
        <template #actions="{ row }">
          <el-button link type="primary" @click="router.push(`/service/feedback/${row.id}`)">详情</el-button>
          <PermissionButton code="feedback.reply" link type="success" @click="openReply(row)">回复</PermissionButton>
        </template>
      </DataTable>
    </div>

    <el-dialog v-model="replyDialog.open" title="回复反馈" width="520px">
      <div class="quote">{{ replyDialog.row?.content }}</div>
      <el-form label-width="80px">
        <el-form-item label="处理状态">
          <el-select v-model="replyDialog.status" style="width: 180px">
            <el-option v-for="(meta, value) in FEEDBACK_STATUS" :key="value" :label="meta.label" :value="value" />
          </el-select>
        </el-form-item>
        <el-form-item label="回复内容" required>
          <el-input v-model="replyDialog.reply" type="textarea" :rows="4" maxlength="500" show-word-limit />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="replyDialog.open = false">取消</el-button>
        <el-button type="primary" :loading="replyDialog.saving" @click="submitReply">发送回复</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.quote {
  background: var(--app-bg-deep);
  border: 1px solid var(--app-border);
  border-radius: 6px;
  padding: 10px 12px;
  margin-bottom: 12px;
  color: var(--app-text-sub);
  white-space: pre-wrap;
  max-height: 160px;
  overflow: auto;
}
</style>
