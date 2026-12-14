<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { adminHandleComplaint, adminListComplaints } from '@recruit/sdk'
import { adminClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import DataTable, { type TableColumn } from '@/components/DataTable.vue'
import StatusTag from '@/components/StatusTag.vue'
import PermissionButton from '@/components/PermissionButton.vue'
import { useTable } from '@/composables/useTable'
import { COMPLAINT_STATUS } from '@/dict/status'
import { formatDateTime } from '@/utils/format'
import { errorMessage } from '@/utils/error'

const route = useRoute()
const router = useRouter()

const REASON_LABEL: Record<string, string> = {
  fake_job: '虚假职位',
  fraud: '诈骗',
  discrimination: '歧视',
  harassment: '骚扰',
  privacy: '隐私泄露',
  spam: '垃圾信息',
  other: '其他'
}

const status = ref(typeof route.query.status === 'string' ? route.query.status : '')
const targetType = ref('')

const columns: TableColumn[] = [
  { prop: 'id', label: 'ID', width: 70 },
  { prop: 'target', label: '举报对象', minWidth: 200 },
  { prop: 'reason', label: '原因', width: 120 },
  { prop: 'description', label: '描述', minWidth: 220 },
  { prop: 'submitter', label: '举报人', width: 120 },
  { prop: 'status', label: '状态', width: 100 },
  { prop: 'created_at', label: '提交时间', width: 160 }
]

const { rows, total, page, pageSize, loading, error, load, reload, setPage, setPageSize } = useTable<any>(
  (query) =>
    adminListComplaints(adminClient, {
      query: {
        status: (status.value || undefined) as any,
        target_type: (targetType.value || undefined) as any,
        ...query
      }
    }),
  { immediate: false }
)

const handleDialog = reactive({
  open: false,
  saving: false,
  row: null as Record<string, any> | null,
  result: 'upheld',
  penalty: 'none',
  note: '',
  notify: true
})

function openHandle(row: Record<string, any>) {
  Object.assign(handleDialog, { open: true, row, result: 'upheld', penalty: 'none', note: '', notify: true })
}

async function submit() {
  if (!handleDialog.row) return
  if (handleDialog.note.trim().length < 5) {
    ElMessage.warning('请填写至少 5 个字的处理说明')
    return
  }
  handleDialog.saving = true
  try {
    await adminHandleComplaint(adminClient, {
      id: handleDialog.row.id,
      body: {
        result: handleDialog.result as any,
        penalty: handleDialog.penalty as any,
        note: handleDialog.note.trim(),
        notify: handleDialog.notify
      }
    })
    ElMessage.success('处理完成')
    handleDialog.open = false
    await load()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    handleDialog.saving = false
  }
}

function search() {
  router.replace({ query: { status: status.value || undefined } })
  reload()
}

onMounted(load)
</script>

<template>
  <div class="page">
    <PageHeader title="举报投诉" description="用户举报的受理、处罚与结果通知" />
    <div class="panel">
      <div class="filters">
        <el-select v-model="targetType" placeholder="对象类型" clearable style="width: 140px">
          <el-option label="职位" value="job_post" />
          <el-option label="企业" value="company" />
          <el-option label="用户" value="user" />
          <el-option label="资讯" value="article" />
          <el-option label="消息" value="message" />
        </el-select>
        <el-select v-model="status" placeholder="状态" clearable style="width: 140px">
          <el-option v-for="(meta, value) in COMPLAINT_STATUS" :key="value" :label="meta.label" :value="value" />
        </el-select>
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
        <template #cell-target="{ row }">
          {{ row.target_title || row.target_type }} #{{ row.target_id }}
        </template>
        <template #cell-reason="{ row }">{{ REASON_LABEL[row.reason] || row.reason }}</template>
        <template #cell-description="{ row }">
          <router-link :to="`/service/complaints/${row.id}`">{{ row.description?.slice(0, 60) }}</router-link>
        </template>
        <template #cell-submitter="{ row }">{{ row.anonymous ? '匿名' : row.submitter?.nickname || '—' }}</template>
        <template #cell-status="{ row }"><StatusTag :value="row.status" :dict="COMPLAINT_STATUS" /></template>
        <template #cell-created_at="{ row }">{{ formatDateTime(row.created_at) }}</template>
        <template #actions="{ row }">
          <el-button link type="primary" @click="router.push(`/service/complaints/${row.id}`)">详情</el-button>
          <PermissionButton code="complaint.handle" link type="danger" @click="openHandle(row)">处理</PermissionButton>
        </template>
      </DataTable>
    </div>

    <el-dialog v-model="handleDialog.open" title="处理举报" width="500px">
      <el-descriptions :column="1" border size="small" class="mb">
        <el-descriptions-item label="对象">{{ handleDialog.row?.target_title || handleDialog.row?.target_type }} #{{ handleDialog.row?.target_id }}</el-descriptions-item>
        <el-descriptions-item label="原因">{{ REASON_LABEL[handleDialog.row?.reason] || handleDialog.row?.reason }}</el-descriptions-item>
        <el-descriptions-item label="描述">{{ handleDialog.row?.description }}</el-descriptions-item>
      </el-descriptions>
      <el-form label-width="92px">
        <el-form-item label="处理结果">
          <el-radio-group v-model="handleDialog.result">
            <el-radio-button label="upheld">举报成立</el-radio-button>
            <el-radio-button label="rejected">举报不成立</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="处罚方式">
          <el-select v-model="handleDialog.penalty" style="width: 100%">
            <el-option label="不处罚" value="none" />
            <el-option label="警告" value="warning" />
            <el-option label="下架职位" value="offline_job" />
            <el-option label="停用企业" value="disable_company" />
            <el-option label="封禁用户" value="ban_user" />
          </el-select>
        </el-form-item>
        <el-form-item label="处理说明" required>
          <el-input v-model="handleDialog.note" type="textarea" :rows="3" maxlength="200" show-word-limit />
        </el-form-item>
        <el-form-item label="通知举报人"><el-switch v-model="handleDialog.notify" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="handleDialog.open = false">取消</el-button>
        <el-button type="danger" :loading="handleDialog.saving" @click="submit">提交处理</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.mb {
  margin-bottom: 12px;
}
</style>
