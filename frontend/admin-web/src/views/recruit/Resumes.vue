<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { adminListResumes, adminUpdateResumeStatus } from '@recruit/sdk'
import { adminClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import DataTable, { type TableColumn } from '@/components/DataTable.vue'
import StatusTag from '@/components/StatusTag.vue'
import PermissionButton from '@/components/PermissionButton.vue'
import ReasonDialog from '@/components/ReasonDialog.vue'
import { useTable } from '@/composables/useTable'
import { RESUME_STATUS } from '@/dict/status'
import { educationLabel, formatDateTime } from '@/utils/format'
import { errorMessage } from '@/utils/error'

const route = useRoute()
const router = useRouter()

const keyword = ref(typeof route.query.keyword === 'string' ? route.query.keyword : '')
const status = ref(typeof route.query.status === 'string' ? route.query.status : '')
const acting = ref(false)
const dialog = ref<{ open: boolean; row: Record<string, any> | null; next: 'active' | 'blocked' }>({ open: false, row: null, next: 'blocked' })

const columns: TableColumn[] = [
  { prop: 'title', label: '简历标题', minWidth: 180 },
  { prop: 'name', label: '姓名', width: 100 },
  { prop: 'age', label: '年龄', width: 70 },
  { prop: 'education_level', label: '学历', width: 100 },
  { prop: 'work_years', label: '经验', width: 90 },
  { prop: 'city', label: '期望城市', width: 110 },
  { prop: 'is_public', label: '公开', width: 70 },
  { prop: 'status', label: '状态', width: 100 },
  { prop: 'updated_at', label: '更新时间', width: 140 }
]

const { rows, total, page, pageSize, loading, error, load, reload, setPage, setPageSize } = useTable<any>(
  (query) =>
    adminListResumes(adminClient, {
      query: { keyword: keyword.value || undefined, status: (status.value || undefined) as any, ...query }
    }),
  { immediate: false }
)

function search() {
  router.replace({ query: { keyword: keyword.value || undefined, status: status.value || undefined } })
  reload()
}

async function confirmStatus(reason: string) {
  const row = dialog.value.row
  if (!row) return
  acting.value = true
  try {
    await adminUpdateResumeStatus(adminClient, { id: row.id, body: { status: dialog.value.next, reason } })
    ElMessage.success(dialog.value.next === 'blocked' ? '已屏蔽该简历' : '已恢复该简历')
    dialog.value.open = false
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
    <PageHeader title="简历库" description="查看求职者简历，必要时屏蔽违规简历" />
    <div class="panel">
      <div class="filters">
        <el-input v-model="keyword" placeholder="姓名 / 简历标题" clearable style="width: 220px" @keyup.enter="search" />
        <el-select v-model="status" placeholder="状态" clearable style="width: 140px">
          <el-option label="正常" value="active" />
          <el-option label="已屏蔽" value="blocked" />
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
          <router-link :to="`/recruit/resumes/${row.id}`">{{ row.title }}</router-link>
        </template>
        <template #cell-education_level="{ row }">{{ educationLabel(row.education_level) }}</template>
        <template #cell-city="{ row }">{{ row.current_city?.name || row.expect?.city_code || '—' }}</template>
        <template #cell-is_public="{ row }">{{ row.is_public ? '公开' : '仅自己' }}</template>
        <template #cell-status="{ row }"><StatusTag :value="row.status" :dict="RESUME_STATUS" /></template>
        <template #cell-updated_at="{ row }">{{ formatDateTime(row.updated_at) }}</template>
        <template #actions="{ row }">
          <el-button link type="primary" @click="router.push(`/recruit/resumes/${row.id}`)">详情</el-button>
          <PermissionButton
            code="resume.status"
            link
            :type="row.status === 'blocked' ? 'success' : 'danger'"
            :disabled="acting"
            @click="dialog = { open: true, row, next: row.status === 'blocked' ? 'active' : 'blocked' }"
          >
            {{ row.status === 'blocked' ? '恢复' : '屏蔽' }}
          </PermissionButton>
        </template>
      </DataTable>
    </div>

    <ReasonDialog
      v-model="dialog.open"
      :title="dialog.next === 'blocked' ? '屏蔽简历' : '恢复简历'"
      :label="dialog.next === 'blocked' ? '屏蔽原因' : '恢复原因'"
      :loading="acting"
      @confirm="confirmStatus"
    />
  </div>
</template>
