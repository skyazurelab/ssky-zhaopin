<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { platformListAuditLogs, type PlatformAuditLog } from '@recruit/sdk'
import { platformClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import DataTable, { type TableColumn } from '@/components/DataTable.vue'
import { useTable } from '@/composables/useTable'
import { formatDateTime, truncate } from '@/utils/format'
import { downloadCsv } from '@/utils/download'

const action = ref('')
const targetType = ref('')
const targetId = ref('')
const operatorId = ref<number | undefined>(undefined)
const range = ref<[string, string] | null>(null)
const detail = ref<PlatformAuditLog | null>(null)

const columns: TableColumn[] = [
  { prop: 'id', label: 'ID', width: 80 },
  { prop: 'created_at', label: '时间', width: 160 },
  { prop: 'operator', label: '操作人', width: 150 },
  { prop: 'action', label: '动作', minWidth: 200 },
  { prop: 'target_type', label: '对象类型', width: 140 },
  { prop: 'target_id', label: '对象 ID', width: 120 },
  { prop: 'detail', label: '详情', minWidth: 240 },
  { prop: 'ip', label: 'IP', width: 130 }
]

const { rows, total, page, pageSize, loading, error, load, reload, setPage, setPageSize } = useTable<any>(
  (query) =>
    platformListAuditLogs(platformClient, {
      query: {
        action: action.value || undefined,
        target_type: targetType.value || undefined,
        target_id: targetId.value || undefined,
        operator_id: operatorId.value || undefined,
        created_from: range.value?.[0] || undefined,
        created_to: range.value?.[1] || undefined,
        ...query
      }
    }),
  { immediate: false }
)

function resetFilters() {
  action.value = ''
  targetType.value = ''
  targetId.value = ''
  operatorId.value = undefined
  range.value = null
  reload()
}

function exportCurrent() {
  downloadCsv(
    `平台审计-${new Date().toISOString().slice(0, 10)}.csv`,
    rows.value.map((row) => ({
      ID: row.id,
      时间: formatDateTime(row.created_at),
      操作人: row.operator?.nickname ?? '',
      动作: row.action,
      对象类型: row.target_type,
      对象ID: row.target_id ?? '',
      详情: JSON.stringify(row.detail ?? {}),
      IP: row.ip ?? ''
    }))
  )
}

onMounted(load)
</script>

<template>
  <div class="page">
    <PageHeader title="平台审计" description="平台侧高风险操作记录：租户开通、停用、配额调整、代登录签发等">
      <el-button @click="exportCurrent">导出当前页</el-button>
    </PageHeader>

    <div class="panel">
      <div class="filters">
        <el-input v-model="action" placeholder="动作，如 tenant.disable" clearable style="width: 240px" @keyup.enter="reload" />
        <el-input v-model="targetType" placeholder="对象类型" clearable style="width: 150px" />
        <el-input v-model="targetId" placeholder="对象 ID" clearable style="width: 130px" />
        <el-input-number v-model="operatorId" :min="1" :controls="false" placeholder="操作人 ID" style="width: 140px" />
        <el-date-picker
          v-model="range"
          type="datetimerange"
          value-format="YYYY-MM-DDTHH:mm:ss+08:00"
          start-placeholder="开始时间"
          end-placeholder="结束时间"
          style="width: 380px"
        />
        <el-button type="primary" @click="reload">查询</el-button>
        <el-button @click="resetFilters">重置</el-button>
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
        <template #cell-created_at="{ row }">{{ formatDateTime(row.created_at) }}</template>
        <template #cell-operator="{ row }">{{ row.operator?.nickname || '系统' }}</template>
        <template #cell-detail="{ row }">{{ truncate(JSON.stringify(row.detail ?? {}), 70) }}</template>
        <template #actions="{ row }">
          <el-button link type="primary" @click="detail = row">查看</el-button>
        </template>
      </DataTable>
    </div>

    <el-drawer :model-value="Boolean(detail)" title="审计详情" size="520px" @update:model-value="detail = null">
      <template v-if="detail">
        <dl class="detail-grid">
          <div class="detail-item"><dt>ID</dt><dd>{{ detail.id }}</dd></div>
          <div class="detail-item"><dt>时间</dt><dd>{{ formatDateTime(detail.created_at) }}</dd></div>
          <div class="detail-item"><dt>操作人</dt><dd>{{ detail.operator?.nickname || '系统' }}（{{ detail.operator?.id ?? '-' }}）</dd></div>
          <div class="detail-item"><dt>动作</dt><dd class="mono">{{ detail.action }}</dd></div>
          <div class="detail-item"><dt>对象</dt><dd class="mono">{{ detail.target_type }} / {{ detail.target_id || '—' }}</dd></div>
          <div class="detail-item"><dt>IP</dt><dd class="mono">{{ detail.ip || '—' }}</dd></div>
        </dl>
        <h4>请求详情</h4>
        <pre class="json">{{ JSON.stringify(detail.detail ?? {}, null, 2) }}</pre>
        <h4>User Agent</h4>
        <pre class="json">{{ detail.user_agent || '—' }}</pre>
      </template>
    </el-drawer>
  </div>
</template>

<style scoped>
h4 {
  margin: 16px 0 8px;
  font-size: 14px;
}

.json {
  background: var(--app-bg-deep);
  border-radius: 6px;
  padding: 12px;
  font-size: 12px;
  white-space: pre-wrap;
  word-break: break-all;
  margin: 0;
}
</style>
