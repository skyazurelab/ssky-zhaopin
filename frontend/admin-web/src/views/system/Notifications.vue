<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { adminListNotifications, adminSendNotification } from '@recruit/sdk'
import { adminClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import DataTable, { type TableColumn } from '@/components/DataTable.vue'
import PermissionButton from '@/components/PermissionButton.vue'
import { useTable } from '@/composables/useTable'
import { formatDateTime, truncate } from '@/utils/format'
import { errorMessage } from '@/utils/error'

const AUDIENCE_LABEL: Record<string, string> = {
  all_users: '全部求职者',
  all_companies: '全部企业',
  users: '指定求职者',
  companies: '指定企业'
}

const CHANNEL_LABEL: Record<string, string> = {
  inapp: '站内信',
  sms: '短信',
  email: '邮件',
  wechat_subscribe: '微信订阅消息'
}

const TYPE_LABEL: Record<string, string> = {
  application: '投递',
  interview: '面试',
  audit: '审核',
  order: '订单',
  quota: '配额',
  announcement: '公告',
  system: '系统'
}

const status = ref('')
const columns: TableColumn[] = [
  { prop: 'id', label: 'ID', width: 70 },
  { prop: 'title', label: '标题', minWidth: 220 },
  { prop: 'content', label: '内容', minWidth: 240 },
  { prop: 'target_type', label: '目标类型', width: 110 },
  { prop: 'status', label: '状态', width: 90 },
  { prop: 'published_at', label: '发送时间', width: 160 },
  { prop: 'created_at', label: '创建时间', width: 160 }
]

const { rows, total, page, pageSize, loading, error, load, reload, setPage, setPageSize } = useTable<any>(
  (query) =>
    adminListNotifications(adminClient, {
      query: { status: (status.value || undefined) as any, ...query }
    }),
  { immediate: false }
)

const dialog = reactive({ open: false, saving: false })
const form = reactive({
  audienceType: 'all_users',
  idsText: '',
  channels: ['inapp'] as string[],
  type: 'announcement',
  title: '',
  content: '',
  scheduledAt: null as string | null
})

const needIds = computed(() => form.audienceType === 'users' || form.audienceType === 'companies')

function openSend() {
  form.audienceType = 'all_users'
  form.idsText = ''
  form.channels = ['inapp']
  form.type = 'announcement'
  form.title = ''
  form.content = ''
  form.scheduledAt = null
  dialog.open = true
}

async function send() {
  if (!form.title.trim() || !form.content.trim()) {
    ElMessage.warning('请填写标题与内容')
    return
  }
  if (!form.channels.length) {
    ElMessage.warning('至少选择一个发送渠道')
    return
  }
  const ids = form.idsText
    .split(/[,，\s]+/)
    .map((item) => Number(item.trim()))
    .filter((item) => Number.isFinite(item) && item > 0)
  if (needIds.value && !ids.length) {
    ElMessage.warning('请填写目标 ID 列表')
    return
  }
  dialog.saving = true
  try {
    await adminSendNotification(adminClient, {
      body: {
        audience: { type: form.audienceType as any, ids: needIds.value ? ids : undefined },
        channels: form.channels as any,
        type: form.type as any,
        title: form.title.trim(),
        content: form.content.trim(),
        scheduled_at: form.scheduledAt
      }
    })
    ElMessage.success(form.scheduledAt ? '已创建定时推送' : '已发送')
    dialog.open = false
    await load()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    dialog.saving = false
  }
}

onMounted(load)
</script>

<template>
  <div class="page">
    <PageHeader title="消息推送" description="面向求职者与企业站内信 / 短信 / 邮件 / 微信订阅消息">
      <PermissionButton code="notification.send" type="primary" @click="openSend">发送通知</PermissionButton>
    </PageHeader>

    <div class="panel">
      <div class="filters">
        <el-select v-model="status" placeholder="状态" clearable style="width: 140px" @change="reload">
          <el-option label="草稿" value="draft" />
          <el-option label="已发布" value="published" />
        </el-select>
        <el-button @click="reload">刷新</el-button>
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
        <template #cell-content="{ row }">{{ truncate(row.content, 60) }}</template>
        <template #cell-target_type="{ row }">{{ AUDIENCE_LABEL[String(row.target_type)] || row.target_type }}</template>
        <template #cell-status="{ row }">
          <el-tag size="small" :type="row.status === 'published' ? 'success' : 'info'" effect="light">
            {{ row.status === 'published' ? '已发布' : '草稿' }}
          </el-tag>
        </template>
        <template #cell-published_at="{ row }">{{ formatDateTime(row.published_at) }}</template>
        <template #cell-created_at="{ row }">{{ formatDateTime(row.created_at) }}</template>
      </DataTable>
    </div>

    <el-dialog v-model="dialog.open" title="发送通知" width="640px">
      <el-form label-width="96px">
        <el-form-item label="目标人群">
          <el-radio-group v-model="form.audienceType">
            <el-radio-button value="all_users">全部求职者</el-radio-button>
            <el-radio-button value="all_companies">全部企业</el-radio-button>
            <el-radio-button value="users">指定求职者</el-radio-button>
            <el-radio-button value="companies">指定企业</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item v-if="needIds" label="目标 ID">
          <el-input v-model="form.idsText" placeholder="多个 ID 用逗号分隔，如 1001,1002" />
        </el-form-item>
        <el-form-item label="发送渠道">
          <el-checkbox-group v-model="form.channels">
            <el-checkbox v-for="(label, value) in CHANNEL_LABEL" :key="value" :value="value">{{ label }}</el-checkbox>
          </el-checkbox-group>
        </el-form-item>
        <el-form-item label="消息类型">
          <el-select v-model="form.type" style="width: 200px">
            <el-option v-for="(label, value) in TYPE_LABEL" :key="value" :label="label" :value="value" />
          </el-select>
        </el-form-item>
        <el-form-item label="标题" required><el-input v-model="form.title" maxlength="60" show-word-limit /></el-form-item>
        <el-form-item label="内容" required>
          <el-input v-model="form.content" type="textarea" :rows="5" maxlength="500" show-word-limit />
        </el-form-item>
        <el-form-item label="定时发送">
          <el-date-picker
            v-model="form.scheduledAt"
            type="datetime"
            value-format="YYYY-MM-DDTHH:mm:ss+08:00"
            placeholder="留空立即发送"
            style="width: 240px"
          />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialog.open = false">取消</el-button>
        <el-button type="primary" :loading="dialog.saving" @click="send">发送</el-button>
      </template>
    </el-dialog>
  </div>
</template>
