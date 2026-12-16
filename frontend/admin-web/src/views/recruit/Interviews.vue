<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { adminListInterviews } from '@recruit/sdk'
import { adminClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import DataTable, { type TableColumn } from '@/components/DataTable.vue'
import StatusTag from '@/components/StatusTag.vue'
import { useTable } from '@/composables/useTable'
import { INTERVIEW_STATUS } from '@/dict/status'
import { formatDateTime, interviewTypeLabel } from '@/utils/format'

const route = useRoute()
const router = useRouter()

const status = ref(typeof route.query.status === 'string' ? route.query.status : '')
const range = ref<[string, string] | null>(null)

const columns: TableColumn[] = [
  { prop: 'job', label: '职位', minWidth: 170 },
  { prop: 'company', label: '企业', minWidth: 140 },
  { prop: 'candidate', label: '候选人', minWidth: 120 },
  { prop: 'round', label: '轮次', width: 70 },
  { prop: 'type', label: '形式', width: 90 },
  { prop: 'scheduled_at', label: '面试时间', width: 150 },
  { prop: 'status', label: '状态', width: 100 },
  { prop: 'location', label: '地点', minWidth: 140 }
]

const { rows, total, page, pageSize, loading, error, load, reload, setPage, setPageSize } = useTable<any>(
  (query) =>
    adminListInterviews(adminClient, {
      query: {
        status: (status.value || undefined) as any,
        scheduled_from: range.value?.[0] ? `${range.value[0]}T00:00:00+08:00` : undefined,
        scheduled_to: range.value?.[1] ? `${range.value[1]}T23:59:59+08:00` : undefined,
        ...query
      }
    }),
  { immediate: false }
)

function search() {
  router.replace({ query: { status: status.value || undefined } })
  reload()
}

onMounted(load)
</script>

<template>
  <div class="page">
    <PageHeader title="面试管理" description="全平台面试安排与状态跟踪" />
    <div class="panel">
      <div class="filters">
        <el-select v-model="status" placeholder="状态" clearable style="width: 150px">
          <el-option v-for="(meta, value) in INTERVIEW_STATUS" :key="value" :label="meta.label" :value="value" />
        </el-select>
        <el-date-picker
          v-model="range"
          type="daterange"
          value-format="YYYY-MM-DD"
          start-placeholder="面试开始"
          end-placeholder="面试结束"
          style="width: 260px"
        />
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
        <template #cell-job="{ row }">{{ row.job?.title ?? '—' }}</template>
        <template #cell-company="{ row }">{{ row.company?.name ?? '—' }}</template>
        <template #cell-candidate="{ row }">{{ row.candidate?.realname || row.candidate?.nickname || '—' }}</template>
        <template #cell-scheduled_at="{ row }">{{ formatDateTime(row.scheduled_at) }}</template>
        <template #cell-type="{ row }">{{ interviewTypeLabel(row.type) }}</template>
        <template #cell-status="{ row }"><StatusTag :value="row.status" :dict="INTERVIEW_STATUS" /></template>
        <template #cell-location="{ row }">{{ row.location || row.meeting_url || '—' }}</template>
        <template #actions="{ row }">
          <el-button link type="primary" @click="router.push(`/recruit/applications/${row.application_id}`)">查看投递</el-button>
        </template>
      </DataTable>
    </div>
  </div>
</template>
