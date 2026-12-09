<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { platformListPackages, type PackageTemplate } from '@recruit/sdk'
import { platformClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import PermissionButton from '@/components/PermissionButton.vue'
import { formatMoney } from '@/utils/format'
import { errorMessage } from '@/utils/error'

const router = useRouter()
const items = ref<PackageTemplate[]>([])
const loading = ref(false)
const errorText = ref('')
const status = ref('')

async function load() {
  loading.value = true
  errorText.value = ''
  try {
    const result = await platformListPackages(platformClient, {
      query: { status: (status.value || undefined) as any, page: 1, page_size: 100 }
    })
    items.value = result.list ?? []
  } catch (error) {
    errorText.value = errorMessage(error)
    items.value = []
  } finally {
    loading.value = false
  }
}

function quotaSummary(row: PackageTemplate): string {
  const quota = row.quota ?? {}
  const parts = [
    quota.job_post_limit != null ? `职位 ${quota.job_post_limit}` : null,
    quota.resume_view_limit != null ? `简历 ${quota.resume_view_limit}` : null,
    quota.boost_count != null ? `刷新 ${quota.boost_count}` : null,
    quota.member_limit != null ? `子账号 ${quota.member_limit}` : null
  ].filter(Boolean)
  return parts.length ? parts.join(' / ') : '不限制'
}

onMounted(load)
</script>

<template>
  <div class="page">
    <PageHeader title="套餐模板" description="平台维护的付费套餐；租户订阅后按模板配额发放额度">
      <el-button @click="load">刷新</el-button>
      <PermissionButton code="platform_package.update" type="primary" @click="router.push('/platform/packages/new')">
        新建套餐
      </PermissionButton>
    </PageHeader>

    <el-alert v-if="errorText" type="error" show-icon :closable="false" :title="errorText" />

    <div class="panel">
      <div class="filters">
        <el-select v-model="status" placeholder="状态" clearable style="width: 150px" @change="load">
          <el-option label="启用" value="enabled" />
          <el-option label="停用" value="disabled" />
        </el-select>
      </div>

      <el-table v-loading="loading" :data="items" border stripe>
        <el-table-column prop="id" label="ID" width="70" />
        <el-table-column prop="code" label="编码" width="150" />
        <el-table-column prop="name" label="套餐名称" min-width="160" />
        <el-table-column label="时长" width="100">
          <template #default="{ row }">{{ row.duration_days }} 天</template>
        </el-table-column>
        <el-table-column label="价格" width="140">
          <template #default="{ row }">{{ formatMoney(row.price_cent) }}</template>
        </el-table-column>
        <el-table-column label="原价" width="140">
          <template #default="{ row }">{{ formatMoney(row.original_price_cent) }}</template>
        </el-table-column>
        <el-table-column label="配额" min-width="220">
          <template #default="{ row }">{{ quotaSummary(row) }}</template>
        </el-table-column>
        <el-table-column label="推荐" width="90">
          <template #default="{ row }"><el-tag v-if="row.recommended" size="small" type="danger" effect="plain">推荐</el-tag><span v-else>—</span></template>
        </el-table-column>
        <el-table-column label="状态" width="100">
          <template #default="{ row }">
            <el-tag size="small" :type="row.status === 'enabled' ? 'success' : 'info'" effect="light">
              {{ row.status === 'enabled' ? '启用' : '停用' }}
            </el-tag>
          </template>
        </el-table-column>
        <el-table-column prop="tenant_count" label="订阅租户" width="110" />
        <el-table-column label="操作" width="90" fixed="right">
          <template #default="{ row }">
            <el-button link type="primary" @click="router.push(`/platform/packages/${row.id}`)">编辑</el-button>
          </template>
        </el-table-column>
      </el-table>
      <div class="muted mt8">共 {{ items.length }} 个套餐模板</div>
    </div>
  </div>
</template>

<style scoped>
.mt8 {
  margin-top: 8px;
}
</style>
