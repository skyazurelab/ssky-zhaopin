<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import { adminApproveCompany, adminGetCompany, adminRejectCompany, adminUpdateCompany } from '@recruit/sdk'
import { adminClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import StatusTag from '@/components/StatusTag.vue'
import TraceId from '@/components/TraceId.vue'
import PermissionButton from '@/components/PermissionButton.vue'
import ReasonDialog from '@/components/ReasonDialog.vue'
import { COMPANY_STATUS } from '@/dict/status'
import { formatDateTime, formatMoney } from '@/utils/format'
import { errorMessage, errorTraceId } from '@/utils/error'

const route = useRoute()
const router = useRouter()
const id = Number(route.params.id)

const detail = ref<any>(null)
const loading = ref(false)
const acting = ref(false)
const errorText = ref('')
const trace = ref('')
const reasonDialog = ref<{ open: boolean; mode: 'reject' | 'disable' }>({ open: false, mode: 'reject' })

const AUTH_STATUS: Record<string, { label: string; tone: string }> = {
  unsubmitted: { label: '未提交', tone: 'info' },
  pending_review: { label: '待审核', tone: 'warning' },
  approved: { label: '已认证', tone: 'success' },
  rejected: { label: '已驳回', tone: 'danger' }
}

async function load() {
  loading.value = true
  errorText.value = ''
  try {
    detail.value = await adminGetCompany(adminClient, { id })
  } catch (error) {
    errorText.value = errorMessage(error)
    trace.value = errorTraceId(error)
  } finally {
    loading.value = false
  }
}

async function approve() {
  acting.value = true
  try {
    await adminApproveCompany(adminClient, { id, body: {} })
    ElMessage.success('企业审核通过')
    await load()
  } catch (error) {
    ElMessage.error(errorMessage(error))
  } finally {
    acting.value = false
  }
}

async function confirmReason(reason: string) {
  acting.value = true
  try {
    if (reasonDialog.value.mode === 'reject') {
      await adminRejectCompany(adminClient, { id, body: { remark: reason } })
      ElMessage.success('已驳回该企业')
    } else {
      await adminUpdateCompany(adminClient, { id, body: { status: 'disabled', remark: reason } })
      ElMessage.success('已停用该企业')
    }
    reasonDialog.value.open = false
    await load()
  } catch (error) {
    ElMessage.error(errorMessage(error))
  } finally {
    acting.value = false
  }
}

async function restore() {
  try {
    await ElMessageBox.confirm('确认恢复该企业为正常状态？', '恢复企业', { type: 'warning' })
  } catch {
    return
  }
  try {
    await adminUpdateCompany(adminClient, { id, body: { status: 'active' } })
    ElMessage.success('已恢复')
    await load()
  } catch (error) {
    ElMessage.error(errorMessage(error))
  }
}

onMounted(load)
</script>

<template>
  <div class="page" v-loading="loading">
    <PageHeader :title="detail?.profile?.name || '企业详情'" :description="detail ? `企业 ID ${id}` : ''">
      <el-button @click="router.back()">返回</el-button>
      <PermissionButton code="company.approve" type="success" :disabled="acting" @click="approve">审核通过</PermissionButton>
      <PermissionButton code="company.reject" type="warning" :disabled="acting" @click="reasonDialog = { open: true, mode: 'reject' }">驳回</PermissionButton>
      <PermissionButton
        v-if="detail?.profile?.status !== 'disabled'"
        code="company.disable"
        type="danger"
        plain
        :disabled="acting"
        @click="reasonDialog = { open: true, mode: 'disable' }"
      >
        停用企业
      </PermissionButton>
      <PermissionButton v-else code="company.disable" type="success" plain :disabled="acting" @click="restore">恢复企业</PermissionButton>
    </PageHeader>

    <el-alert v-if="errorText" type="error" show-icon :closable="false" :title="errorText">
      <template #default><TraceId :value="trace" /></template>
    </el-alert>

    <template v-if="detail">
      <div class="panel">
        <dl class="detail-grid">
          <div class="detail-item"><dt>企业状态</dt><dd><StatusTag :value="detail.profile?.status" :dict="COMPANY_STATUS" /></dd></div>
          <div class="detail-item"><dt>行业</dt><dd>{{ detail.profile?.industry?.name || '—' }}</dd></div>
          <div class="detail-item"><dt>规模</dt><dd>{{ detail.profile?.scale || '—' }}</dd></div>
          <div class="detail-item"><dt>城市</dt><dd>{{ detail.profile?.city?.name || '—' }}</dd></div>
          <div class="detail-item"><dt>地址</dt><dd>{{ detail.profile?.address || '—' }}</dd></div>
          <div class="detail-item"><dt>入驻时间</dt><dd>{{ formatDateTime(detail.created_at) }}</dd></div>
          <div class="detail-item"><dt>招聘负责人</dt><dd>{{ detail.owner?.realname || detail.owner?.username || '—' }}</dd></div>
          <div class="detail-item"><dt>联系电话</dt><dd>{{ detail.owner?.mobile_masked || '—' }}</dd></div>
        </dl>
      </div>

      <div class="panel mt">
        <h3>实名认证</h3>
        <dl class="detail-grid">
          <div class="detail-item"><dt>认证状态</dt><dd><StatusTag :value="detail.auth?.status" :dict="AUTH_STATUS as any" /></dd></div>
          <div class="detail-item"><dt>执照编号</dt><dd>{{ detail.auth?.license_no || '—' }}</dd></div>
          <div class="detail-item"><dt>法人</dt><dd>{{ detail.auth?.legal_person || '—' }}</dd></div>
          <div class="detail-item"><dt>注册资本</dt><dd>{{ formatMoney(detail.auth?.registered_capital_cent) }}</dd></div>
          <div class="detail-item"><dt>成立日期</dt><dd>{{ detail.auth?.established_on || '—' }}</dd></div>
          <div class="detail-item"><dt>联系人</dt><dd>{{ detail.auth?.contact_name || '—' }} {{ detail.auth?.contact_mobile || '' }}</dd></div>
          <div class="detail-item"><dt>提交时间</dt><dd>{{ formatDateTime(detail.auth?.submitted_at) }}</dd></div>
          <div class="detail-item"><dt>审核人/时间</dt><dd>{{ detail.auth?.reviewer_name || '—' }} {{ formatDateTime(detail.auth?.reviewed_at) }}</dd></div>
        </dl>
        <el-link v-if="detail.auth?.license_image_url" :href="detail.auth.license_image_url" target="_blank" type="primary">
          查看营业执照图片
        </el-link>
      </div>

      <div class="panel mt">
        <h3>职位与套餐</h3>
        <dl class="detail-grid">
          <div class="detail-item"><dt>职位总数</dt><dd>{{ detail.job_stats?.total ?? 0 }}</dd></div>
          <div class="detail-item"><dt>招聘中</dt><dd>{{ detail.job_stats?.published ?? 0 }}</dd></div>
          <div class="detail-item"><dt>待审核</dt><dd>{{ detail.job_stats?.pending_review ?? 0 }}</dd></div>
          <div class="detail-item"><dt>已下架</dt><dd>{{ detail.job_stats?.offline ?? 0 }}</dd></div>
          <div class="detail-item"><dt>套餐</dt><dd>{{ detail.package?.name || '未开通' }}</dd></div>
          <div class="detail-item"><dt>套餐到期</dt><dd>{{ formatDateTime(detail.package?.end_at) }}</dd></div>
          <div class="detail-item"><dt>剩余职位数</dt><dd>{{ detail.package?.job_post_remain ?? '—' }}</dd></div>
          <div class="detail-item"><dt>剩余简历查看</dt><dd>{{ detail.package?.resume_view_remain ?? '—' }}</dd></div>
        </dl>
        <el-button class="mt8" @click="router.push(`/recruit/jobs?company_id=${id}`)">查看该企业职位</el-button>
      </div>

      <div class="panel mt">
        <h3>企业简介</h3>
        <pre class="text">{{ detail.profile?.description || '—' }}</pre>
      </div>
    </template>

    <ReasonDialog
      v-model="reasonDialog.open"
      :title="reasonDialog.mode === 'reject' ? '驳回企业' : '停用企业'"
      :label="reasonDialog.mode === 'reject' ? '驳回原因' : '停用原因'"
      :loading="acting"
      @confirm="confirmReason"
    />
  </div>
</template>

<style scoped>
h3 {
  margin: 0 0 10px;
  font-size: 15px;
}

.mt {
  margin-top: 12px;
}

.mt8 {
  margin-top: 8px;
}

.text {
  white-space: pre-wrap;
  font-family: inherit;
  color: var(--app-text-sub);
  margin: 0;
}
</style>
