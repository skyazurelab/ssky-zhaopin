<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { adminCreateRedPacket, adminListRedPackets, adminUpdateRedPacket } from '@recruit/sdk'
import { adminClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import DataTable, { type TableColumn } from '@/components/DataTable.vue'
import StatusTag from '@/components/StatusTag.vue'
import PermissionButton from '@/components/PermissionButton.vue'
import { useTable } from '@/composables/useTable'
import { RED_PACKET_STATUS } from '@/dict/status'
import { formatDateTime, formatMoney, yuanToCent } from '@/utils/format'
import { errorMessage } from '@/utils/error'

const status = ref('')

const columns: TableColumn[] = [
  { prop: 'title', label: '活动名称', minWidth: 180 },
  { prop: 'amount', label: '总额 / 剩余', width: 160 },
  { prop: 'per_user', label: '单人区间', width: 140 },
  { prop: 'claim_count', label: '领取次数', width: 100 },
  { prop: 'start_at', label: '开始时间', width: 140 },
  { prop: 'end_at', label: '结束时间', width: 140 },
  { prop: 'status', label: '状态', width: 100 }
]

const { rows, total, page, pageSize, loading, error, load, reload, setPage, setPageSize } = useTable<any>(
  (query) => adminListRedPackets(adminClient, { query: { status: (status.value || undefined) as any, ...query } }),
  { immediate: false }
)

const dialog = reactive({ open: false, saving: false, id: 0 })
const form = reactive({
  title: '',
  amount_total_yuan: 100,
  per_user_min_yuan: 0.3,
  per_user_max_yuan: 1.5,
  start_at: '',
  end_at: '',
  status: 'scheduled'
})

function openCreate() {
  dialog.id = 0
  Object.assign(form, {
    title: '',
    amount_total_yuan: 100,
    per_user_min_yuan: 0.3,
    per_user_max_yuan: 1.5,
    start_at: '',
    end_at: '',
    status: 'scheduled'
  })
  dialog.open = true
}

function openEdit(row: Record<string, any>) {
  dialog.id = row.id
  Object.assign(form, {
    title: row.title,
    amount_total_yuan: Number(row.amount_total_cent ?? 0) / 100,
    per_user_min_yuan: Number(row.per_user_min_cent ?? 0) / 100,
    per_user_max_yuan: Number(row.per_user_max_cent ?? 0) / 100,
    start_at: row.start_at,
    end_at: row.end_at,
    status: row.status
  })
  dialog.open = true
}

async function save() {
  if (!form.title.trim() || !form.start_at || !form.end_at) {
    ElMessage.warning('请填写名称与起止时间')
    return
  }
  dialog.saving = true
  try {
    const body = {
      title: form.title.trim(),
      amount_total_cent: yuanToCent(form.amount_total_yuan),
      per_user_min_cent: yuanToCent(form.per_user_min_yuan),
      per_user_max_cent: yuanToCent(form.per_user_max_yuan),
      start_at: form.start_at,
      end_at: form.end_at,
      status: form.status as any
    }
    if (dialog.id) await adminUpdateRedPacket(adminClient, { id: dialog.id, body })
    else await adminCreateRedPacket(adminClient, { body })
    ElMessage.success('保存成功')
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
    <PageHeader title="红包活动" description="拉新红包的预算、单人金额区间与有效期">
      <PermissionButton code="red_packet.create" type="primary" @click="openCreate">新建红包</PermissionButton>
    </PageHeader>

    <div class="panel">
      <div class="filters">
        <el-select v-model="status" placeholder="状态" clearable style="width: 140px">
          <el-option v-for="(meta, value) in RED_PACKET_STATUS" :key="value" :label="meta.label" :value="value" />
        </el-select>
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
        <template #cell-amount="{ row }">{{ formatMoney(row.amount_total_cent) }} / {{ formatMoney(row.amount_remaining_cent) }}</template>
        <template #cell-per_user="{ row }">{{ formatMoney(row.per_user_min_cent) }} ~ {{ formatMoney(row.per_user_max_cent) }}</template>
        <template #cell-start_at="{ row }">{{ formatDateTime(row.start_at) }}</template>
        <template #cell-end_at="{ row }">{{ formatDateTime(row.end_at) }}</template>
        <template #cell-status="{ row }"><StatusTag :value="row.status" :dict="RED_PACKET_STATUS" /></template>
        <template #actions="{ row }">
          <PermissionButton code="red_packet.update" link type="primary" @click="openEdit(row)">编辑</PermissionButton>
        </template>
      </DataTable>
    </div>

    <el-dialog v-model="dialog.open" :title="dialog.id ? '编辑红包' : '新建红包'" width="520px">
      <el-form label-width="110px">
        <el-form-item label="活动名称" required><el-input v-model="form.title" /></el-form-item>
        <el-form-item label="总预算（元）" required>
          <el-input-number v-model="form.amount_total_yuan" :min="0.01" :precision="2" :step="10" style="width: 200px" />
        </el-form-item>
        <el-form-item label="单人最小（元）">
          <el-input-number v-model="form.per_user_min_yuan" :min="0.01" :precision="2" :step="0.1" style="width: 200px" />
        </el-form-item>
        <el-form-item label="单人最大（元）">
          <el-input-number v-model="form.per_user_max_yuan" :min="0.01" :precision="2" :step="0.1" style="width: 200px" />
        </el-form-item>
        <el-form-item label="开始时间" required>
          <el-date-picker v-model="form.start_at" type="datetime" value-format="YYYY-MM-DDTHH:mm:ss+08:00" style="width: 240px" />
        </el-form-item>
        <el-form-item label="结束时间" required>
          <el-date-picker v-model="form.end_at" type="datetime" value-format="YYYY-MM-DDTHH:mm:ss+08:00" style="width: 240px" />
        </el-form-item>
        <el-form-item label="状态">
          <el-select v-model="form.status" style="width: 180px">
            <el-option v-for="(meta, value) in RED_PACKET_STATUS" :key="value" :label="meta.label" :value="value" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialog.open = false">取消</el-button>
        <el-button type="primary" :loading="dialog.saving" @click="save">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>
