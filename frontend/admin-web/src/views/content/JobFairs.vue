<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { adminCreateJobFair, adminListJobFairs, adminUpdateJobFair } from '@recruit/sdk'
import { adminClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import DataTable, { type TableColumn } from '@/components/DataTable.vue'
import StatusTag from '@/components/StatusTag.vue'
import PermissionButton from '@/components/PermissionButton.vue'
import { useTable } from '@/composables/useTable'
import { JOB_FAIR_STATUS } from '@/dict/status'
import { formatDateTime } from '@/utils/format'
import { errorMessage } from '@/utils/error'

const router = useRouter()
const keyword = ref('')
const status = ref('')

const TYPE_LABEL: Record<string, string> = { online: '线上', offline: '线下', hybrid: '线上线下' }

const columns: TableColumn[] = [
  { prop: 'id', label: 'ID', width: 70 },
  { prop: 'title', label: '招聘会名称', minWidth: 200 },
  { prop: 'type', label: '形式', width: 100 },
  { prop: 'city', label: '城市', width: 110 },
  { prop: 'venue', label: '场地', minWidth: 150 },
  { prop: 'start_at', label: '开始时间', width: 160 },
  { prop: 'counts', label: '企业/职位', width: 110 },
  { prop: 'status', label: '状态', width: 100 }
]

const { rows, total, page, pageSize, loading, error, load, reload, setPage, setPageSize } = useTable<any>(
  (query) =>
    adminListJobFairs(adminClient, {
      query: { keyword: keyword.value || undefined, status: (status.value || undefined) as any, ...query }
    }),
  { immediate: false }
)

const dialog = reactive({ open: false, saving: false, id: 0 })
const form = reactive({
  title: '',
  type: 'offline',
  city: '',
  venue: '',
  start_at: '',
  end_at: '',
  signup_deadline: '',
  capacity: undefined as number | undefined,
  cover_url: '',
  description: '',
  status: 'draft'
})

function openCreate() {
  dialog.id = 0
  Object.assign(form, {
    title: '',
    type: 'offline',
    city: '',
    venue: '',
    start_at: '',
    end_at: '',
    signup_deadline: '',
    capacity: undefined,
    cover_url: '',
    description: '',
    status: 'draft'
  })
  dialog.open = true
}

async function save() {
  if (!form.title.trim() || !form.start_at || !form.end_at) {
    ElMessage.warning('请填写名称与起止时间')
    return
  }
  dialog.saving = true
  const body = {
    title: form.title.trim(),
    type: form.type as any,
    city: form.city || undefined,
    venue: form.venue || undefined,
    start_at: form.start_at,
    end_at: form.end_at,
    signup_deadline: form.signup_deadline || null,
    capacity: form.capacity ?? null,
    cover_url: form.cover_url || undefined,
    description: form.description || undefined,
    status: form.status as any
  }
  try {
    if (dialog.id) await adminUpdateJobFair(adminClient, { id: dialog.id, body })
    else await adminCreateJobFair(adminClient, { body })
    ElMessage.success('保存成功')
    dialog.open = false
    await load()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    dialog.saving = false
  }
}

async function togglePublish(row: Record<string, any>) {
  try {
    await adminUpdateJobFair(adminClient, { id: row.id, body: { status: row.status === 'published' ? 'ended' : 'published' } })
    ElMessage.success('状态已更新')
    await load()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  }
}

function search() {
  reload()
}

onMounted(load)
</script>

<template>
  <div class="page">
    <PageHeader title="招聘会" description="线上线下招聘会排期与报名管理">
      <PermissionButton code="job_fair.create" type="primary" @click="openCreate">新建招聘会</PermissionButton>
    </PageHeader>

    <div class="panel">
      <div class="filters">
        <el-input v-model="keyword" placeholder="名称关键词" clearable style="width: 200px" @keyup.enter="search" />
        <el-select v-model="status" placeholder="状态" clearable style="width: 130px">
          <el-option v-for="(meta, value) in JOB_FAIR_STATUS" :key="value" :label="meta.label" :value="value" />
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
        <template #cell-title="{ row }">
          <router-link :to="`/content/job-fairs/${row.id}`">{{ row.title }}</router-link>
        </template>
        <template #cell-type="{ row }">{{ TYPE_LABEL[row.type] || row.type }}</template>
        <template #cell-city="{ row }">{{ row.city || '—' }}</template>
        <template #cell-start_at="{ row }">{{ formatDateTime(row.start_at) }}</template>
        <template #cell-counts="{ row }">{{ row.company_count ?? 0 }} / {{ row.job_count ?? 0 }}</template>
        <template #cell-status="{ row }"><StatusTag :value="row.status" :dict="JOB_FAIR_STATUS" /></template>
        <template #actions="{ row }">
          <el-button link type="primary" @click="router.push(`/content/job-fairs/${row.id}`)">详情</el-button>
          <PermissionButton code="job_fair.update" link type="warning" @click="togglePublish(row)">
            {{ row.status === 'published' ? '结束' : '发布' }}
          </PermissionButton>
        </template>
      </DataTable>
    </div>

    <el-dialog v-model="dialog.open" :title="dialog.id ? '编辑招聘会' : '新建招聘会'" width="620px">
      <el-form label-width="92px">
        <el-form-item label="名称" required><el-input v-model="form.title" /></el-form-item>
        <el-form-item label="形式">
          <el-select v-model="form.type" style="width: 180px">
            <el-option v-for="(label, value) in TYPE_LABEL" :key="value" :label="label" :value="value" />
          </el-select>
        </el-form-item>
        <el-form-item label="城市 / 场地">
          <el-input v-model="form.city" placeholder="城市编码或名称" style="width: 180px" />
          <el-input v-model="form.venue" placeholder="具体场地 / 直播间" style="width: 240px; margin-left: 8px" />
        </el-form-item>
        <el-form-item label="开始时间" required>
          <el-date-picker v-model="form.start_at" type="datetime" value-format="YYYY-MM-DDTHH:mm:ss+08:00" style="width: 240px" />
        </el-form-item>
        <el-form-item label="结束时间" required>
          <el-date-picker v-model="form.end_at" type="datetime" value-format="YYYY-MM-DDTHH:mm:ss+08:00" style="width: 240px" />
        </el-form-item>
        <el-form-item label="报名截止">
          <el-date-picker v-model="form.signup_deadline" type="datetime" value-format="YYYY-MM-DDTHH:mm:ss+08:00" style="width: 240px" />
        </el-form-item>
        <el-form-item label="人数上限">
          <el-input-number v-model="form.capacity" :min="1" :max="100000" />
        </el-form-item>
        <el-form-item label="封面图"><el-input v-model="form.cover_url" placeholder="https://..." /></el-form-item>
        <el-form-item label="状态">
          <el-select v-model="form.status" style="width: 180px">
            <el-option v-for="(meta, value) in JOB_FAIR_STATUS" :key="value" :label="meta.label" :value="value" />
          </el-select>
        </el-form-item>
        <el-form-item label="介绍"><el-input v-model="form.description" type="textarea" :rows="4" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialog.open = false">取消</el-button>
        <el-button type="primary" :loading="dialog.saving" @click="save">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>
