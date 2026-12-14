<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { platformCreateTenant, platformListPackages, platformListTenants, type PackageTemplate, type TenantCreateResult } from '@recruit/sdk'
import { platformClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import DataTable, { type TableColumn } from '@/components/DataTable.vue'
import StatusTag from '@/components/StatusTag.vue'
import PermissionButton from '@/components/PermissionButton.vue'
import { useTable } from '@/composables/useTable'
import { TENANT_STATUS } from '@/dict/status'
import { formatDate, formatDateTime } from '@/utils/format'
import { errorMessage } from '@/utils/error'

const router = useRouter()
const keyword = ref('')
const status = ref('')
const packages = ref<PackageTemplate[]>([])

const columns: TableColumn[] = [
  { prop: 'id', label: 'ID', width: 70 },
  { prop: 'code', label: '租户编码', width: 140 },
  { prop: 'name', label: '租户名称', minWidth: 180 },
  { prop: 'status', label: '状态', width: 110 },
  { prop: 'package_name', label: '套餐', width: 130 },
  { prop: 'subscription_end_at', label: '到期日', width: 120 },
  { prop: 'primary_domain', label: '主域名', minWidth: 180 },
  { prop: 'counts', label: '管理员/企业/用户', width: 160 },
  { prop: 'created_at', label: '开通时间', width: 160 }
]

const { rows, total, page, pageSize, loading, error, load, reload, setPage, setPageSize } = useTable<any>(
  (query) =>
    platformListTenants(platformClient, {
      query: { keyword: keyword.value || undefined, status: (status.value || undefined) as any, ...query }
    }),
  { immediate: false }
)

const dialog = reactive({ open: false, saving: false })
const form = reactive({
  name: '',
  code: '',
  contactName: '',
  contactPhone: '',
  adminName: '',
  adminPhone: '',
  adminPassword: '',
  packageId: undefined as number | undefined
})
const created = ref<TenantCreateResult | null>(null)

function openCreate() {
  form.name = ''
  form.code = ''
  form.contactName = ''
  form.contactPhone = ''
  form.adminName = ''
  form.adminPhone = ''
  form.adminPassword = ''
  form.packageId = undefined
  dialog.open = true
}

function resetFilters() {
  keyword.value = ''
  status.value = ''
  reload()
}

async function createTenant() {
  if (!form.name.trim() || !form.code.trim()) {
    ElMessage.warning('请填写租户名称与编码')
    return
  }
  if (!form.adminName.trim() || !form.adminPhone.trim()) {
    ElMessage.warning('请填写初始管理员姓名与手机号')
    return
  }
  dialog.saving = true
  try {
    const result = await platformCreateTenant(platformClient, {
      body: {
        name: form.name.trim(),
        code: form.code.trim(),
        contact_name: form.contactName.trim() || undefined,
        contact_phone: form.contactPhone.trim() || undefined,
        admin_name: form.adminName.trim(),
        admin_phone: form.adminPhone.trim(),
        admin_password: form.adminPassword.trim() || undefined,
        package_id: form.packageId
      }
    })
    created.value = result
    dialog.open = false
    ElMessage.success('租户已开通')
    await load()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    dialog.saving = false
  }
}

onMounted(async () => {
  await load()
  try {
    const result = await platformListPackages(platformClient, { query: { status: 'enabled', page: 1, page_size: 100 } })
    packages.value = result.list ?? []
  } catch {
    packages.value = []
  }
})
</script>

<template>
  <div class="page">
    <PageHeader title="租户管理" description="开通、停用租户，并维护域名、套餐、配额与代登录">
      <PermissionButton code="platform_tenant.create" type="primary" @click="openCreate">开通租户</PermissionButton>
    </PageHeader>

    <div class="panel">
      <div class="filters">
        <el-input v-model="keyword" placeholder="租户名称 / 编码 / 域名" clearable style="width: 240px" @keyup.enter="reload" />
        <el-select v-model="status" placeholder="状态" clearable style="width: 150px">
          <el-option v-for="(meta, value) in TENANT_STATUS" :key="value" :label="meta.label" :value="value" />
        </el-select>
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
        <template #cell-name="{ row }">
          <router-link :to="`/platform/tenants/${row.id}`">{{ row.name }}</router-link>
        </template>
        <template #cell-status="{ row }"><StatusTag :value="row.status" :dict="TENANT_STATUS" /></template>
        <template #cell-subscription_end_at="{ row }">{{ formatDate(row.subscription_end_at) }}</template>
        <template #cell-primary_domain="{ row }">{{ row.primary_domain || '—' }}</template>
        <template #cell-counts="{ row }">
          {{ row.admin_count ?? 0 }} / {{ row.company_count ?? 0 }} / {{ row.user_count ?? 0 }}
        </template>
        <template #cell-created_at="{ row }">{{ formatDateTime(row.created_at) }}</template>
        <template #actions="{ row }">
          <el-button link type="primary" @click="router.push(`/platform/tenants/${row.id}`)">详情</el-button>
        </template>
      </DataTable>
    </div>

    <el-dialog v-model="dialog.open" title="开通租户" width="580px">
      <el-form label-width="110px">
        <el-form-item label="租户名称" required><el-input v-model="form.name" maxlength="64" /></el-form-item>
        <el-form-item label="租户编码" required>
          <el-input v-model="form.code" maxlength="32" placeholder="小写字母、数字与短横线，如 demo-hr" />
        </el-form-item>
        <el-form-item label="联系人"><el-input v-model="form.contactName" maxlength="32" /></el-form-item>
        <el-form-item label="联系电话"><el-input v-model="form.contactPhone" maxlength="20" /></el-form-item>
        <el-form-item label="初始管理员" required><el-input v-model="form.adminName" maxlength="32" placeholder="管理员姓名" /></el-form-item>
        <el-form-item label="管理员手机" required><el-input v-model="form.adminPhone" maxlength="11" placeholder="登录手机号" /></el-form-item>
        <el-form-item label="初始密码">
          <el-input v-model="form.adminPassword" maxlength="32" show-password placeholder="留空则由后端生成随机密码" />
        </el-form-item>
        <el-form-item label="套餐">
          <el-select v-model="form.packageId" clearable placeholder="可选" style="width: 240px">
            <el-option v-for="item in packages" :key="item.id" :label="`${item.name}（${item.duration_days} 天）`" :value="item.id" />
          </el-select>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialog.open = false">取消</el-button>
        <el-button type="primary" :loading="dialog.saving" @click="createTenant">开通</el-button>
      </template>
    </el-dialog>

    <el-dialog :model-value="Boolean(created)" title="租户开通成功" width="520px" @update:model-value="created = null">
      <template v-if="created">
        <el-alert type="warning" :closable="false" show-icon title="初始密码仅展示一次，请立即转交租户管理员" />
        <dl class="detail-grid mt12">
          <div class="detail-item"><dt>租户编码</dt><dd class="mono">{{ created.code }}</dd></div>
          <div class="detail-item"><dt>默认访问域名</dt><dd class="mono">{{ created.default_host }}</dd></div>
          <div class="detail-item"><dt>管理员账号</dt><dd class="mono">{{ created.initial_admin?.username || '—' }}</dd></div>
          <div class="detail-item"><dt>初始密码</dt><dd class="mono">{{ created.initial_admin?.initial_password || '由租户自行设置' }}</dd></div>
        </dl>
      </template>
      <template #footer>
        <el-button @click="created = null">关闭</el-button>
        <el-button v-if="created" type="primary" @click="router.push(`/platform/tenants/${created.id}`)">进入租户详情</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.mt12 {
  margin-top: 12px;
}
</style>
