<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { adminListApplications } from '@recruit/sdk'
import { adminClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import DataTable, { type TableColumn } from '@/components/DataTable.vue'
import StatusTag from '@/components/StatusTag.vue'
import { useTable } from '@/composables/useTable'
import { APPLICATION_STATUS } from '@/dict/status'
import { formatDateTime } from '@/utils/format'

const route = useRoute()
const router = useRouter()

const keyword = ref(typeof route.query.keyword === 'string' ? route.query.keyword : '')
const status = ref(typeof route.query.status === 'string' ? route.query.status : '')

const columns: TableColumn[] = [
  { prop: 'id', label: 'ID', width: 80 },
  { prop: 'job', label: '投递职位', minWidth: 180 },
  { prop: 'company', label: '企业', minWidth: 160 },
  { prop: 'candidate', label: '求职者', minWidth: 140 },
  { prop: 'status', label: '状态', width: 110 },
  { prop: 'created_at', label: '投递时间', width: 160 },
  { prop: 'last_action_at', label: '最近动作', width: 160 }
]

const { rows, total, page, pageSize, loading, error, load, reload, setPage, setPageSize } = useTable<any>(
  (query) =>
    adminListApplications(adminClient, {
      query: { keyword: keyword.value || undefined, status: (status.value || undefined) as any, ...query }
    }),
  { immediate: false }
)

function search() {
  router.replace({ query: { keyword: keyword.value || undefined, status: status.value || undefined } })
  reload()
}

onMounted(load)
</script>

<template>
  <div class="page">
    <PageHeader title="投递管理" description="查看全平台投递记录与流转状态" />
    <div class="panel">
      <div class="filters">
        <el-input v-model="keyword" placeholder="求职者 / 职位关键词" clearable style="width: 220px" @keyup.enter="search" />
        <el-select v-model="status" placeholder="状态" clearable style="width: 150px">
          <el-option v-for="(meta, value) in APPLICATION_STATUS" :key="value" :label="meta.label" :value="value" />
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
        <template #cell-job="{ row }">{{ row.job?.title ?? '—' }}</template>
        <template #cell-company="{ row }">{{ row.company?.name ?? '—' }}</template>
        <template #cell-candidate="{ row }">
          {{ row.candidate?.realname || row.candidate?.nickname || '—' }}
          <el-tag v-if="row.is_unread" size="small" type="danger" effect="plain">未读</el-tag>
        </template>
        <template #cell-status="{ row }"><StatusTag :value="row.status" :dict="APPLICATION_STATUS" /></template>
        <template #cell-created_at="{ row }">{{ formatDateTime(row.created_at) }}</template>
        <template #cell-last_action_at="{ row }">{{ formatDateTime(row.last_action_at) }}</template>
        <template #actions="{ row }">
          <el-button link type="primary" @click="router.push(`/recruit/applications/${row.id}`)">详情</el-button>
        </template>
      </DataTable>
    </div>
  </div>
</template>
