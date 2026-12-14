<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  adminDeleteArticle,
  adminListArticles,
  adminOfflineArticle,
  adminPublishArticle
} from '@recruit/sdk'
import { adminClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import DataTable, { type TableColumn } from '@/components/DataTable.vue'
import StatusTag from '@/components/StatusTag.vue'
import PermissionButton from '@/components/PermissionButton.vue'
import { useTable } from '@/composables/useTable'
import { ARTICLE_STATUS } from '@/dict/status'
import { formatDateTime } from '@/utils/format'
import { errorMessage } from '@/utils/error'

const route = useRoute()
const router = useRouter()

const keyword = ref(typeof route.query.keyword === 'string' ? route.query.keyword : '')
const status = ref(typeof route.query.status === 'string' ? route.query.status : '')
const category = ref(typeof route.query.category === 'string' ? route.query.category : '')
const acting = ref(false)

const CATEGORY_LABEL: Record<string, string> = { news: '行业资讯', guide: '求职指南', policy: '政策解读' }

const columns: TableColumn[] = [
  { prop: 'id', label: 'ID', width: 70 },
  { prop: 'title', label: '标题', minWidth: 220 },
  { prop: 'category', label: '分类', width: 90 },
  { prop: 'status', label: '状态', width: 100 },
  { prop: 'is_top', label: '置顶', width: 80 },
  { prop: 'view_count', label: '阅读量', width: 80 },
  { prop: 'published_at', label: '发布时间', width: 140 },
  { prop: 'created_at', label: '创建时间', width: 140 }
]

const { rows, total, page, pageSize, loading, error, load, reload, setPage, setPageSize } = useTable<any>(
  (query) =>
    adminListArticles(adminClient, {
      query: {
        keyword: keyword.value || undefined,
        status: (status.value || undefined) as any,
        category: (category.value || undefined) as any,
        ...query
      }
    }),
  { immediate: false }
)

function search() {
  router.replace({
    query: { keyword: keyword.value || undefined, status: status.value || undefined, category: category.value || undefined }
  })
  reload()
}

async function publish(row: Record<string, any>) {
  acting.value = true
  try {
    await adminPublishArticle(adminClient, { id: row.id })
    ElMessage.success('已发布')
    await load()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    acting.value = false
  }
}

async function offline(row: Record<string, any>) {
  try {
    await ElMessageBox.confirm(`确认下线文章「${row.title}」？`, '下线确认', { type: 'warning' })
  } catch {
    return
  }
  acting.value = true
  try {
    await adminOfflineArticle(adminClient, { id: row.id })
    ElMessage.success('已下线')
    await load()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    acting.value = false
  }
}

async function remove(row: Record<string, any>) {
  try {
    await ElMessageBox.confirm(`确认删除文章「${row.title}」？`, '删除确认', { type: 'warning' })
  } catch {
    return
  }
  try {
    await adminDeleteArticle(adminClient, { id: row.id })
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
    <PageHeader title="资讯管理" description="行业资讯、求职指南与政策解读的发布与下线">
      <PermissionButton code="article.create" type="primary" @click="router.push('/content/articles/new')">新建资讯</PermissionButton>
    </PageHeader>

    <div class="panel">
      <div class="filters">
        <el-input v-model="keyword" placeholder="标题关键词" clearable style="width: 220px" @keyup.enter="search" />
        <el-select v-model="category" placeholder="分类" clearable style="width: 140px">
          <el-option v-for="(label, value) in CATEGORY_LABEL" :key="value" :label="label" :value="value" />
        </el-select>
        <el-select v-model="status" placeholder="状态" clearable style="width: 130px">
          <el-option label="草稿" value="draft" />
          <el-option label="已发布" value="published" />
          <el-option label="已下线" value="offline" />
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
        :action-width="190"
        @update:page="setPage"
        @update:page-size="setPageSize"
        @retry="load"
      >
        <template #cell-title="{ row }">
          <router-link :to="`/content/articles/${row.id}`">{{ row.title }}</router-link>
        </template>
        <template #cell-category="{ row }">{{ CATEGORY_LABEL[row.category] || row.category }}</template>
        <template #cell-status="{ row }"><StatusTag :value="row.status" :dict="ARTICLE_STATUS" /></template>
        <template #cell-is_top="{ row }">{{ row.is_top ? '是' : '否' }}</template>
        <template #cell-published_at="{ row }">{{ formatDateTime(row.published_at) }}</template>
        <template #cell-created_at="{ row }">{{ formatDateTime(row.created_at) }}</template>
        <template #actions="{ row }">
          <PermissionButton code="article.update" link type="primary" @click="router.push(`/content/articles/${row.id}`)">编辑</PermissionButton>
          <PermissionButton v-if="row.status !== 'published'" code="article.publish" link type="success" :disabled="acting" @click="publish(row)">发布</PermissionButton>
          <PermissionButton v-else code="article.publish" link type="warning" :disabled="acting" @click="offline(row)">下线</PermissionButton>
          <PermissionButton code="article.delete" link type="danger" @click="remove(row)">删除</PermissionButton>
        </template>
      </DataTable>
    </div>
  </div>
</template>
