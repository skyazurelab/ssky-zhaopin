<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  platformCancelSubscription,
  platformCreateDomain,
  platformCreateImpersonation,
  platformDeleteDomain,
  platformDisableTenant,
  platformEnableTenant,
  platformGetQuotas,
  platformGetTenant,
  platformGetWechatConfig,
  platformGrantSubscription,
  platformListDomains,
  platformListImpersonations,
  platformListPackages,
  platformListSubscriptions,
  platformRevokeImpersonation,
  platformSetPrimaryDomain,
  platformUpdateQuotas,
  platformUpdateTenant,
  platformUpdateWechatConfig,
  platformVerifyDomain,
  platformVerifyWechatConfig,
  type Domain,
  type Impersonation,
  type ImpersonationCreateResult,
  type PackageTemplate,
  type PlatformQuotaItem,
  type PlatformSubscription,
  type QuotaResource,
  type Tenant,
  type WechatConfig,
  type WechatVerifyResult
} from '@recruit/sdk'
import { platformClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import StatusTag from '@/components/StatusTag.vue'
import TraceId from '@/components/TraceId.vue'
import PermissionButton from '@/components/PermissionButton.vue'
import { TENANT_STATUS } from '@/dict/status'
import { formatDate, formatDateTime, formatMoney } from '@/utils/format'
import { errorMessage, errorTraceId } from '@/utils/error'

const route = useRoute()
const router = useRouter()
const tenantId = Number(route.params.id)
const tab = ref('profile')

const tenant = ref<Tenant | null>(null)
const loading = ref(false)
const errorText = ref('')
const trace = ref('')
const acting = ref(false)

const domains = ref<Domain[]>([])
const quotas = ref<PlatformQuotaItem[]>([])
const subscriptions = ref<PlatformSubscription[]>([])
const wechat = ref<WechatConfig | null>(null)
const impersonations = ref<Impersonation[]>([])
const packages = ref<PackageTemplate[]>([])

const RESOURCE_LABEL: Record<string, string> = {
  job_post: '职位发布',
  resume_view: '简历查看',
  boost: '职位刷新',
  member: '子账号',
  storage_mb: '存储空间（MB）'
}

const DOMAIN_STATUS: Record<string, { label: string; tone: string }> = {
  pending: { label: '待校验', tone: 'warning' },
  verified: { label: '已生效', tone: 'success' },
  failed: { label: '校验失败', tone: 'danger' }
}

const IMPERSONATION_STATUS: Record<string, { label: string; tone: string }> = {
  issued: { label: '已签发', tone: 'warning' },
  used: { label: '已使用', tone: 'success' },
  revoked: { label: '已吊销', tone: 'info' },
  expired: { label: '已过期', tone: 'info' }
}

const SUBSCRIPTION_STATUS: Record<string, { label: string; tone: string }> = {
  active: { label: '生效中', tone: 'success' },
  expired: { label: '已过期', tone: 'info' },
  cancelled: { label: '已取消', tone: 'info' }
}

const canDisable = computed(() => tenant.value && tenant.value.status !== 'disabled')

async function load() {
  loading.value = true
  errorText.value = ''
  try {
    tenant.value = await platformGetTenant(platformClient, { id: tenantId })
  } catch (error) {
    errorText.value = errorMessage(error)
    trace.value = errorTraceId(error)
  } finally {
    loading.value = false
  }
}

/* ---------------- 资料 ---------------- */
const profileDialog = reactive({ open: false, saving: false })
const profileForm = reactive({ name: '', contactName: '', contactPhone: '', remark: '' })

function openProfile() {
  if (!tenant.value) return
  profileForm.name = tenant.value.name
  profileForm.contactName = tenant.value.contact_name ?? ''
  profileForm.contactPhone = tenant.value.contact_phone ?? ''
  profileForm.remark = tenant.value.remark ?? ''
  profileDialog.open = true
}

async function saveProfile() {
  if (!profileForm.name.trim()) {
    ElMessage.warning('请填写租户名称')
    return
  }
  profileDialog.saving = true
  try {
    await platformUpdateTenant(platformClient, {
      id: tenantId,
      body: {
        name: profileForm.name.trim(),
        contact_name: profileForm.contactName.trim() || null,
        contact_phone: profileForm.contactPhone.trim() || null,
        remark: profileForm.remark.trim() || null
      }
    })
    ElMessage.success('已保存')
    profileDialog.open = false
    await load()
  } catch (error) {
    ElMessage.error(errorMessage(error))
  } finally {
    profileDialog.saving = false
  }
}

async function toggleTenant() {
  if (!tenant.value) return
  acting.value = true
  try {
    if (canDisable.value) {
      const result = await ElMessageBox.prompt(`停用后租户「${tenant.value.name}」所有账号与域名立即失效，请填写原因`, '停用租户', {
        inputValidator: (value) => (value && value.trim().length >= 5) || '原因至少 5 个字'
      })
      await platformDisableTenant(platformClient, { id: tenantId, body: { reason: result.value } })
      ElMessage.success('租户已停用')
    } else {
      await ElMessageBox.confirm('确认恢复该租户？恢复后账号与域名立即可以访问。', '恢复租户', { type: 'warning' })
      await platformEnableTenant(platformClient, { id: tenantId })
      ElMessage.success('租户已恢复')
    }
    await load()
  } catch (error) {
    if (error !== 'cancel' && error !== 'close') ElMessage.error(errorMessage(error))
  } finally {
    acting.value = false
  }
}

/* ---------------- 域名 ---------------- */
const domainDialog = reactive({ open: false, saving: false, host: '', primary: false })

async function loadDomains() {
  try {
    const result = await platformListDomains(platformClient, { tenant_id: tenantId })
    domains.value = result.list ?? []
  } catch (error) {
    ElMessage.error(errorMessage(error))
  }
}

async function createDomain() {
  if (!domainDialog.host.trim()) {
    ElMessage.warning('请填写域名')
    return
  }
  domainDialog.saving = true
  try {
    await platformCreateDomain(platformClient, {
      tenant_id: tenantId,
      body: { host: domainDialog.host.trim(), is_primary: domainDialog.primary }
    })
    ElMessage.success('域名已添加，请按提示配置 DNS 后校验')
    domainDialog.open = false
    await loadDomains()
  } catch (error) {
    ElMessage.error(errorMessage(error))
  } finally {
    domainDialog.saving = false
  }
}

async function verifyDomain(row: Domain) {
  try {
    await platformVerifyDomain(platformClient, { id: row.id })
    ElMessage.success('校验通过')
    await loadDomains()
  } catch (error) {
    ElMessage.error(errorMessage(error))
  }
}

async function setPrimary(row: Domain) {
  try {
    await platformSetPrimaryDomain(platformClient, { id: row.id })
    ElMessage.success('已设为主域名')
    await loadDomains()
  } catch (error) {
    ElMessage.error(errorMessage(error))
  }
}

async function removeDomain(row: Domain) {
  try {
    await ElMessageBox.confirm(`确认删除域名「${row.host}」？`, '删除域名', { type: 'warning' })
  } catch {
    return
  }
  try {
    await platformDeleteDomain(platformClient, { id: row.id })
    ElMessage.success('已删除')
    await loadDomains()
  } catch (error) {
    ElMessage.error(errorMessage(error))
  }
}

/* ---------------- 配额 ---------------- */
const quotaEdit = ref<{ resource: QuotaResource; limit: number }[]>([])
const quotaReason = ref('')
const quotaSaving = ref(false)

async function loadQuotas() {
  try {
    const result = await platformGetQuotas(platformClient, { tenant_id: tenantId })
    quotas.value = result.list ?? []
    quotaEdit.value = quotas.value.map((item) => ({ resource: item.resource, limit: Number(item.limit ?? 0) }))
  } catch (error) {
    ElMessage.error(errorMessage(error))
  }
}

async function saveQuotas() {
  quotaSaving.value = true
  try {
    const result = await platformUpdateQuotas(platformClient, {
      tenant_id: tenantId,
      body: {
        mode: 'override',
        items: quotaEdit.value.map((item) => ({ resource: item.resource, limit: Number(item.limit) || 0 })),
        reason: quotaReason.value.trim() || undefined
      }
    })
    quotas.value = result.list ?? quotas.value
    ElMessage.success('配额已更新')
  } catch (error) {
    ElMessage.error(errorMessage(error))
  } finally {
    quotaSaving.value = false
  }
}

/* ---------------- 订阅 ---------------- */
const grantDialog = reactive({ open: false, saving: false, packageId: undefined as number | undefined, days: undefined as number | undefined, remark: '' })

async function loadSubscriptions() {
  try {
    const result = await platformListSubscriptions(platformClient, { tenant_id: tenantId, query: { page: 1, page_size: 50 } })
    subscriptions.value = result.list ?? []
  } catch (error) {
    ElMessage.error(errorMessage(error))
  }
}

async function grantSubscription() {
  if (!grantDialog.packageId) {
    ElMessage.warning('请选择套餐')
    return
  }
  grantDialog.saving = true
  try {
    await platformGrantSubscription(platformClient, {
      tenant_id: tenantId,
      body: {
        package_id: grantDialog.packageId,
        duration_days: grantDialog.days,
        remark: grantDialog.remark.trim() || undefined
      }
    })
    ElMessage.success('订阅已开通')
    grantDialog.open = false
    await loadSubscriptions()
  } catch (error) {
    ElMessage.error(errorMessage(error))
  } finally {
    grantDialog.saving = false
  }
}

async function cancelSubscription(row: PlatformSubscription) {
  let reason = ''
  try {
    const result = await ElMessageBox.prompt(`取消订阅「${row.package_name}」，请填写原因`, '取消订阅', {
      inputValidator: (value) => (value && value.trim().length >= 3) || '原因至少 3 个字'
    })
    reason = result.value
  } catch {
    return
  }
  try {
    await platformCancelSubscription(platformClient, { id: row.id, body: { reason } })
    ElMessage.success('订阅已取消')
    await loadSubscriptions()
  } catch (error) {
    ElMessage.error(errorMessage(error))
  }
}

/* ---------------- 微信 ---------------- */
const wechatForm = reactive({ officialAppId: '', officialSecret: '', miniAppId: '', miniSecret: '' })
const wechatSaving = ref(false)
const wechatVerifyResult = ref<WechatVerifyResult | null>(null)

async function loadWechat() {
  try {
    wechat.value = await platformGetWechatConfig(platformClient, { tenant_id: tenantId })
    wechatForm.officialAppId = wechat.value.official_account?.app_id ?? ''
    wechatForm.miniAppId = wechat.value.mini_program?.app_id ?? ''
    wechatForm.officialSecret = ''
    wechatForm.miniSecret = ''
  } catch (error) {
    ElMessage.error(errorMessage(error))
  }
}

async function saveWechat() {
  wechatSaving.value = true
  try {
    const body: Record<string, { app_id?: string; app_secret?: string }> = {}
    if (wechatForm.officialAppId || wechatForm.officialSecret) {
      body.official_account = {
        app_id: wechatForm.officialAppId.trim() || undefined,
        app_secret: wechatForm.officialSecret.trim() || undefined
      }
    }
    if (wechatForm.miniAppId || wechatForm.miniSecret) {
      body.mini_program = {
        app_id: wechatForm.miniAppId.trim() || undefined,
        app_secret: wechatForm.miniSecret.trim() || undefined
      }
    }
    wechat.value = await platformUpdateWechatConfig(platformClient, { tenant_id: tenantId, body: body as any })
    wechatForm.officialSecret = ''
    wechatForm.miniSecret = ''
    ElMessage.success('微信配置已保存')
  } catch (error) {
    ElMessage.error(errorMessage(error))
  } finally {
    wechatSaving.value = false
  }
}

async function verifyWechat() {
  try {
    wechatVerifyResult.value = await platformVerifyWechatConfig(platformClient, { tenant_id: tenantId })
  } catch (error) {
    ElMessage.error(errorMessage(error))
  }
}

/* ---------------- 代登录 ---------------- */
const impersonateDialog = reactive({ open: false, saving: false, reason: '', target: 'admin' as 'admin' | 'company' })
const impersonateResult = ref<ImpersonationCreateResult | null>(null)

/** 后端返回的 login_url 指向 API 域（直接打开只会返回 JSON），这里换成前端落地页 */
const impersonatePageUrl = computed(() =>
  impersonateResult.value
    ? `${window.location.origin}/auth/impersonate?ticket=${encodeURIComponent(impersonateResult.value.ticket)}`
    : ''
)

async function loadImpersonations() {
  try {
    const result = await platformListImpersonations(platformClient, { query: { tenant_id: tenantId, page: 1, page_size: 50 } })
    impersonations.value = result.list ?? []
  } catch (error) {
    ElMessage.error(errorMessage(error))
  }
}

async function issueImpersonation() {
  if (impersonateDialog.reason.trim().length < 5) {
    ElMessage.warning('请填写至少 5 个字的原因')
    return
  }
  impersonateDialog.saving = true
  try {
    impersonateResult.value = await platformCreateImpersonation(platformClient, {
      tenant_id: tenantId,
      body: { reason: impersonateDialog.reason.trim(), target: impersonateDialog.target }
    })
    impersonateDialog.open = false
    impersonateDialog.reason = ''
    await loadImpersonations()
  } catch (error) {
    ElMessage.error(errorMessage(error))
  } finally {
    impersonateDialog.saving = false
  }
}

async function revokeImpersonation(row: Impersonation) {
  try {
    await ElMessageBox.confirm('确认吊销该票据？吊销后链接立即失效。', '吊销票据', { type: 'warning' })
  } catch {
    return
  }
  try {
    await platformRevokeImpersonation(platformClient, { id: row.id })
    ElMessage.success('已吊销')
    await loadImpersonations()
  } catch (error) {
    ElMessage.error(errorMessage(error))
  }
}

function onTabChange(name: string | number) {
  if (name === 'domains') loadDomains()
  if (name === 'quotas') loadQuotas()
  if (name === 'subscriptions') loadSubscriptions()
  if (name === 'wechat') loadWechat()
  if (name === 'impersonation') loadImpersonations()
}

onMounted(async () => {
  await load()
  await loadDomains()
  try {
    const result = await platformListPackages(platformClient, { query: { status: 'enabled', page: 1, page_size: 100 } })
    packages.value = result.list ?? []
  } catch {
    packages.value = []
  }
})
</script>

<template>
  <div class="page" v-loading="loading">
    <PageHeader :title="tenant?.name || `租户 ${tenantId}`" :description="tenant ? `编码 ${tenant.code} · 到期 ${formatDate(tenant.subscription_end_at)}` : ''">
      <el-button @click="router.push('/platform/tenants')">返回列表</el-button>
      <PermissionButton code="platform_tenant.update" @click="openProfile">编辑资料</PermissionButton>
      <PermissionButton code="platform_tenant.disable" :type="canDisable ? 'danger' : 'success'" plain :disabled="acting" @click="toggleTenant">
        {{ canDisable ? '停用租户' : '恢复租户' }}
      </PermissionButton>
    </PageHeader>

    <el-alert v-if="errorText" type="error" show-icon :closable="false" :title="errorText">
      <template #default><TraceId :value="trace" /></template>
    </el-alert>

    <template v-if="tenant">
      <div class="panel">
        <dl class="detail-grid">
          <div class="detail-item"><dt>状态</dt><dd><StatusTag :value="tenant.status" :dict="TENANT_STATUS" /></dd></div>
          <div class="detail-item"><dt>主域名</dt><dd>{{ tenant.primary_domain || '—' }}</dd></div>
          <div class="detail-item"><dt>套餐</dt><dd>{{ tenant.package_name || '未开通' }}</dd></div>
          <div class="detail-item"><dt>订阅状态</dt><dd>{{ tenant.subscription_status || '—' }}</dd></div>
          <div class="detail-item"><dt>管理员 / 企业 / 用户</dt><dd>{{ tenant.admin_count ?? 0 }} / {{ tenant.company_count ?? 0 }} / {{ tenant.user_count ?? 0 }}</dd></div>
          <div class="detail-item"><dt>联系人</dt><dd>{{ tenant.contact_name || '—' }} {{ tenant.contact_phone || '' }}</dd></div>
          <div class="detail-item"><dt>开通时间</dt><dd>{{ formatDateTime(tenant.created_at) }}</dd></div>
          <div class="detail-item"><dt>停用原因</dt><dd>{{ tenant.disabled_reason || '—' }}</dd></div>
        </dl>
      </div>

      <div class="panel mt">
        <el-tabs v-model="tab" @tab-change="onTabChange">
          <!-- 资料 -->
          <el-tab-pane label="资料" name="profile">
            <pre class="text">{{ tenant.remark || '暂无备注' }}</pre>
          </el-tab-pane>

          <!-- 域名 -->
          <el-tab-pane label="域名" name="domains">
            <div class="filters">
              <PermissionButton code="platform_domain.create" type="primary" @click="domainDialog.open = true">新增域名</PermissionButton>
              <el-button @click="loadDomains">刷新</el-button>
            </div>
            <el-table :data="domains" border stripe size="small">
              <el-table-column prop="host" label="域名" min-width="200" />
              <el-table-column label="类型" width="110">
                <template #default="{ row }">{{ row.type === 'custom' ? '自定义' : '子域名' }}</template>
              </el-table-column>
              <el-table-column label="状态" width="110">
                <template #default="{ row }"><StatusTag :value="row.status" :dict="DOMAIN_STATUS as any" /></template>
              </el-table-column>
              <el-table-column label="主域名" width="90">
                <template #default="{ row }"><el-tag v-if="row.is_primary" size="small" type="success">主</el-tag><span v-else>—</span></template>
              </el-table-column>
              <el-table-column label="DNS 记录" min-width="220">
                <template #default="{ row }">
                  <span v-if="row.dns_record" class="mono">{{ row.dns_record.type }} {{ row.dns_record.name }} → {{ row.dns_record.value }}</span>
                  <span v-else>—</span>
                </template>
              </el-table-column>
              <el-table-column label="最近校验" width="160">
                <template #default="{ row }">{{ formatDateTime(row.last_checked_at) }}</template>
              </el-table-column>
              <el-table-column label="操作" width="220" fixed="right">
                <template #default="{ row }">
                  <PermissionButton code="platform_domain.verify" link type="primary" @click="verifyDomain(row)">校验</PermissionButton>
                  <PermissionButton code="platform_domain.primary" link type="primary" :disabled="row.is_primary" @click="setPrimary(row)">设为主域名</PermissionButton>
                  <PermissionButton code="platform_domain.create" link type="danger" :disabled="row.is_primary" @click="removeDomain(row)">删除</PermissionButton>
                </template>
              </el-table-column>
            </el-table>
          </el-tab-pane>

          <!-- 配额 -->
          <el-tab-pane label="配额" name="quotas">
            <el-table :data="quotaEdit" border stripe size="small">
              <el-table-column label="资源" width="180">
                <template #default="{ row }">{{ RESOURCE_LABEL[row.resource] || row.resource }}</template>
              </el-table-column>
              <el-table-column label="上限" width="200">
                <template #default="{ row }"><el-input-number v-model="row.limit" :min="0" :max="1000000" size="small" /></template>
              </el-table-column>
              <el-table-column label="已用" width="120">
                <template #default="{ row }">{{ quotas.find((item) => item.resource === row.resource)?.used ?? 0 }}</template>
              </el-table-column>
            </el-table>
            <div class="filters mt8">
              <el-input v-model="quotaReason" placeholder="调整原因（写入审计）" style="width: 300px" />
              <PermissionButton code="platform_quota.update" type="primary" :loading="quotaSaving" @click="saveQuotas">保存配额</PermissionButton>
              <el-button @click="loadQuotas">重新加载</el-button>
            </div>
            <div class="muted">覆盖模式：提交后以上限为准，0 表示不允许使用。</div>
          </el-tab-pane>

          <!-- 订阅 -->
          <el-tab-pane label="订阅" name="subscriptions">
            <div class="filters">
              <PermissionButton
                code="platform_subscription"
                type="primary"
                @click="grantDialog.open = true"
              >
                开通 / 赠送订阅
              </PermissionButton>
              <el-button @click="loadSubscriptions">刷新</el-button>
            </div>
            <el-table :data="subscriptions" border stripe size="small">
              <el-table-column prop="id" label="ID" width="70" />
              <el-table-column prop="package_name" label="套餐" min-width="140" />
              <el-table-column label="状态" width="100">
                <template #default="{ row }"><StatusTag :value="row.status" :dict="SUBSCRIPTION_STATUS as any" /></template>
              </el-table-column>
              <el-table-column label="生效区间" min-width="220">
                <template #default="{ row }">{{ formatDate(row.start_at) }} ~ {{ formatDate(row.end_at) }}</template>
              </el-table-column>
              <el-table-column label="金额" width="120">
                <template #default="{ row }">{{ formatMoney(row.amount_cent) }}</template>
              </el-table-column>
              <el-table-column label="来源" width="100">
                <template #default="{ row }">{{ row.source || '—' }}</template>
              </el-table-column>
              <el-table-column label="操作" width="100" fixed="right">
                <template #default="{ row }">
                  <PermissionButton
                    code="platform_subscription.cancel"
                    link
                    type="danger"
                    :disabled="row.status !== 'active'"
                    @click="cancelSubscription(row)"
                  >
                    取消
                  </PermissionButton>
                </template>
              </el-table-column>
            </el-table>
          </el-tab-pane>

          <!-- 微信 -->
          <el-tab-pane label="微信" name="wechat">
            <el-form label-width="140px" style="max-width: 720px">
              <el-divider content-position="left">公众号</el-divider>
              <el-form-item label="AppID"><el-input v-model="wechatForm.officialAppId" placeholder="公众号 AppID" /></el-form-item>
              <el-form-item label="AppSecret">
                <el-input v-model="wechatForm.officialSecret" show-password placeholder="只写不读，留空表示不修改" />
              </el-form-item>
              <el-form-item label="当前状态">
                <span class="muted">
                  {{ wechat?.official_account?.app_id ? `已配置 ${wechat.official_account.app_id}` : '未配置' }}
                  · 校验时间 {{ formatDateTime(wechat?.official_account?.verified_at) }}
                </span>
              </el-form-item>
              <el-divider content-position="left">小程序</el-divider>
              <el-form-item label="AppID"><el-input v-model="wechatForm.miniAppId" placeholder="小程序 AppID" /></el-form-item>
              <el-form-item label="AppSecret">
                <el-input v-model="wechatForm.miniSecret" show-password placeholder="只写不读，留空表示不修改" />
              </el-form-item>
              <el-form-item label="当前状态">
                <span class="muted">
                  {{ wechat?.mini_program?.app_id ? `已配置 ${wechat.mini_program.app_id}` : '未配置' }}
                  · 校验时间 {{ formatDateTime(wechat?.mini_program?.verified_at) }}
                </span>
              </el-form-item>
              <el-form-item>
                <PermissionButton code="platform_wechat.update" type="primary" :loading="wechatSaving" @click="saveWechat">保存配置</PermissionButton>
                <PermissionButton code="platform_wechat.verify" class="ml8" @click="verifyWechat">联通性校验</PermissionButton>
              </el-form-item>
              <el-alert
                v-if="wechatVerifyResult"
                :type="wechatVerifyResult.official_account?.ok && wechatVerifyResult.mini_program?.ok ? 'success' : 'warning'"
                :closable="false"
                show-icon
                :title="`公众号：${wechatVerifyResult.official_account?.ok ? '正常' : wechatVerifyResult.official_account?.error || '未配置'}；小程序：${wechatVerifyResult.mini_program?.ok ? '正常' : wechatVerifyResult.mini_program?.error || '未配置'}`"
              />
            </el-form>
          </el-tab-pane>

          <!-- 代登录 -->
          <el-tab-pane label="代登录" name="impersonation">
            <el-alert
              type="info"
              :closable="false"
              show-icon
              title="代登录签发的会话为只读，有效期 5 分钟；每次签发都会记录原因与操作人。"
              class="mb12"
            />
            <div class="filters">
              <PermissionButton code="platform_impersonation.issue" type="primary" @click="impersonateDialog.open = true">
                签发进入票据
              </PermissionButton>
              <el-button @click="loadImpersonations">刷新</el-button>
            </div>
            <el-table :data="impersonations" border stripe size="small">
              <el-table-column prop="id" label="ID" width="70" />
              <el-table-column label="目标" width="110">
                <template #default="{ row }">{{ row.target === 'company' ? '企业端' : '租户后台' }}</template>
              </el-table-column>
              <el-table-column label="状态" width="110">
                <template #default="{ row }"><StatusTag :value="row.status" :dict="IMPERSONATION_STATUS as any" /></template>
              </el-table-column>
              <el-table-column prop="reason" label="原因" min-width="200" show-overflow-tooltip />
              <el-table-column label="操作人" width="130">
                <template #default="{ row }">{{ row.operator?.nickname || '—' }}</template>
              </el-table-column>
              <el-table-column label="过期时间" width="160">
                <template #default="{ row }">{{ formatDateTime(row.expires_at) }}</template>
              </el-table-column>
              <el-table-column label="操作" width="90" fixed="right">
                <template #default="{ row }">
                  <PermissionButton
                    code="platform_impersonation.revoke"
                    link
                    type="danger"
                    :disabled="row.status !== 'issued'"
                    @click="revokeImpersonation(row)"
                  >
                    吊销
                  </PermissionButton>
                </template>
              </el-table-column>
            </el-table>
          </el-tab-pane>
        </el-tabs>
      </div>
    </template>

    <el-dialog v-model="profileDialog.open" title="编辑租户资料" width="520px">
      <el-form label-width="96px">
        <el-form-item label="租户名称" required><el-input v-model="profileForm.name" maxlength="64" /></el-form-item>
        <el-form-item label="联系人"><el-input v-model="profileForm.contactName" maxlength="32" /></el-form-item>
        <el-form-item label="联系电话"><el-input v-model="profileForm.contactPhone" maxlength="20" /></el-form-item>
        <el-form-item label="备注"><el-input v-model="profileForm.remark" type="textarea" :rows="3" maxlength="200" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="profileDialog.open = false">取消</el-button>
        <el-button type="primary" :loading="profileDialog.saving" @click="saveProfile">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="domainDialog.open" title="新增域名" width="480px">
      <el-form label-width="96px">
        <el-form-item label="域名" required>
          <el-input v-model="domainDialog.host" placeholder="如 hr.example.com" @keyup.enter="createDomain" />
        </el-form-item>
        <el-form-item label="设为主域名"><el-switch v-model="domainDialog.primary" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="domainDialog.open = false">取消</el-button>
        <el-button type="primary" :loading="domainDialog.saving" @click="createDomain">添加</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="grantDialog.open" title="开通 / 赠送订阅" width="500px">
      <el-form label-width="96px">
        <el-form-item label="套餐" required>
          <el-select v-model="grantDialog.packageId" style="width: 260px" placeholder="选择套餐">
            <el-option v-for="item in packages" :key="item.id" :label="`${item.name}（${item.duration_days} 天 / ${formatMoney(item.price_cent)}）`" :value="item.id" />
          </el-select>
        </el-form-item>
        <el-form-item label="时长（天）">
          <el-input-number v-model="grantDialog.days" :min="1" :max="3650" placeholder="默认按套餐时长" />
        </el-form-item>
        <el-form-item label="备注"><el-input v-model="grantDialog.remark" maxlength="120" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="grantDialog.open = false">取消</el-button>
        <el-button type="primary" :loading="grantDialog.saving" @click="grantSubscription">确认开通</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="impersonateDialog.open" title="签发代登录票据" width="480px">
      <el-form label-width="96px">
        <el-form-item label="登录目标">
          <el-radio-group v-model="impersonateDialog.target">
            <el-radio-button value="admin">租户后台</el-radio-button>
            <el-radio-button value="company">企业端</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="原因" required>
          <el-input v-model="impersonateDialog.reason" type="textarea" :rows="3" maxlength="200" placeholder="至少 5 个字，将写入平台审计" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="impersonateDialog.open = false">取消</el-button>
        <el-button type="primary" :loading="impersonateDialog.saving" @click="issueImpersonation">签发</el-button>
      </template>
    </el-dialog>

    <el-dialog :model-value="Boolean(impersonateResult)" title="票据已签发" width="540px" @update:model-value="impersonateResult = null">
      <template v-if="impersonateResult">
        <el-alert type="warning" :closable="false" show-icon title="链接含一次性票据，5 分钟内有效，请勿外传" />
        <dl class="detail-grid mt12">
          <div class="detail-item"><dt>登录链接</dt><dd class="mono break">{{ impersonatePageUrl }}</dd></div>
          <div class="detail-item"><dt>票据</dt><dd class="mono break">{{ impersonateResult.ticket }}</dd></div>
          <div class="detail-item"><dt>过期时间</dt><dd>{{ formatDateTime(impersonateResult.expires_at) }}</dd></div>
        </dl>
        <el-link :href="impersonatePageUrl" target="_blank" type="primary" class="mt12">在新标签页打开（只读）</el-link>
      </template>
      <template #footer>
        <el-button type="primary" @click="impersonateResult = null">关闭</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.mt {
  margin-top: 12px;
}

.mt8 {
  margin-top: 8px;
}

.mt12 {
  margin-top: 12px;
}

.ml8 {
  margin-left: 8px;
}

.mb12 {
  margin-bottom: 12px;
}

.text {
  white-space: pre-wrap;
  font-family: inherit;
  color: var(--app-text-sub);
  margin: 0;
}

.break {
  word-break: break-all;
}
</style>
