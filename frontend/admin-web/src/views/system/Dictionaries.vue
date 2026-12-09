<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { ElMessage, ElMessageBox } from 'element-plus'
import { adminReplaceDictionary, apiGetDictionary, type DictionaryGroup, type DictionaryItem } from '@recruit/sdk'
import { adminClient } from '@/api/client'
import PageHeader from '@/components/PageHeader.vue'
import PermissionButton from '@/components/PermissionButton.vue'
import { errorMessage, isApiError } from '@/utils/error'

const GROUPS: { value: DictionaryGroup; label: string }[] = [
  { value: 'gender', label: '性别' },
  { value: 'education', label: '学历' },
  { value: 'experience', label: '工作经验' },
  { value: 'company_scale', label: '企业规模' },
  { value: 'financing_stage', label: '融资阶段' },
  { value: 'salary_unit', label: '薪资单位' },
  { value: 'job_status', label: '职位状态' },
  { value: 'application_status', label: '投递状态' },
  { value: 'interview_status', label: '面试状态' },
  { value: 'invoice_type', label: '发票类型' },
  { value: 'feedback_type', label: '反馈类型' },
  { value: 'complaint_reason', label: '投诉原因' }
]

const group = ref<DictionaryGroup>('education')
const items = ref<DictionaryItem[]>([])
const loading = ref(false)
const saving = ref(false)
const errorText = ref('')
const note = ref('')

const groupLabel = computed(() => GROUPS.find((item) => item.value === group.value)?.label ?? group.value)

async function load() {
  loading.value = true
  errorText.value = ''
  note.value = ''
  try {
    const result = await apiGetDictionary(adminClient, { group: group.value })
    items.value = (result.list ?? []).map((item) => ({ ...item }))
  } catch (error) {
    // 404 表示该分组尚未初始化，前端允许直接新增后保存
    if (isApiError(error) && error.status === 404) {
      items.value = []
      note.value = '该分组暂未初始化，新增条目后保存即可创建'
    } else {
      errorText.value = errorMessage(error)
      items.value = []
    }
  } finally {
    loading.value = false
  }
}

function addRow() {
  const maxSort = items.value.reduce((max, item) => Math.max(max, Number(item.sort) || 0), 0)
  items.value.push({ value: '', label: '', sort: maxSort + 10, extra: null })
}

function removeRow(index: number) {
  items.value.splice(index, 1)
}

function move(index: number, step: number) {
  const target = index + step
  if (target < 0 || target >= items.value.length) return
  const list = items.value
  const [row] = list.splice(index, 1)
  list.splice(target, 0, row)
  list.forEach((item, idx) => {
    item.sort = (idx + 1) * 10
  })
}

async function save() {
  if (!items.value.length) {
    ElMessage.warning('字典至少保留一项')
    return
  }
  const payload: DictionaryItem[] = []
  const seen = new Set<string>()
  for (const [index, item] of items.value.entries()) {
    const value = String(item.value ?? '').trim()
    const label = String(item.label ?? '').trim()
    if (!value || !label) {
      ElMessage.warning(`第 ${index + 1} 行的值或名称未填写`)
      return
    }
    if (seen.has(value)) {
      ElMessage.warning(`值「${value}」重复`)
      return
    }
    seen.add(value)
    payload.push({ value, label, sort: Number(item.sort) || (index + 1) * 10, extra: item.extra ?? null })
  }
  try {
    await ElMessageBox.confirm(`将整组覆盖「${groupLabel.value}」字典（${payload.length} 项），确认保存？`, '保存字典', {
      type: 'warning'
    })
  } catch {
    return
  }
  saving.value = true
  try {
    await adminReplaceDictionary(adminClient, { group: group.value, body: { items: payload } })
    ElMessage.success('字典已保存')
    await load()
  } catch (error) {
    ElMessage.error(errorMessage(error))
  } finally {
    saving.value = false
  }
}

function changeGroup(value: string | number) {
  group.value = value as DictionaryGroup
  load()
}

onMounted(load)
</script>

<template>
  <div class="page">
    <PageHeader title="数据字典" description="字典由后端整组覆盖写入，保存后立即影响 C 端与企业端的下拉选项">
      <PermissionButton code="dictionary.update" type="primary" :loading="saving" @click="save">保存当前分组</PermissionButton>
    </PageHeader>

    <el-alert v-if="errorText" type="error" show-icon :closable="false" :title="errorText" />

    <div class="panel">
      <div class="filters">
        <el-select :model-value="group" style="width: 180px" @change="changeGroup">
          <el-option v-for="item in GROUPS" :key="item.value" :label="`${item.label}（${item.value}）`" :value="item.value" />
        </el-select>
        <el-button @click="load">重新加载</el-button>
        <el-button type="primary" plain @click="addRow">新增一项</el-button>
      </div>
      <el-alert v-if="note" class="mb12" type="info" :closable="false" show-icon :title="note" />

      <el-table v-loading="loading" :data="items" border stripe>
        <el-table-column label="#" width="60">
          <template #default="{ $index }">{{ $index + 1 }}</template>
        </el-table-column>
        <el-table-column label="值（value）" min-width="180">
          <template #default="{ row }"><el-input v-model="row.value" size="small" maxlength="64" /></template>
        </el-table-column>
        <el-table-column label="名称（label）" min-width="180">
          <template #default="{ row }"><el-input v-model="row.label" size="small" maxlength="64" /></template>
        </el-table-column>
        <el-table-column label="排序" width="130">
          <template #default="{ row }"><el-input-number v-model="row.sort" size="small" :min="0" :max="9999" :controls="false" /></template>
        </el-table-column>
        <el-table-column label="操作" width="180" fixed="right">
          <template #default="{ $index }">
            <el-button link type="primary" :disabled="$index === 0" @click="move($index, -1)">上移</el-button>
            <el-button link type="primary" :disabled="$index === items.length - 1" @click="move($index, 1)">下移</el-button>
            <el-button link type="danger" @click="removeRow($index)">删除</el-button>
          </template>
        </el-table-column>
      </el-table>
      <div class="muted mt8">当前分组 {{ groupLabel }} 共 {{ items.length }} 项；保存为整组覆盖，请确认无遗漏。</div>
    </div>
  </div>
</template>

<style scoped>
.mt8 {
  margin-top: 8px;
}

.mb12 {
  margin-bottom: 12px;
}
</style>
