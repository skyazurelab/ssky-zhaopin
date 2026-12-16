<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { adminGetOrder } from '@recruit/sdk'
import { adminClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import StatusTag from '@/components/StatusTag.vue'
import TraceId from '@/components/TraceId.vue'
import { ORDER_STATUS } from '@/dict/status'
import { formatDateTime, formatMoney, orderTypeLabel, payChannelLabel } from '@/utils/format'
import { errorMessage, errorTraceId } from '@/utils/error'

const route = useRoute()
const router = useRouter()
const id = Number(route.params.id)
const order = ref<any>(null)
const loading = ref(false)
const errorText = ref('')
const trace = ref('')

async function load() {
  loading.value = true
  try {
    order.value = await adminGetOrder(adminClient, { id })
  } catch (error) {
    errorText.value = errorMessage(error)
    trace.value = errorTraceId(error)
  } finally {
    loading.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="page" v-loading="loading">
    <PageHeader :title="order?.order_no || '订单详情'">
      <el-button @click="router.back()">返回</el-button>
    </PageHeader>

    <el-alert v-if="errorText" type="error" show-icon :closable="false" :title="errorText">
      <template #default><TraceId :value="trace" /></template>
    </el-alert>

    <div v-if="order" class="panel">
      <dl class="detail-grid">
        <div class="detail-item"><dt>状态</dt><dd><StatusTag :value="order.status" :dict="ORDER_STATUS" /></dd></div>
        <div class="detail-item"><dt>企业</dt><dd>{{ order.company_name || order.company_id || '—' }}</dd></div>
        <div class="detail-item"><dt>商品</dt><dd>{{ order.title }}</dd></div>
        <div class="detail-item"><dt>类型</dt><dd>{{ orderTypeLabel(order.type) }}</dd></div>
        <div class="detail-item"><dt>订单金额</dt><dd>{{ formatMoney(order.amount_cent) }}</dd></div>
        <div class="detail-item"><dt>优惠</dt><dd>{{ formatMoney(order.discount_cent) }}</dd></div>
        <div class="detail-item"><dt>应付</dt><dd>{{ formatMoney(order.payable_cent) }}</dd></div>
        <div class="detail-item"><dt>实付</dt><dd>{{ formatMoney(order.paid_cent) }}</dd></div>
        <div class="detail-item"><dt>支付渠道</dt><dd>{{ payChannelLabel(order.channel) }}</dd></div>
        <div class="detail-item"><dt>已退金额</dt><dd>{{ formatMoney(order.refund_amount_cent) }}</dd></div>
        <div class="detail-item"><dt>下单时间</dt><dd>{{ formatDateTime(order.created_at) }}</dd></div>
        <div class="detail-item"><dt>支付时间</dt><dd>{{ formatDateTime(order.paid_at) }}</dd></div>
        <div class="detail-item"><dt>退款时间</dt><dd>{{ formatDateTime(order.refunded_at) }}</dd></div>
        <div class="detail-item"><dt>到期时间</dt><dd>{{ formatDateTime(order.expires_at) }}</dd></div>
      </dl>
    </div>
  </div>
</template>
