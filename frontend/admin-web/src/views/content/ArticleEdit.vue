<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { ElMessage } from 'element-plus'
import { adminCreateArticle, adminGetArticle, adminUpdateArticle } from '@recruit/sdk'
import { adminClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import TraceId from '@/components/TraceId.vue'
import { errorMessage, errorTraceId, fieldErrors } from '@/utils/error'

const route = useRoute()
const router = useRouter()
const id = route.params.id ? Number(route.params.id) : null
const isEdit = computed(() => Boolean(id))

const form = ref({
  category: 'news',
  title: '',
  summary: '',
  cover_url: '',
  content: '',
  author: '',
  is_top: false,
  sort: 0,
  publish: false
})
const loading = ref(false)
const saving = ref(false)
const errorText = ref('')
const trace = ref('')

const CATEGORY_LABEL: Record<string, string> = { news: '行业资讯', guide: '求职指南', policy: '政策解读' }

async function load() {
  if (!id) return
  loading.value = true
  try {
    const article = await adminGetArticle(adminClient, { id })
    form.value = {
      category: article.category,
      title: article.title,
      summary: article.summary || '',
      cover_url: article.cover_url || '',
      content: article.content || '',
      author: article.author || '',
      is_top: Boolean(article.is_top),
      sort: article.sort ?? 0,
      publish: article.status === 'published'
    }
  } catch (error) {
    errorText.value = errorMessage(error)
    trace.value = errorTraceId(error)
  } finally {
    loading.value = false
  }
}

async function save() {
  if (!form.value.title.trim()) {
    ElMessage.warning('请填写标题')
    return
  }
  if (!form.value.content.trim()) {
    ElMessage.warning('请填写正文内容')
    return
  }
  saving.value = true
  errorText.value = ''
  try {
    if (id) {
      await adminUpdateArticle(adminClient, {
        id,
        body: {
          category: form.value.category as any,
          title: form.value.title.trim(),
          summary: form.value.summary || undefined,
          cover_url: form.value.cover_url || undefined,
          content: form.value.content,
          author: form.value.author || undefined,
          is_top: form.value.is_top,
          sort: Number(form.value.sort) || 0
        }
      })
      ElMessage.success('保存成功')
    } else {
      const created = await adminCreateArticle(adminClient, {
        body: {
          category: form.value.category as any,
          title: form.value.title.trim(),
          summary: form.value.summary || undefined,
          cover_url: form.value.cover_url || undefined,
          content: form.value.content,
          author: form.value.author || undefined,
          is_top: form.value.is_top,
          sort: Number(form.value.sort) || 0,
          publish: form.value.publish
        }
      })
      ElMessage.success('创建成功')
      router.replace(`/content/articles/${created.id}`)
    }
  } catch (error) {
    const fields = fieldErrors(error)
    errorText.value = fields.length ? fields.map((item) => `${item.field}: ${item.message}`).join('；') : errorMessage(error)
    trace.value = errorTraceId(error)
  } finally {
    saving.value = false
  }
}

onMounted(load)
</script>

<template>
  <div class="page" v-loading="loading">
    <PageHeader :title="isEdit ? '编辑资讯' : '新建资讯'" description="正文按纯文本换行渲染，支持封面图 URL">
      <el-button @click="router.back()">返回</el-button>
      <el-button type="primary" :loading="saving" @click="save">保存</el-button>
    </PageHeader>

    <el-alert v-if="errorText" type="error" show-icon :closable="false" :title="errorText" class="mb">
      <template #default><TraceId :value="trace" /></template>
    </el-alert>

    <div class="panel">
      <el-form label-width="96px">
        <el-form-item label="标题" required>
          <el-input v-model="form.title" maxlength="120" show-word-limit placeholder="请输入标题" />
        </el-form-item>
        <el-form-item label="分类">
          <el-select v-model="form.category" style="width: 200px">
            <el-option v-for="(label, value) in CATEGORY_LABEL" :key="value" :label="label" :value="value" />
          </el-select>
        </el-form-item>
        <el-form-item label="摘要">
          <el-input v-model="form.summary" type="textarea" :rows="2" maxlength="200" show-word-limit />
        </el-form-item>
        <el-form-item label="封面图 URL">
          <el-input v-model="form.cover_url" placeholder="https://..." />
        </el-form-item>
        <el-form-item label="作者">
          <el-input v-model="form.author" style="width: 220px" />
        </el-form-item>
        <el-form-item label="排序 / 置顶">
          <el-input-number v-model="form.sort" :min="0" :max="999" />
          <el-switch v-model="form.is_top" class="ml" active-text="置顶" />
        </el-form-item>
        <el-form-item v-if="!isEdit" label="立即发布">
          <el-switch v-model="form.publish" />
        </el-form-item>
        <el-form-item label="正文" required>
          <el-input v-model="form.content" type="textarea" :rows="16" placeholder="支持 Markdown 风格的纯文本" />
        </el-form-item>
      </el-form>
    </div>
  </div>
</template>

<style scoped>
.mb {
  margin-bottom: 12px;
}

.ml {
  margin-left: 12px;
}
</style>
