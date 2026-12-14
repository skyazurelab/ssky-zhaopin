<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  adminCreateAnnouncement,
  adminListAnnouncements,
  adminPublishAnnouncement,
  adminUpdateAnnouncement,
  type Announcement
} from '@recruit/sdk'
import { adminClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import DataTable, { type TableColumn } from '@/components/DataTable.vue'
import PermissionButton from '@/components/PermissionButton.vue'
import { useTable } from '@/composables/useTable'
import { formatDateTime } from '@/utils/format'
import { errorMessage } from '@/utils/error'

const TARGET_LABEL: Record<number, string> = { 1: '全站', 2: '求职者', 3: '企业' }

const columns: TableColumn[] = [
  { prop: 'id', label: 'ID', width: 70 },
  { prop: 'title', label: '标题', minWidth: 220 },
  { prop: 'target_type', label: '目标端', width: 90 },
  { prop: 'status', label: '状态', width: 90 },
  { prop: 'is_pinned', label: '置顶', width: 70 },
  { prop: 'published_at', label: '发布时间', width: 170 },
  { prop: 'updated_at', label: '更新时间', width: 170 }
]

const keyword = ref('')
const status = ref<'' | 'draft' | 'published'>('')
const targetType = ref<number | undefined>(undefined)

const { rows, total, page, pageSize, loading, error, load, setPage, setPageSize } =
  useTable<Announcement>(
    (query) =>
      adminListAnnouncements(adminClient, {
        query: {
          keyword: keyword.value || undefined,
          status: status.value || undefined,
          target_type: (targetType.value || undefined) as 1 | 2 | 3 | undefined,
          ...query
        }
      }),
    { immediate: false }
  )

function search() {
  load()
}

const dialog = reactive({ open: false, saving: false, id: 0 })
const form = reactive({
  title: '',
  content: '',
  target_type: 1,
  is_pinned: false,
  status: 'draft' as 'draft' | 'published'
})

function openCreate() {
  dialog.id = 0
  Object.assign(form, { title: '', content: '', target_type: 1, is_pinned: false, status: 'draft' })
  dialog.open = true
}

function openEdit(row: Announcement) {
  dialog.id = row.id
  Object.assign(form, {
    title: row.title,
    content: row.content || '',
    target_type: row.target_type,
    is_pinned: row.is_pinned,
    status: row.status
  })
  dialog.open = true
}

async function save() {
  if (form.title.trim().length < 2) {
    ElMessage.warning('标题至少 2 个字')
    return
  }
  dialog.saving = true
  try {
    if (dialog.id) {
      await adminUpdateAnnouncement(adminClient, {
        id: dialog.id,
        body: {
          title: form.title.trim(),
          content: form.content.trim() || undefined,
          target_type: form.target_type as 1 | 2 | 3,
          is_pinned: form.is_pinned
        }
      })
    } else {
      await adminCreateAnnouncement(adminClient, {
        body: {
          title: form.title.trim(),
          content: form.content.trim() || undefined,
          target_type: form.target_type as 1 | 2 | 3,
          status: form.status,
          is_pinned: form.is_pinned
        }
      })
    }
    ElMessage.success('保存成功')
    dialog.open = false
    await load()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    dialog.saving = false
  }
}

async function togglePublish(row: Announcement) {
  const publishing = row.status !== 'published'
  try {
    await ElMessageBox.confirm(
      publishing ? `发布公告「${row.title}」？发布后 C 端首页立即可见。` : `下线公告「${row.title}」？下线后 C 端首页立即不可见。`,
      publishing ? '发布公告' : '下线公告',
      { type: 'warning', confirmButtonText: publishing ? '确认发布' : '确认下线', cancelButtonText: '取消' }
    )
  } catch {
    return
  }
  try {
    await adminPublishAnnouncement(adminClient, {
      id: row.id,
      body: { action: publishing ? 'publish' : 'offline' }
    })
    ElMessage.success(publishing ? '公告已发布' : '公告已下线')
    await load()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  }
}

onMounted(load)
</script>

<template>
  <div class="page">
    <PageHeader title="公告管理" description="公告只展示在首页公告栏，不写个人收件箱；给指定人群发信请用「消息推送」">
      <PermissionButton code="notice.create" type="primary" @click="openCreate">新建公告</PermissionButton>
    </PageHeader>

    <div class="panel">
      <div class="filters">
        <el-input v-model="keyword" placeholder="标题关键字" clearable style="width: 200px" @keyup.enter="search" />
        <el-select v-model="status" placeholder="发布状态" clearable style="width: 140px" @change="search">
          <el-option label="草稿" value="draft" />
          <el-option label="已发布" value="published" />
        </el-select>
        <el-select v-model="targetType" placeholder="目标端" clearable style="width: 140px" @change="search">
          <el-option label="全站" :value="1" />
          <el-option label="求职者" :value="2" />
          <el-option label="企业" :value="3" />
        </el-select>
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
        :action-width="150"
        @update:page="setPage"
        @update:page-size="setPageSize"
        @retry="load"
      >
        <template #cell-target_type="{ row }">{{ TARGET_LABEL[row.target_type] || row.target_type }}</template>
        <template #cell-status="{ row }">
          <el-tag size="small" :type="row.status === 'published' ? 'success' : 'info'" effect="light">
            {{ row.status === 'published' ? '已发布' : '草稿' }}
          </el-tag>
        </template>
        <template #cell-is_pinned="{ row }">
          <el-tag v-if="row.is_pinned" size="small" type="danger" effect="plain">置顶</el-tag>
          <span v-else>—</span>
        </template>
        <template #cell-published_at="{ row }">{{ row.published_at ? formatDateTime(row.published_at) : '—' }}</template>
        <template #cell-updated_at="{ row }">{{ formatDateTime(row.updated_at) }}</template>
        <template #actions="{ row }">
          <PermissionButton code="notice.update" link type="primary" @click="openEdit(row)">编辑</PermissionButton>
          <PermissionButton
            code="notice.publish"
            link
            :type="row.status === 'published' ? 'danger' : 'success'"
            @click="togglePublish(row)"
          >
            {{ row.status === 'published' ? '下线' : '发布' }}
          </PermissionButton>
        </template>
      </DataTable>
    </div>

    <el-dialog v-model="dialog.open" :title="dialog.id ? '编辑公告' : '新建公告'" width="620px">
      <el-form label-width="90px">
        <el-form-item label="标题" required>
          <el-input v-model="form.title" maxlength="200" show-word-limit />
        </el-form-item>
        <el-form-item label="正文">
          <el-input v-model="form.content" type="textarea" :rows="5" maxlength="5000" show-word-limit />
        </el-form-item>
        <el-form-item label="目标端">
          <el-radio-group v-model="form.target_type">
            <el-radio :value="1">全站</el-radio>
            <el-radio :value="2">求职者</el-radio>
            <el-radio :value="3">企业</el-radio>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="置顶">
          <el-switch v-model="form.is_pinned" />
        </el-form-item>
        <el-form-item v-if="!dialog.id" label="发布状态">
          <el-radio-group v-model="form.status">
            <el-radio value="draft">保存草稿</el-radio>
            <el-radio value="published">立即发布</el-radio>
          </el-radio-group>
        </el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialog.open = false">取消</el-button>
        <el-button type="primary" :loading="dialog.saving" @click="save">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.filters {
  display: flex;
  gap: 12px;
  flex-wrap: wrap;
  margin-bottom: 12px;
}
</style>
