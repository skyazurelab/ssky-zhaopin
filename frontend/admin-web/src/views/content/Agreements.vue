<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { adminCreateAgreement, adminListAgreements, adminPublishAgreement } from '@recruit/sdk'
import { adminClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import DataTable, { type TableColumn } from '@/components/DataTable.vue'
import StatusTag from '@/components/StatusTag.vue'
import PermissionButton from '@/components/PermissionButton.vue'
import { useTable } from '@/composables/useTable'
import { AGREEMENT_STATUS } from '@/dict/status'
import { formatDateTime } from '@/utils/format'
import { errorMessage } from '@/utils/error'

const router = useRouter()

const columns: TableColumn[] = [
  { prop: 'id', label: 'ID', width: 70 },
  { prop: 'title', label: '标题', minWidth: 200 },
  { prop: 'code', label: '编码', minWidth: 160 },
  { prop: 'version', label: '版本', width: 80 },
  { prop: 'status', label: '状态', width: 100 },
  { prop: 'effective_at', label: '生效时间', width: 160 },
  { prop: 'published_at', label: '发布时间', width: 160 }
]

const { rows, total, page, pageSize, loading, error, load, setPage, setPageSize } = useTable<any>(
  (query) => adminListAgreements(adminClient, { query: { ...query } }),
  { immediate: false }
)

const dialog = reactive({ open: false, saving: false })
const form = reactive({ code: 'user_agreement', title: '', version: undefined as number | undefined, summary: '', content: '', requires_consent: true })

function openCreate() {
  Object.assign(form, { code: 'user_agreement', title: '', version: undefined, summary: '', content: '', requires_consent: true })
  dialog.open = true
}

async function save() {
  if (!form.code.trim() || !form.title.trim() || !form.content.trim()) {
    ElMessage.warning('请填写编码、标题与正文')
    return
  }
  dialog.saving = true
  try {
    await adminCreateAgreement(adminClient, {
      body: {
        code: form.code.trim(),
        title: form.title.trim(),
        version: form.version || undefined,
        summary: form.summary || undefined,
        content: form.content,
        requires_consent: form.requires_consent
      }
    })
    ElMessage.success('已创建协议草稿')
    dialog.open = false
    await load()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    dialog.saving = false
  }
}

async function publish(row: Record<string, any>) {
  try {
    await adminPublishAgreement(adminClient, { id: row.id })
    ElMessage.success('已发布，客户端将展示新版本')
    await load()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  }
}

onMounted(load)
</script>

<template>
  <div class="page">
    <PageHeader title="协议管理" description="用户协议、隐私政策等版本发布">
      <PermissionButton code="agreement.create" type="primary" @click="openCreate">新建协议</PermissionButton>
    </PageHeader>

    <div class="panel">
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
        <template #cell-title="{ row }">
          <router-link :to="`/content/agreements/${row.id}`">{{ row.title }}</router-link>
        </template>
        <template #cell-status="{ row }"><StatusTag :value="row.status" :dict="AGREEMENT_STATUS" /></template>
        <template #cell-effective_at="{ row }">{{ formatDateTime(row.effective_at) }}</template>
        <template #cell-published_at="{ row }">{{ formatDateTime(row.published_at) }}</template>
        <template #actions="{ row }">
          <PermissionButton code="agreement.update" link type="primary" @click="router.push(`/content/agreements/${row.id}`)">编辑</PermissionButton>
          <PermissionButton code="agreement.publish" link type="success" @click="publish(row)">发布</PermissionButton>
        </template>
      </DataTable>
    </div>

    <el-dialog v-model="dialog.open" title="新建协议" width="640px">
      <el-form label-width="92px">
        <el-form-item label="协议编码" required>
          <el-input v-model="form.code" placeholder="如 user_agreement / privacy_policy" />
        </el-form-item>
        <el-form-item label="标题" required><el-input v-model="form.title" /></el-form-item>
        <el-form-item label="版本号">
          <el-input-number v-model="form.version" :min="1" :max="999" placeholder="留空自动递增" />
        </el-form-item>
        <el-form-item label="摘要"><el-input v-model="form.summary" type="textarea" :rows="2" /></el-form-item>
        <el-form-item label="需要同意"><el-switch v-model="form.requires_consent" /></el-form-item>
        <el-form-item label="正文" required>
          <el-input v-model="form.content" type="textarea" :rows="12" />
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialog.open = false">取消</el-button>
        <el-button type="primary" :loading="dialog.saving" @click="save">创建草稿</el-button>
      </template>
    </el-dialog>
  </div>
</template>
