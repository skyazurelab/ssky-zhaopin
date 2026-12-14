<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { adminListOrders, adminRefundOrder } from '@recruit/sdk'
import { adminClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import DataTable, { type TableColumn } from '@/components/DataTable.vue'
import StatusTag from '@/components/StatusTag.vue'
import PermissionButton from '@/components/PermissionButton.vue'
import { useTable } from '@/composables/useTable'
import { ORDER_STATUS } from '@/dict/status'
import { formatDateTime, formatMoney, yuanToCent } from '@/utils/format'
import { idempotencyKey, releaseIdempotencyKey } from '@/utils/idempotency'
import { errorMessage } from '@/utils/error'

const route = useRoute()
const router = useRouter()

const keyword = ref(typeof route.query.keyword === 'string' ? route.query.keyword : '')
const status = ref(typeof route.query.status === 'string' ? route.query.status : '')
const range = ref<[string, string] | null>(null)

const TYPE_LABEL: Record<string, string> = { package: '套餐', boost: '职位推广', refund: '退款' }

const columns: TableColumn[] = [
  { prop: 'order_no', label: '订单号', minWidth: 170 },
  { prop: 'company_name', label: '企业', minWidth: 140 },
  { prop: 'type', label: '类型', width: 80 },
  { prop: 'title', label: '商品', minWidth: 140 },
  { prop: 'amount', label: '应付 / 实付', width: 150 },
  { prop: 'status', label: '状态', width: 90 },
  { prop: 'created_at', label: '下单时间', width: 120 },
  { prop: 'paid_at', label: '支付时间', width: 120 }
]

const { rows, total, page, pageSize, loading, error, load, reload, setPage, setPageSize } = useTable<any>(
  (query) =>
    adminListOrders(adminClient, {
      query: {
        keyword: keyword.value || undefined,
        status: (status.value || undefined) as any,
        created_from: range.value?.[0] ? `${range.value[0]}T00:00:00+08:00` : undefined,
        created_to: range.value?.[1] ? `${range.value[1]}T23:59:59+08:00` : undefined,
        ...query
      }
    }),
  { immediate: false }
)

const refundDialog = reactive({ open: false, saving: false, row: null as Record<string, any> | null, amountYuan: 0, reason: '' })

function openRefund(row: Record<string, any>) {
  Object.assign(refundDialog, {
    open: true,
    row,
    amountYuan: Number(row.paid_cent ?? row.payable_cent ?? 0) / 100,
    reason: ''
  })
}

async function submitRefund() {
  if (!refundDialog.row) return
  if (refundDialog.reason.trim().length < 5) {
    ElMessage.warning('请填写至少 5 个字的退款原因')
    return
  }
  refundDialog.saving = true
  const action = `order-refund-${refundDialog.row.id}`
  try {
    await adminRefundOrder(adminClient, {
      id: refundDialog.row.id,
      headers: { 'Idempotency-Key': idempotencyKey(action) },
      body: { amount_cent: yuanToCent(refundDialog.amountYuan), reason: refundDialog.reason.trim() }
    })
    releaseIdempotencyKey(action)
    ElMessage.success('退款已提交')
    refundDialog.open = false
    await load()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    refundDialog.saving = false
  }
}

function search() {
  reload()
}

onMounted(load)
</script>

<template>
  <div class="page">
    <PageHeader title="订单管理" description="套餐与推广订单查询、退款处理（金额按分传输）" />
    <div class="panel">
      <div class="filters">
        <el-input v-model="keyword" placeholder="订单号 / 企业" clearable style="width: 220px" @keyup.enter="search" />
        <el-select v-model="status" placeholder="状态" clearable style="width: 150px">
          <el-option v-for="(meta, value) in ORDER_STATUS" :key="value" :label="meta.label" :value="value" />
        </el-select>
        <el-date-picker v-model="range" type="daterange" value-format="YYYY-MM-DD" start-placeholder="开始" end-placeholder="结束" style="width: 250px" />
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
        row-key="id"
        @update:page="setPage"
        @update:page-size="setPageSize"
        @retry="load"
      >
        <template #cell-order_no="{ row }">
          <router-link :to="`/finance/orders/${row.id}`" class="mono">{{ row.order_no }}</router-link>
        </template>
        <template #cell-type="{ row }">{{ TYPE_LABEL[row.type] || row.type }}</template>
        <template #cell-amount="{ row }">{{ formatMoney(row.payable_cent) }} / {{ formatMoney(row.paid_cent) }}</template>
        <template #cell-status="{ row }"><StatusTag :value="row.status" :dict="ORDER_STATUS" /></template>
        <template #cell-created_at="{ row }">{{ formatDateTime(row.created_at) }}</template>
        <template #cell-paid_at="{ row }">{{ formatDateTime(row.paid_at) }}</template>
        <template #actions="{ row }">
          <el-button link type="primary" @click="router.push(`/finance/orders/${row.id}`)">详情</el-button>
          <PermissionButton
            v-if="row.status === 'paid'"
            code="order.refund"
            link
            type="danger"
            @click="openRefund(row)"
          >
            退款
          </PermissionButton>
        </template>
      </DataTable>
    </div>

    <el-dialog v-model="refundDialog.open" title="订单退款" width="480px">
      <el-descriptions :column="1" border size="small" class="mb">
        <el-descriptions-item label="订单号">{{ refundDialog.row?.order_no }}</el-descriptions-item>
        <el-descriptions-item label="实付金额">{{ formatMoney(refundDialog.row?.paid_cent) }}</el-descriptions-item>
        <el-descriptions-item label="已退金额">{{ formatMoney(refundDialog.row?.refund_amount_cent) }}</el-descriptions-item>
      </el-descriptions>
      <el-form label-width="92px">
        <el-form-item label="退款金额">
          <el-input-number v-model="refundDialog.amountYuan" :min="0.01" :precision="2" style="width: 200px" />
          <span class="muted ml8">元</span>
        </el-form-item>
        <el-form-item label="退款原因" required>
          <el-input v-model="refundDialog.reason" type="textarea" :rows="3" maxlength="200" show-word-limit />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="refundDialog.open = false">取消</el-button>
        <el-button type="danger" :loading="refundDialog.saving" @click="submitRefund">确认退款</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.mb {
  margin-bottom: 12px;
}

.ml8 {
  margin-left: 8px;
}
</style>
