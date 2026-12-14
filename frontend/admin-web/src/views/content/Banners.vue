<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { adminCreateBanner, adminDeleteBanner, adminListBanners, adminUpdateBanner } from '@recruit/sdk'
import { adminClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import DataTable, { type TableColumn } from '@/components/DataTable.vue'
import StatusTag from '@/components/StatusTag.vue'
import PermissionButton from '@/components/PermissionButton.vue'
import { useTable } from '@/composables/useTable'
import { BANNER_STATUS } from '@/dict/status'
import { formatDateTime } from '@/utils/format'
import { errorMessage } from '@/utils/error'

const POSITION_LABEL: Record<string, string> = {
  home_top: '首页顶部',
  home_middle: '首页中部',
  job_list: '职位列表',
  job_detail: '职位详情',
  company_list: '企业列表',
  article_list: '资讯列表',
  splash: '启动页',
  live_room: '直播间',
  sidebar: '侧边栏'
}

const CLIENT_LABEL: Record<string, string> = { all: '全部端', app: 'App', web: 'Web', miniprogram: '小程序' }
const LINK_LABEL: Record<string, string> = { none: '无跳转', job: '职位', company: '企业', article: '资讯', page: '页面', url: '外链' }

const columns: TableColumn[] = [
  { prop: 'id', label: 'ID', width: 70 },
  { prop: 'title', label: '标题', minWidth: 180 },
  { prop: 'position', label: '位置', width: 120 },
  { prop: 'client', label: '端', width: 100 },
  { prop: 'status', label: '状态', width: 90 },
  { prop: 'sort', label: '排序', width: 80 },
  { prop: 'stats', label: '曝光/点击', width: 110 },
  { prop: 'start_at', label: '生效时间', width: 160 }
]

const { rows, total, page, pageSize, loading, error, load, setPage, setPageSize } = useTable<any>(
  (query) => adminListBanners(adminClient, { query: { ...query } }),
  { immediate: false }
)

const dialog = reactive({ open: false, saving: false, id: 0 })
const form = reactive({
  position: 'home_top',
  client: 'all',
  title: '',
  subtitle: '',
  image_url: '',
  link_type: 'none',
  link_value: '',
  sort: 0,
  status: 'enabled',
  start_at: null as string | null,
  end_at: null as string | null
})

function openCreate() {
  dialog.id = 0
  Object.assign(form, {
    position: 'home_top',
    client: 'all',
    title: '',
    subtitle: '',
    image_url: '',
    link_type: 'none',
    link_value: '',
    sort: 0,
    status: 'enabled',
    start_at: null,
    end_at: null
  })
  dialog.open = true
}

function openEdit(row: Record<string, any>) {
  dialog.id = row.id
  Object.assign(form, {
    position: row.position,
    client: row.client,
    title: row.title,
    subtitle: row.subtitle || '',
    image_url: row.image_url,
    link_type: row.link_type,
    link_value: row.link_value || '',
    sort: row.sort ?? 0,
    status: row.status,
    start_at: row.start_at ?? null,
    end_at: row.end_at ?? null
  })
  dialog.open = true
}

async function save() {
  if (!form.title.trim() || !form.image_url.trim()) {
    ElMessage.warning('请填写标题与图片地址')
    return
  }
  dialog.saving = true
  const body = {
    position: form.position as any,
    client: form.client as any,
    title: form.title.trim(),
    subtitle: form.subtitle || undefined,
    image_url: form.image_url.trim(),
    link_type: form.link_type as any,
    link_value: form.link_value || undefined,
    sort: Number(form.sort) || 0,
    status: form.status as any,
    start_at: form.start_at,
    end_at: form.end_at
  }
  try {
    if (dialog.id) await adminUpdateBanner(adminClient, { id: dialog.id, body })
    else await adminCreateBanner(adminClient, { body })
    ElMessage.success('保存成功')
    dialog.open = false
    await load()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    dialog.saving = false
  }
}

async function remove(row: Record<string, any>) {
  try {
    await ElMessageBox.confirm(`确认删除广告位「${row.title}」？`, '删除确认', { type: 'warning' })
  } catch {
    return
  }
  try {
    await adminDeleteBanner(adminClient, { id: row.id })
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
    <PageHeader title="广告位" description="首页与列表页轮播图投放管理">
      <PermissionButton code="banner.update" type="primary" @click="openCreate">新建广告位</PermissionButton>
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
        <template #cell-position="{ row }">{{ POSITION_LABEL[row.position] || row.position }}</template>
        <template #cell-client="{ row }">{{ CLIENT_LABEL[row.client] || row.client }}</template>
        <template #cell-status="{ row }"><StatusTag :value="row.status" :dict="BANNER_STATUS" /></template>
        <template #cell-stats="{ row }">{{ row.view_count ?? 0 }} / {{ row.click_count ?? 0 }}</template>
        <template #cell-start_at="{ row }">{{ formatDateTime(row.start_at) }}</template>
        <template #actions="{ row }">
          <PermissionButton code="banner.update" link type="primary" @click="openEdit(row)">编辑</PermissionButton>
          <PermissionButton code="banner.update" link type="danger" @click="remove(row)">删除</PermissionButton>
        </template>
      </DataTable>
    </div>

    <el-dialog v-model="dialog.open" :title="dialog.id ? '编辑广告位' : '新建广告位'" width="560px">
      <el-form label-width="92px">
        <el-form-item label="位置">
          <el-select v-model="form.position" style="width: 220px">
            <el-option v-for="(label, value) in POSITION_LABEL" :key="value" :label="label" :value="value" />
          </el-select>
        </el-form-item>
        <el-form-item label="投放端">
          <el-select v-model="form.client" style="width: 220px">
            <el-option v-for="(label, value) in CLIENT_LABEL" :key="value" :label="label" :value="value" />
          </el-select>
        </el-form-item>
        <el-form-item label="标题" required><el-input v-model="form.title" maxlength="60" /></el-form-item>
        <el-form-item label="副标题"><el-input v-model="form.subtitle" maxlength="120" /></el-form-item>
        <el-form-item label="图片地址" required><el-input v-model="form.image_url" placeholder="https://..." /></el-form-item>
        <el-form-item label="跳转类型">
          <el-select v-model="form.link_type" style="width: 220px">
            <el-option v-for="(label, value) in LINK_LABEL" :key="value" :label="label" :value="value" />
          </el-select>
        </el-form-item>
        <el-form-item v-if="form.link_type !== 'none'" label="跳转值">
          <el-input v-model="form.link_value" placeholder="职位/企业 ID 或完整 URL" />
        </el-form-item>
        <el-form-item label="排序">
          <el-input-number v-model="form.sort" :min="0" :max="999" />
          <el-switch v-model="form.status" class="ml" active-value="enabled" inactive-value="disabled" active-text="启用" />
        </el-form-item>
        <el-form-item label="生效区间">
          <el-date-picker
            v-model="form.start_at"
            type="datetime"
            value-format="YYYY-MM-DDTHH:mm:ss+08:00"
            placeholder="开始时间"
            style="width: 210px"
          />
          <el-date-picker
            v-model="form.end_at"
            type="datetime"
            value-format="YYYY-MM-DDTHH:mm:ss+08:00"
            placeholder="结束时间"
            style="width: 210px; margin-left: 8px"
          />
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
.ml {
  margin-left: 12px;
}
</style>
