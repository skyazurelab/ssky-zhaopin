<script setup lang="ts">
import { computed, ref, watch } from 'vue'
import { ElMessage } from 'element-plus'

// 注意：boolean 类型 prop 未传时 Vue 会强制转成 false，导致“必填原因”校验被整体关掉，
// 因此这里必须用 withDefaults 显式给出默认值。
const props = withDefaults(
  defineProps<{
    modelValue: boolean
    title: string
    label?: string
    confirmText?: string
    minLength?: number
    requireReason?: boolean
    loading?: boolean
  }>(),
  {
    label: undefined,
    confirmText: undefined,
    minLength: 5,
    requireReason: true,
    loading: false
  }
)

const emit = defineEmits<{
  (e: 'update:modelValue', value: boolean): void
  (e: 'confirm', reason: string): void
}>()

const reason = ref('')
const minLength = computed(() => props.minLength ?? 5)
const requireReason = computed(() => props.requireReason)

watch(
  () => props.modelValue,
  (open) => {
    if (open) reason.value = ''
  }
)

function close() {
  emit('update:modelValue', false)
}

function confirm() {
  const text = reason.value.trim()
  if (requireReason.value && text.length < minLength.value) {
    ElMessage.warning(`请填写至少 ${minLength.value} 个字的说明`)
    return
  }
  emit('confirm', text)
}
</script>

<template>
  <el-dialog :model-value="modelValue" :title="title" width="440px" @update:model-value="emit('update:modelValue', $event)">
    <el-form label-position="top">
      <el-form-item :label="label || '原因 / 备注'" :required="requireReason">
        <el-input v-model="reason" type="textarea" :rows="4" maxlength="200" show-word-limit placeholder="请填写具体原因，将记录在审计日志中" />
      </el-form-item>
    </el-form>
    <template #footer>
      <el-button @click="close">取消</el-button>
      <el-button type="primary" :loading="loading" @click="confirm">{{ confirmText || '确认' }}</el-button>
    </template>
  </el-dialog>
</template>
