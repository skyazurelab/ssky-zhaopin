<script setup lang="ts">
import { computed, onMounted, reactive, ref, watch } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  adminCancelSubscription,
  adminCreatePackageOrder,
  adminListPackages,
  adminListSubscriptions,
  type AdminSubscription,
  type Package,
  type PackageQuota,
  type QuotaUsage
} from '@recruit/sdk'
import { adminClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import DataTable, { type TableColumn } from '@/components/DataTable.vue'
import StatusTag from '@/components/StatusTag.vue'
import { useTable } from '@/composables/useTable'
import { usePermission } from '@/composables/usePermission'
import { SUBSCRIPTION_STATUS } from '@/dict/status'
import { formatDateTime, formatMoney } from '@/utils/format'
import { errorMessage } from '@/utils/error'

const { can } = usePermission()
const canPackages = computed(() => can('package.list'))
const canSubscriptions = computed(() => can('subscription.list'))
const canCancel = computed(() => can('subscription.cancel'))
const canRenew = computed(() => can('subscription.renew'))

type TabName = 'packages' | 'subscriptions'
const activeTab = ref<TabName>(canPackages.value ? 'packages' : 'subscriptions')

const packages = ref<Package[]>([])
const packagesLoading = ref(false)
const packagesError = ref('')

async function loadPackages() {
  if (!canPackages.value) return
  packagesLoading.value = true
  packagesError.value = ''
  try {
    const result = await adminListPackages(adminClient, { query: { include_quota: true } })
    packages.value = result.list ?? []
  } catch (error) {
    packagesError.value = errorMessage(error)
    packages.value = []
  } finally {
    packagesLoading.value = false
  }
}

function quotaParts(quota?: PackageQuota | null): string[] {
  if (!quota) return []
  const parts = [
    quota.job_post_limit != null ? `职位 ${quota.job_post_limit}` : null,
    quota.resume_view_limit != null ? `简历 ${quota.resume_view_limit}` : null,
    quota.boost_count != null ? `刷新 ${quota.boost_count}` : null,
    quota.member_limit != null ? `子账号 ${quota.member_limit}` : null
  ].filter(Boolean) as string[]
  return parts
}

const companyId = ref<number | undefined>(undefined)
const status = ref<'' | 'active' | 'expired' | 'cancelled'>('')

const columns: TableColumn[] = [
  { prop: 'id', label: 'ID', width: 70 },
  { prop: 'company_name', label: '企业', minWidth: 160 },
  { prop: 'package_name', label: '套餐', minWidth: 120 },
  { prop: 'status', label: '状态', width: 100 },
  { prop: 'start_at', label: '开始时间', width: 120 },
  { prop: 'end_at', label: '到期时间', width: 120 },
  { prop: 'days_left', label: '剩余天数', width: 100 },
  { prop: 'quota', label: '配额用量', minWidth: 280 }
]

const {
  rows,
  total,
  page,
  pageSize,
  loading,
  error,
  load,
  reload,
  setPage,
  setPageSize
} = useTable<AdminSubscription>(
  (query) =>
    adminListSubscriptions(adminClient, {
      query: {
        company_id: companyId.value || undefined,
        status: status.value || undefined,
        ...query
      }
    }),
  { immediate: false }
)

function usageText(usage?: QuotaUsage): string {
  if (!usage) return '—'
  if (usage.limit == null) return `${usage.used} / 不限`
  return `${usage.used} / ${usage.limit}`
}

function boostUsageText(usage?: QuotaUsage): string {
  if (!usage) return '—'
  if (usage.limit == null) return `${usage.used}（未赠送）`
  return `${usage.used} / ${usage.limit}`
}

function quotaUsageSummary(sub: AdminSubscription): string {
  const quota = sub.quota ?? {}
  return [
    `职位 ${usageText(quota.job_post)}`,
    `简历 ${usageText(quota.resume_view)}`,
    `刷新 ${boostUsageText(quota.boost)}`,
    `子账号 ${usageText(quota.member)}`
  ].join(' · ')
}

function search() {
  reload()
}

const cancelling = ref<number | null>(null)

async function cancelSubscription(row: AdminSubscription) {
  try {
    await ElMessageBox.confirm(
      `取消「${row.company_name || `#${row.company_id}`}」的订阅「${row.package_name}」？取消后配额立即停止扣减，且不可恢复。`,
      '取消订阅',
      { type: 'warning', confirmButtonText: '确认取消', cancelButtonText: '再想想' }
    )
  } catch {
    return
  }
  cancelling.value = row.id
  try {
    await adminCancelSubscription(adminClient, { id: row.id })
    ElMessage.success('订阅已取消')
    await reload()
  } catch (error) {
    ElMessage.error(errorMessage(error))
  } finally {
    cancelling.value = null
  }
}

const renewOpen = ref(false)
const renewing = ref(false)
const renewForm = reactive({
  companyId: undefined as number | undefined,
  packageId: undefined as number | undefined,
  remark: ''
})
let renewKey = ''

function newRenewKey() {
  const suffix = Math.random().toString(36).slice(2, 10)
  return `admin-renew-${Date.now()}-${suffix}`
}

async function openRenew(row?: AdminSubscription) {
  renewForm.companyId = row?.company_id
  renewForm.packageId = undefined
  renewForm.remark = ''
  renewKey = newRenewKey()
  if (canPackages.value && packages.value.length === 0) {
    await loadPackages()
  }
  renewOpen.value = true
}

async function submitRenew() {
  if (!renewForm.companyId) {
    ElMessage.warning('请填写企业 ID')
    return
  }
  if (!renewForm.packageId) {
    ElMessage.warning('请选择套餐')
    return
  }
  renewing.value = true
  try {
    const result = await adminCreatePackageOrder(adminClient, {
      company_id: renewForm.companyId,
      headers: { 'Idempotency-Key': renewKey },
      body: {
        package_id: renewForm.packageId,
        remark: renewForm.remark.trim() || undefined
      }
    })
    ElMessage.success(
      `已为「${result.subscription.company_name || `#${renewForm.companyId}`}」开通「${result.subscription.package_name}」，新一期至 ${formatDateTime(result.subscription.end_at)}`
    )
    renewOpen.value = false
    if (canSubscriptions.value) await reload()
  } catch (error) {
    ElMessage.error(errorMessage(error))
  } finally {
    renewing.value = false
  }
}

async function ensureSubscriptions() {
  if (canSubscriptions.value && rows.value.length === 0 && !loading.value) {
    await load()
  }
}

watch(activeTab, (tab) => {
  if (tab === 'packages') loadPackages()
  if (tab === 'subscriptions') ensureSubscriptions()
})

onMounted(() => {
  if (activeTab.value === 'packages') loadPackages()
  else load()
})
</script>

<template>
  <div class="page">
    <PageHeader title="套餐与订阅" description="租户可订阅的套餐模板，以及各企业的当前订阅与配额用量">
      <el-button :loading="activeTab === 'packages' ? packagesLoading : loading" @click="activeTab === 'packages' ? loadPackages() : reload()">
        刷新
      </el-button>
    </PageHeader>

    <el-tabs v-model="activeTab" class="panel">
      <el-tab-pane v-if="canPackages" label="套餐模板" name="packages">
        <el-alert v-if="packagesError" type="error" show-icon :closable="false" :title="packagesError" class="mb" />
        <div v-loading="packagesLoading" class="plan-grid">
          <el-empty v-if="!packagesLoading && packages.length === 0" description="暂无套餐" />
          <el-card v-for="item in packages" :key="item.id" class="plan-card" shadow="hover">
            <div class="plan-head">
              <span class="plan-name">{{ item.name }}</span>
              <el-tag v-if="item.recommended" size="small" type="danger" effect="plain">推荐</el-tag>
            </div>
            <div class="plan-price">
              <strong>{{ formatMoney(item.price_cent) }}</strong>
              <span v-if="item.original_price_cent" class="plan-origin">{{ formatMoney(item.original_price_cent) }}</span>
              <span class="plan-duration">/ {{ item.duration_days }} 天</span>
            </div>
            <div v-if="item.description" class="plan-desc">{{ item.description }}</div>
            <div class="plan-quota">
              <el-tag v-for="part in quotaParts(item.quota)" :key="part" size="small" effect="plain" type="info">
                {{ part }}
              </el-tag>
              <span v-if="quotaParts(item.quota).length === 0" class="plan-none">配额不限</span>
            </div>
            <ul v-if="item.features?.length" class="plan-features">
              <li v-for="feature in item.features" :key="feature">{{ feature }}</li>
            </ul>
            <div class="plan-foot">
              <span class="mono">#{{ item.id }} · {{ item.code }}</span>
            </div>
          </el-card>
        </div>
      </el-tab-pane>

      <el-tab-pane v-if="canSubscriptions" label="企业订阅" name="subscriptions">
        <div class="filters">
          <el-input
            v-model.number="companyId"
            placeholder="企业 ID"
            clearable
            style="width: 160px"
            @keyup.enter="search"
          />
          <el-select v-model="status" placeholder="订阅状态" clearable style="width: 150px" @change="search">
            <el-option v-for="(meta, key) in SUBSCRIPTION_STATUS" :key="key" :label="meta.label" :value="key" />
          </el-select>
          <el-button type="primary" @click="search">查询</el-button>
          <el-button v-if="canRenew" type="success" @click="openRenew()">代企业续费</el-button>
        </div>

        <DataTable skeleton
          :rows="rows"
          :columns="columns"
          :loading="loading"
          :error="error"
          :total="total"
          :page="page"
          :page-size="pageSize"
          :action-width="200"
          @update:page="setPage"
          @update:page-size="setPageSize"
          @retry="load"
        >
          <template #cell-company_name="{ row }">{{ row.company_name || `#${row.company_id}` }}</template>
          <template #cell-status="{ row }">
            <StatusTag :value="row.status" :dict="SUBSCRIPTION_STATUS" />
          </template>
          <template #cell-start_at="{ row }">{{ formatDateTime(row.start_at) }}</template>
          <template #cell-end_at="{ row }">{{ formatDateTime(row.end_at) }}</template>
          <template #cell-days_left="{ row }">
            <el-tag v-if="row.status === 'active'" size="small" :type="row.days_left != null && row.days_left <= 7 ? 'warning' : 'success'" effect="light">
              {{ row.days_left != null ? `${row.days_left} 天` : '—' }}
            </el-tag>
            <span v-else>—</span>
          </template>
          <template #cell-quota="{ row }">
            <span class="quota-text">{{ quotaUsageSummary(row) }}</span>
          </template>
          <template v-if="canCancel || canRenew" #actions="{ row }">
            <el-button
              v-if="canRenew"
              link
              type="primary"
              @click="openRenew(row)"
            >
              续费
            </el-button>
            <el-button
              v-if="canCancel && row.status === 'active'"
              link
              type="danger"
              :loading="cancelling === row.id"
              @click="cancelSubscription(row)"
            >
              取消订阅
            </el-button>
            <span v-if="!canRenew && !(canCancel && row.status === 'active')" class="action-none">—</span>
          </template>
        </DataTable>
      </el-tab-pane>
    </el-tabs>

    <el-dialog v-model="renewOpen" title="代企业续费" width="520px">
      <el-form label-width="90px">
        <el-form-item label="企业 ID" required>
          <el-input-number v-model="renewForm.companyId" :min="1" :controls="false" style="width: 220px" />
        </el-form-item>
        <el-form-item label="套餐" required>
          <el-select v-model="renewForm.packageId" placeholder="选择套餐" style="width: 100%">
            <el-option
              v-for="item in packages"
              :key="item.id"
              :label="`${item.name} · ${formatMoney(item.price_cent)} / ${item.duration_days} 天`"
              :value="item.id"
            />
          </el-select>
        </el-form-item>
        <el-form-item label="收款备注">
          <el-input
            v-model="renewForm.remark"
            type="textarea"
            :rows="2"
            maxlength="255"
            show-word-limit
            placeholder="线下收款凭证，如对公转账流水号、合同编号"
          />
        </el-form-item>
        <el-alert
          type="info"
          :closable="false"
          show-icon
          title="提交后立即记为线下已支付并开通订阅；企业已有生效订阅时，新一期从原到期日顺延。"
        />
      </el-form>
      <template #footer>
        <el-button @click="renewOpen = false">取消</el-button>
        <el-button type="primary" :loading="renewing" @click="submitRenew">确认开通</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.mb {
  margin-bottom: 12px;
}

.plan-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(280px, 1fr));
  gap: 16px;
  min-height: 120px;
}

.plan-card {
  display: flex;
  flex-direction: column;
}

.plan-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 8px;
}

.plan-name {
  font-size: 16px;
  font-weight: 600;
}

.plan-price {
  margin-top: 10px;
  display: flex;
  align-items: baseline;
  gap: 6px;
}

.plan-price strong {
  font-size: 22px;
  color: var(--el-color-primary);
}

.plan-origin {
  color: var(--el-text-color-secondary);
  text-decoration: line-through;
  font-size: 13px;
}

.plan-duration {
  color: var(--el-text-color-secondary);
  font-size: 13px;
}

.plan-desc {
  margin-top: 8px;
  color: var(--el-text-color-regular);
  font-size: 13px;
}

.plan-quota {
  margin-top: 10px;
  display: flex;
  flex-wrap: wrap;
  gap: 6px;
}

.plan-none {
  color: var(--el-text-color-secondary);
  font-size: 13px;
}

.plan-features {
  margin: 10px 0 0;
  padding-left: 18px;
  color: var(--el-text-color-regular);
  font-size: 13px;
  line-height: 1.9;
}

.plan-foot {
  margin-top: auto;
  padding-top: 12px;
  color: var(--el-text-color-secondary);
  font-size: 12px;
}

.quota-text {
  font-size: 13px;
  color: var(--el-text-color-regular);
}

.action-none {
  color: var(--el-text-color-placeholder);
}
</style>
