<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import {
  adminCreateSensitiveWord,
  adminDeleteSensitiveWord,
  adminImportSensitiveWords,
  adminListSensitiveWords,
  adminTestSensitiveWords,
  adminUpdateSensitiveWord,
  type SensitiveTestResult,
  type SensitiveWord
} from '@recruit/sdk'
import { adminClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import DataTable, { type TableColumn } from '@/components/DataTable.vue'
import StatusTag from '@/components/StatusTag.vue'
import PermissionButton from '@/components/PermissionButton.vue'
import { useTable } from '@/composables/useTable'
import { SENSITIVE_LEVEL } from '@/dict/status'
import { formatDateTime } from '@/utils/format'
import { errorMessage } from '@/utils/error'

const CATEGORY_LABEL: Record<string, string> = {
  politics: '涉政',
  porn: '色情',
  violence: '暴恐',
  fraud: '欺诈',
  ad: '广告',
  other: '其他'
}

const LEVEL_OPTIONS = [
  { value: 'block', label: '拦截' },
  { value: 'review', label: '人工审核' }
]

const keyword = ref('')
const category = ref('')
const level = ref('')
const enabled = ref('')

const columns: TableColumn[] = [
  { prop: 'id', label: 'ID', width: 70 },
  { prop: 'keyword', label: '敏感词', minWidth: 180 },
  { prop: 'category', label: '分类', width: 110 },
  { prop: 'level', label: '处理方式', width: 120 },
  { prop: 'enabled', label: '启用', width: 90 },
  { prop: 'hit_count', label: '命中次数', width: 100 },
  { prop: 'updated_at', label: '更新时间', width: 160 }
]

const { rows, total, page, pageSize, loading, error, load, reload, setPage, setPageSize } = useTable<any>(
  (query) =>
    adminListSensitiveWords(adminClient, {
      query: {
        keyword: keyword.value || undefined,
        category: (category.value || undefined) as any,
        level: (level.value || undefined) as any,
        enabled: enabled.value === '' ? undefined : enabled.value === 'true',
        ...query
      }
    }),
  { immediate: false }
)

const dialog = reactive({ open: false, saving: false, id: 0 })
const form = reactive({ keyword: '', category: 'other', level: 'review', enabled: true })

const importDialog = reactive({ open: false, saving: false, mode: 'merge', text: '', category: 'other', level: 'review' })
const importResult = ref<string>('')

const testDialog = reactive({ open: false, testing: false, text: '' })
const testResult = ref<SensitiveTestResult | null>(null)

function search() {
  reload()
}

function resetFilters() {
  keyword.value = ''
  category.value = ''
  level.value = ''
  enabled.value = ''
  reload()
}

function openCreate() {
  dialog.id = 0
  form.keyword = ''
  form.category = 'other'
  form.level = 'review'
  form.enabled = true
  dialog.open = true
}

function openEdit(row: SensitiveWord) {
  dialog.id = row.id
  form.keyword = row.keyword
  form.category = row.category
  form.level = row.level
  form.enabled = row.enabled
  dialog.open = true
}

async function save() {
  if (!form.keyword.trim()) {
    ElMessage.warning('请填写敏感词')
    return
  }
  dialog.saving = true
  try {
    const body = {
      keyword: form.keyword.trim(),
      category: form.category as any,
      level: form.level as any,
      enabled: form.enabled
    }
    if (dialog.id) await adminUpdateSensitiveWord(adminClient, { id: dialog.id, body })
    else await adminCreateSensitiveWord(adminClient, { body })
    ElMessage.success('已保存')
    dialog.open = false
    await load()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    dialog.saving = false
  }
}

async function remove(row: SensitiveWord) {
  try {
    await ElMessageBox.confirm(`确认删除敏感词「${row.keyword}」？`, '删除确认', { type: 'warning' })
  } catch {
    return
  }
  try {
    await adminDeleteSensitiveWord(adminClient, { id: row.id })
    ElMessage.success('已删除')
    await load()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  }
}

function openImport() {
  importDialog.text = ''
  importDialog.mode = 'merge'
  importDialog.category = 'other'
  importDialog.level = 'review'
  importResult.value = ''
  importDialog.open = true
}

async function runImport() {
  const keywords = importDialog.text
    .split(/[\r\n,，]+/)
    .map((item) => item.trim())
    .filter(Boolean)
  if (!keywords.length) {
    ElMessage.warning('请粘贴需要导入的敏感词，每行一个')
    return
  }
  importDialog.saving = true
  try {
    const result = await adminImportSensitiveWords(adminClient, {
      body: {
        mode: importDialog.mode as any,
        items: keywords.map((item) => ({
          keyword: item,
          category: importDialog.category as any,
          level: importDialog.level as any
        }))
      }
    })
    importResult.value = `新增 ${result.created} 条，更新 ${result.updated} 条，跳过 ${result.skipped} 条`
    if (result.invalid?.length) importResult.value += `；非法 ${result.invalid.length} 条`
    ElMessage.success('导入完成')
    await load()
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    importDialog.saving = false
  }
}

function openTest() {
  testDialog.text = ''
  testResult.value = null
  testDialog.open = true
}

async function runTest() {
  if (!testDialog.text.trim()) {
    ElMessage.warning('请输入待检测文本')
    return
  }
  testDialog.testing = true
  try {
    testResult.value = await adminTestSensitiveWords(adminClient, { body: { text: testDialog.text } })
  } catch (err) {
    ElMessage.error(errorMessage(err))
  } finally {
    testDialog.testing = false
  }
}

onMounted(load)
</script>

<template>
  <div class="page">
    <PageHeader title="敏感词" description="内容审核使用的敏感词库，支持拦截与人工审核两档">
      <el-button @click="openTest">测试文本</el-button>
      <PermissionButton code="sensitive_word.import" plain @click="openImport">批量导入</PermissionButton>
      <PermissionButton code="sensitive_word.create" type="primary" @click="openCreate">新增敏感词</PermissionButton>
    </PageHeader>

    <div class="panel">
      <div class="filters">
        <el-input v-model="keyword" placeholder="敏感词" clearable style="width: 200px" @keyup.enter="search" />
        <el-select v-model="category" placeholder="分类" clearable style="width: 140px">
          <el-option v-for="(label, value) in CATEGORY_LABEL" :key="value" :label="label" :value="value" />
        </el-select>
        <el-select v-model="level" placeholder="处理方式" clearable style="width: 150px">
          <el-option v-for="item in LEVEL_OPTIONS" :key="item.value" :label="item.label" :value="item.value" />
        </el-select>
        <el-select v-model="enabled" placeholder="启用状态" clearable style="width: 140px">
          <el-option label="启用" value="true" />
          <el-option label="停用" value="false" />
        </el-select>
        <el-button type="primary" @click="search">查询</el-button>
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
        <template #cell-category="{ row }">{{ CATEGORY_LABEL[row.category] || row.category }}</template>
        <template #cell-level="{ row }"><StatusTag :value="row.level" :dict="SENSITIVE_LEVEL" /></template>
        <template #cell-enabled="{ row }">
          <el-tag size="small" :type="row.enabled ? 'success' : 'info'" effect="light">{{ row.enabled ? '启用' : '停用' }}</el-tag>
        </template>
        <template #cell-updated_at="{ row }">{{ formatDateTime(row.updated_at) }}</template>
        <template #actions="{ row }">
          <PermissionButton code="sensitive_word.update" link type="primary" @click="openEdit(row)">编辑</PermissionButton>
          <PermissionButton code="sensitive_word.delete" link type="danger" @click="remove(row)">删除</PermissionButton>
        </template>
      </DataTable>
    </div>

    <el-dialog v-model="dialog.open" :title="dialog.id ? '编辑敏感词' : '新增敏感词'" width="480px">
      <el-form label-width="92px">
        <el-form-item label="敏感词" required><el-input v-model="form.keyword" maxlength="64" /></el-form-item>
        <el-form-item label="分类">
          <el-select v-model="form.category" style="width: 200px">
            <el-option v-for="(label, value) in CATEGORY_LABEL" :key="value" :label="label" :value="value" />
          </el-select>
        </el-form-item>
        <el-form-item label="处理方式">
          <el-radio-group v-model="form.level">
            <el-radio-button v-for="item in LEVEL_OPTIONS" :key="item.value" :value="item.value">{{ item.label }}</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="启用"><el-switch v-model="form.enabled" /></el-form-item>
      </el-form>
      <template #footer>
        <el-button @click="dialog.open = false">取消</el-button>
        <el-button type="primary" :loading="dialog.saving" @click="save">保存</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="importDialog.open" title="批量导入敏感词" width="560px">
      <el-form label-width="96px">
        <el-form-item label="导入方式">
          <el-radio-group v-model="importDialog.mode">
            <el-radio-button value="merge">已存在则更新</el-radio-button>
            <el-radio-button value="skip">已存在则跳过</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="默认分类">
          <el-select v-model="importDialog.category" style="width: 180px">
            <el-option v-for="(label, value) in CATEGORY_LABEL" :key="value" :label="label" :value="value" />
          </el-select>
        </el-form-item>
        <el-form-item label="默认方式">
          <el-radio-group v-model="importDialog.level">
            <el-radio-button v-for="item in LEVEL_OPTIONS" :key="item.value" :value="item.value">{{ item.label }}</el-radio-button>
          </el-radio-group>
        </el-form-item>
        <el-form-item label="词条">
          <el-input v-model="importDialog.text" type="textarea" :rows="8" placeholder="每行一个，或用逗号分隔" />
        </el-form-item>
      </el-form>
      <el-alert v-if="importResult" type="success" :closable="false" :title="importResult" />
      <template #footer>
        <el-button @click="importDialog.open = false">关闭</el-button>
        <el-button type="primary" :loading="importDialog.saving" @click="runImport">开始导入</el-button>
      </template>
    </el-dialog>

    <el-dialog v-model="testDialog.open" title="敏感词测试" width="560px">
      <el-input v-model="testDialog.text" type="textarea" :rows="6" placeholder="粘贴待检测文本" />
      <div v-if="testResult" class="test-result">
        <el-tag :type="testResult.action === 'block' ? 'danger' : testResult.action === 'review' ? 'warning' : 'success'" effect="dark">
          结论：{{ testResult.action === 'block' ? '拦截' : testResult.action === 'review' ? '转人工审核' : '通过' }}
        </el-tag>
        <el-table v-if="testResult.matches.length" :data="testResult.matches" size="small" border class="mt8">
          <el-table-column prop="keyword" label="命中词" width="140" />
          <el-table-column label="分类" width="100">
            <template #default="{ row }">{{ CATEGORY_LABEL[row.category] || row.category }}</template>
          </el-table-column>
          <el-table-column label="处理" width="110">
            <template #default="{ row }"><StatusTag :value="row.level" :dict="SENSITIVE_LEVEL" /></template>
          </el-table-column>
        </el-table>
        <div v-else class="muted mt8">未命中任何敏感词</div>
      </div>
      <template #footer>
        <el-button @click="testDialog.open = false">关闭</el-button>
        <el-button type="primary" :loading="testDialog.testing" @click="runTest">检测</el-button>
      </template>
    </el-dialog>
  </div>
</template>

<style scoped>
.mt8 {
  margin-top: 8px;
}

.test-result {
  margin-top: 12px;
}
</style>
