<script setup lang="ts">
import { computed, onMounted, reactive, ref } from 'vue'
import { ElMessage } from 'element-plus'
import { adminListNotificationTemplates, adminSaveNotificationTemplate, type NotificationTemplate } from '@recruit/sdk'
import { adminClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import PermissionButton from '@/components/PermissionButton.vue'
import { formatDateTime } from '@/utils/format'
import { errorMessage } from '@/utils/error'

const CHANNEL_LABEL: Record<string, string> = {
  inapp: '站内信',
  sms: '短信',
  email: '邮件',
  wechat_subscribe: '微信订阅消息'
}

const items = ref<NotificationTemplate[]>([])
const loading = ref(false)
const errorText = ref('')
const codeFilter = ref('')
const channelFilter = ref('')

const dialog = reactive({ open: false, saving: false, code: '' })
const form = reactive({ title: '', body: '', enabled: true })

const filtered = computed(() => {
  return items.value.filter((item) => {
    if (codeFilter.value && !item.code.includes(codeFilter.value.trim())) return false
    if (channelFilter.value && item.channel !== channelFilter.value) return false
    return true
  })
})

async function load() {
  loading.value = true
  errorText.value = ''
  try {
    const result = await adminListNotificationTemplates(adminClient, {})
    items.value = result.list ?? []
  } catch (error) {
    errorText.value = errorMessage(error)
  } finally {
    loading.value = false
  }
}

function openEdit(row: NotificationTemplate) {
  dialog.code = row.code
  form.title = row.title
  form.body = row.body
  form.enabled = row.enabled
  dialog.open = true
}

async function save() {
  if (!form.title.trim() || !form.body.trim()) {
    ElMessage.warning('请填写模板标题与正文')
    return
  }
  dialog.saving = true
  try {
    await adminSaveNotificationTemplate(adminClient, {
      code: dialog.code,
      body: { title: form.title.trim(), body: form.body.trim(), enabled: form.enabled }
    })
    ElMessage.success('模板已保存')
    dialog.open = false
    await load()
  } catch (error) {
    ElMessage.error(errorMessage(error))
  } finally {
    dialog.saving = false
  }
}

onMounted(load)
</script>

<template>
  <div class="page">
    <PageHeader title="通知模板" description="按场景维护站内信 / 短信 / 邮件 / 微信模板；正文变量使用双花括号包裹变量名">
      <el-button @click="load">刷新</el-button>
    </PageHeader>

    <el-alert v-if="errorText" type="error" show-icon :closable="false" :title="errorText" />

    <div class="panel">
      <div class="filters">
        <el-input v-model="codeFilter" placeholder="模板编码关键词" clearable style="width: 220px" />
        <el-select v-model="channelFilter" placeholder="渠道" clearable style="width: 170px">
          <el-option v-for="(label, value) in CHANNEL_LABEL" :key="value" :label="label" :value="value" />
        </el-select>
      </div>

      <el-table v-loading="loading" :data="filtered" border stripe>
        <el-table-column prop="code" label="模板编码" width="160" />
        <el-table-column prop="name" label="场景" width="110" />
        <el-table-column label="渠道" width="100">
          <template #default="{ row }">{{ CHANNEL_LABEL[row.channel] || row.channel }}</template>
        </el-table-column>
        <el-table-column prop="title" label="标题" min-width="160" show-overflow-tooltip />
        <el-table-column prop="body" label="正文" min-width="180" show-overflow-tooltip />
        <el-table-column label="变量" min-width="100">
          <template #default="{ row }">
            <el-tag v-for="item in row.variables ?? []" :key="item" size="small" class="tag-gap" effect="plain">
              {{ item }}
            </el-tag>
            <span v-if="!(row.variables ?? []).length" class="muted">—</span>
          </template>
        </el-table-column>
        <el-table-column label="启用" width="80">
          <template #default="{ row }">
            <el-tag size="small" :type="row.enabled ? 'success' : 'info'" effect="light">{{ row.enabled ? '启用' : '停用' }}</el-tag>
          </template>
        </el-table-column>
        <el-table-column label="更新时间" width="140">
          <template #default="{ row }">{{ formatDateTime(row.updated_at) }}</template>
        </el-table-column>
        <el-table-column label="操作" width="90" fixed="right">
          <template #default="{ row }">
            <PermissionButton code="notification.template" link type="primary" @click="openEdit(row)">编辑</PermissionButton>
          </template>
        </el-table-column>
      </el-table>
      <div class="muted mt8">共 {{ filtered.length }} 个模板</div>
    </div>

    <el-dialog v-model="dialog.open" :title="`编辑模板 · ${dialog.code}`" width="640px">
      <el-form label-width="80px">
        <el-form-item label="标题" required><el-input v-model="form.title" maxlength="120" show-word-limit /></el-form-item>
        <el-form-item label="正文" required>
          <el-input v-model="form.body" type="textarea" :rows="7" maxlength="1000" show-word-limit />
        </el-form-item>
        <el-form-item label="启用">
          <el-switch v-model="form.enabled" active-text="启用" inactive-text="停用" />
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
.tag-gap {
  margin-right: 4px;
}

.mt8 {
  margin-top: 8px;
}
</style>
