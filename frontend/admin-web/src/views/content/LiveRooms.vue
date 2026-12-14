<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { adminCreateLiveRoom, adminListLiveRooms, adminUpdateLiveRoom } from '@recruit/sdk'
import { adminClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import DataTable, { type TableColumn } from '@/components/DataTable.vue'
import StatusTag from '@/components/StatusTag.vue'
import PermissionButton from '@/components/PermissionButton.vue'
import { useTable } from '@/composables/useTable'
import { LIVE_ROOM_STATUS } from '@/dict/status'
import { formatDateTime } from '@/utils/format'
import { errorMessage } from '@/utils/error'

const keyword = ref('')
const status = ref('')

const columns: TableColumn[] = [
  { prop: 'id', label: 'ID', width: 70 },
  { prop: 'title', label: '直播主题', minWidth: 200 },
  { prop: 'host_name', label: '主播', width: 130 },
  { prop: 'start_at', label: '开始时间', width: 160 },
  { prop: 'end_at', label: '结束时间', width: 160 },
  { prop: 'reserve_count', label: '预约', width: 90 },
  { prop: 'viewer_count', label: '观看', width: 90 },
  { prop: 'status', label: '状态', width: 100 }
]

const { rows, total, page, pageSize, loading, error, load, reload, setPage, setPageSize } = useTable<any>(
  (query) =>
    adminListLiveRooms(adminClient, {
      query: { keyword: keyword.value || undefined, status: (status.value || undefined) as any, ...query }
    }),
  { immediate: false }
)

const dialog = reactive({ open: false, saving: false, id: 0 })
const form = reactive({
  title: '',
  host_name: '',
  cover_url: '',
  start_at: '',
  end_at: '',
  description: '',
  playback_url: '',
  status: 'scheduled'
})

function openCreate() {
  dialog.id = 0
  Object.assign(form, { title: '', host_name: '', cover_url: '', start_at: '', end_at: '', description: '', playback_url: '', status: 'scheduled' })
  dialog.open = true
}

function openEdit(row: Record<string, any>) {
  dialog.id = row.id
  Object.assign(form, {
    title: row.title,
    host_name: row.host_name || '',
    cover_url: row.cover_url || '',
    start_at: row.start_at,
    end_at: row.end_at,
    description: row.description || '',
    playback_url: row.playback_url || '',
    status: row.status
  })
  dialog.open = true
}

async function save() {
  if (!form.title.trim() || !form.start_at || !form.end_at) {
    ElMessage.warning('请填写主题与起止时间')
    return
  }
  dialog.saving = true
  const body = {
    title: form.title.trim(),
    host_name: form.host_name || undefined,
    cover_url: form.cover_url || undefined,
    start_at: form.start_at,
    end_at: form.end_at,
    description: form.description || undefined,
    playback_url: form.playback_url || undefined,
    status: form.status as any
  }
  try {
    if (dialog.id) await adminUpdateLiveRoom(adminClient, { id: dialog.id, body })
    else await adminCreateLiveRoom(adminClient, { body })
    ElMessage.success('保存成功')
    dialog.open = false
    await load()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    dialog.saving = false
  }
}

onMounted(load)
</script>

<template>
  <div class="page">
    <PageHeader title="直播管理" description="带岗直播排期、回放与状态维护">
      <PermissionButton code="live_room.create" type="primary" @click="openCreate">新建直播</PermissionButton>
    </PageHeader>

    <div class="panel">
      <div class="filters">
        <el-input v-model="keyword" placeholder="主题关键词" clearable style="width: 200px" @keyup.enter="reload" />
        <el-select v-model="status" placeholder="状态" clearable style="width: 130px">
          <el-option v-for="(meta, value) in LIVE_ROOM_STATUS" :key="value" :label="meta.label" :value="value" />
        </el-select>
        <el-button type="primary" @click="reload">查询</el-button>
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
        <template #cell-start_at="{ row }">{{ formatDateTime(row.start_at) }}</template>
        <template #cell-end_at="{ row }">{{ formatDateTime(row.end_at) }}</template>
        <template #cell-status="{ row }"><StatusTag :value="row.status" :dict="LIVE_ROOM_STATUS" /></template>
        <template #actions="{ row }">
          <PermissionButton code="live_room.update" link type="primary" @click="openEdit(row)">编辑</PermissionButton>
        </template>
      </DataTable>
    </div>

    <el-dialog v-model="dialog.open" :title="dialog.id ? '编辑直播' : '新建直播'" width="560px">
      <el-form label-width="92px">
        <el-form-item label="主题" required><el-input v-model="form.title" /></el-form-item>
        <el-form-item label="主播"><el-input v-model="form.host_name" /></el-form-item>
        <el-form-item label="开始时间" required>
          <el-date-picker v-model="form.start_at" type="datetime" value-format="YYYY-MM-DDTHH:mm:ss+08:00" style="width: 240px" />
        </el-form-item>
        <el-form-item label="结束时间" required>
          <el-date-picker v-model="form.end_at" type="datetime" value-format="YYYY-MM-DDTHH:mm:ss+08:00" style="width: 240px" />
        </el-form-item>
        <el-form-item label="封面图"><el-input v-model="form.cover_url" placeholder="https://..." /></el-form-item>
        <el-form-item label="回放地址"><el-input v-model="form.playback_url" placeholder="直播结束后可填写" /></el-form-item>
        <el-form-item label="状态">
          <el-select v-model="form.status" style="width: 180px">
            <el-option v-for="(meta, value) in LIVE_ROOM_STATUS" :key="value" :label="meta.label" :value="value" />
          </el-select>
        </el-form-item>
        <el-form-item label="介绍"><el-input v-model="form.description" type="textarea" :rows="4" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialog.open = false">取消</el-button>
        <el-button type="primary" :loading="dialog.saving" @click="save">保存</el-button>
      </template>
    </el-dialog>
  </div>
</template>
