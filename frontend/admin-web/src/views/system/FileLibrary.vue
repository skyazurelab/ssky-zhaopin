<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { adminDeleteFile, adminListFiles, type FileObject } from '@recruit/sdk'
import { adminClient } from '@/api/client'
import { API_BASE_URL } from '@/config'
import PageHeader from '@/components/PageHeader.vue'
import DataTable, { type TableColumn } from '@/components/DataTable.vue'
import PermissionButton from '@/components/PermissionButton.vue'
import { useTable } from '@/composables/useTable'
import { formatDateTime } from '@/utils/format'
import { errorMessage } from '@/utils/error'

const PURPOSE_LABEL: Record<string, string> = {
  avatar: '头像',
  company_logo: '企业 Logo',
  company_image: '企业图片',
  license: '营业执照',
  job_image: '职位图片',
  resume_attachment: '简历附件',
  article_cover: '资讯封面',
  banner: '广告位',
  invoice: '发票',
  other: '其他'
}

const SCAN_LABEL: Record<string, string> = {
  pending: '待扫描',
  clean: '正常',
  infected: '已感染',
  failed: '扫描失败'
}

const OWNER_LABEL: Record<string, string> = {
  admin: '后台',
  company: '企业',
  app: 'C 端',
  platform: '平台'
}

const purpose = ref('')
const ownerType = ref('')
const keyword = ref('')

const columns: TableColumn[] = [
  { prop: 'id', label: 'ID', width: 80 },
  { prop: 'name', label: '文件名', minWidth: 220 },
  { prop: 'purpose', label: '用途', width: 120 },
  { prop: 'size', label: '大小', width: 110 },
  { prop: 'mime', label: '类型', width: 170 },
  { prop: 'scan_status', label: '扫描', width: 100 },
  { prop: 'created_at', label: '上传时间', width: 170 }
]

const { rows, total, page, pageSize, loading, error, load, reload, setPage, setPageSize } = useTable<FileObject>(
  (query) =>
    adminListFiles(adminClient, {
      query: {
        purpose: (purpose.value || undefined) as any,
        owner_type: (ownerType.value || undefined) as any,
        keyword: keyword.value || undefined,
        ...query
      }
    }),
  { immediate: false }
)

function formatSize(bytes: number): string {
  if (!bytes) return '0 B'
  if (bytes < 1024) return `${bytes} B`
  if (bytes < 1024 * 1024) return `${(bytes / 1024).toFixed(1)} KB`
  return `${(bytes / 1024 / 1024).toFixed(2)} MB`
}

function fileHref(url: string): string {
  if (!url) return ''
  return url.startsWith('/') ? `${API_BASE_URL}${url}` : url
}

async function remove(row: FileObject) {
  try {
    await ElMessageBox.confirm(`确认删除文件「${row.name}」？删除后不可恢复。`, '删除文件', {
      type: 'warning',
      confirmButtonText: '删除',
      cancelButtonText: '取消'
    })
  } catch {
    return
  }
  try {
    await adminDeleteFile(adminClient, { id: row.id })
    ElMessage.success('已删除')
    await load()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  }
}

onMounted(load)
</script>

<template>
  <div class="page">
    <PageHeader title="文件库" description="本租户上传的文件：预览、按用途筛选与清理" />
    <div class="panel">
      <div class="filters">
        <el-select v-model="purpose" placeholder="用途" clearable style="width: 150px">
          <el-option v-for="(label, value) in PURPOSE_LABEL" :key="value" :label="label" :value="value" />
        </el-select>
        <el-select v-model="ownerType" placeholder="上传端" clearable style="width: 130px">
          <el-option v-for="(label, value) in OWNER_LABEL" :key="value" :label="label" :value="value" />
        </el-select>
        <el-input v-model="keyword" placeholder="文件名关键字" clearable style="width: 220px" @keyup.enter="reload" />
        <el-button type="primary" @click="reload">查询</el-button>
        <el-button @click="(keyword = ''), (purpose = ''), (ownerType = ''), reload()">重置</el-button>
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
          <el-link :href="fileHref(row.url)" target="_blank" type="primary">{{ row.name }}</el-link>
        </template>
        <template #cell-purpose="{ row }">{{ PURPOSE_LABEL[row.purpose] || row.purpose }}</template>
        <template #cell-size="{ row }">{{ formatSize(row.size) }}</template>
        <template #cell-scan_status="{ row }">{{ SCAN_LABEL[row.scan_status] || row.scan_status }}</template>
        <template #cell-created_at="{ row }">{{ formatDateTime(row.created_at) }}</template>
        <template #actions="{ row }">
          <el-link :href="fileHref(row.url)" target="_blank" type="primary">打开</el-link>
          <PermissionButton code="file.delete" link type="danger" @click="remove(row)">删除</PermissionButton>
        </template>
      </DataTable>
    </div>
  </div>
</template>
