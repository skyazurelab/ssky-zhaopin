<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { adminListDistributionRecords } from '@recruit/sdk'
import { adminClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import DataTable, { type TableColumn } from '@/components/DataTable.vue'
import StatusTag from '@/components/StatusTag.vue'
import { useTable } from '@/composables/useTable'
import { COMMISSION_SCENE, COMMISSION_STATUS } from '@/dict/status'
import { formatDateTime, formatMoney } from '@/utils/format'

const status = ref('')
const scene = ref('')
const range = ref<[string, string] | null>(null)

const columns: TableColumn[] = [
  { prop: 'invitee', label: '被邀请人', minWidth: 130 },
  { prop: 'inviter', label: '邀请人', minWidth: 130 },
  { prop: 'scene', label: '场景', width: 110 },
  { prop: 'amount', label: '佣金', width: 110, align: 'right' },
  { prop: 'status', label: '状态', width: 100 },
  { prop: 'order_no', label: '关联订单', minWidth: 160 },
  { prop: 'created_at', label: '产生时间', width: 140 },
  { prop: 'settled_at', label: '结算时间', width: 140 }
]

const { rows, total, page, pageSize, loading, error, load, reload, setPage, setPageSize } = useTable<any>(
  (query) =>
    adminListDistributionRecords(adminClient, {
      query: {
        status: (status.value || undefined) as any,
        scene: (scene.value || undefined) as any,
        created_from: range.value?.[0] ? `${range.value[0]}T00:00:00+08:00` : undefined,
        created_to: range.value?.[1] ? `${range.value[1]}T23:59:59+08:00` : undefined,
        ...query
      }
    }),
  { immediate: false }
)

function nameOf(user?: { nickname?: string } | null): string {
  return user?.nickname || '—'
}

onMounted(load)
</script>

<template>
  <div class="page">
    <PageHeader title="分销记录" description="邀请注册与邀请购买产生的佣金明细，结算状态只读" />

    <div class="panel">
      <div class="filters">
        <el-select v-model="status" placeholder="结算状态" clearable style="width: 140px">
          <el-option v-for="(meta, value) in COMMISSION_STATUS" :key="value" :label="meta.label" :value="value" />
        </el-select>
        <el-select v-model="scene" placeholder="场景" clearable style="width: 140px">
          <el-option v-for="(meta, value) in COMMISSION_SCENE" :key="value" :label="meta.label" :value="value" />
        </el-select>
        <el-date-picker
          v-model="range"
          type="daterange"
          value-format="YYYY-MM-DD"
          start-placeholder="开始"
          end-placeholder="结束"
          style="width: 250px"
        />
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
        <template #cell-invitee="{ row }">{{ row.invitee_name || '—' }}</template>
        <template #cell-inviter="{ row }">{{ nameOf(row.inviter) }}</template>
        <template #cell-scene="{ row }"><StatusTag :value="row.scene" :dict="COMMISSION_SCENE" /></template>
        <template #cell-amount="{ row }">{{ formatMoney(row.amount_cent) }}</template>
        <template #cell-status="{ row }"><StatusTag :value="row.status" :dict="COMMISSION_STATUS" /></template>
        <template #cell-order_no="{ row }"><span class="mono">{{ row.order_no || '—' }}</span></template>
        <template #cell-created_at="{ row }">{{ formatDateTime(row.created_at) }}</template>
        <template #cell-settled_at="{ row }">{{ formatDateTime(row.settled_at) }}</template>
      </DataTable>
    </div>
  </div>
</template>
