<script setup lang="ts">
import { computed } from 'vue'
import type { StatusMeta } from '@/dict/status'

const props = defineProps<{
  value?: string | null
  dict: Record<string, StatusMeta>
}>()

const meta = computed<StatusMeta>(() => {
  if (!props.value) return { label: '—', tone: 'info' }
  return props.dict[props.value] ?? { label: props.value, tone: 'info' }
})

const typeMap: Record<string, string> = {
  success: 'success',
  warning: 'warning',
  danger: 'danger',
  primary: 'primary',
  info: 'info'
}
</script>

<template>
  <el-tag :type="typeMap[meta.tone] as any" size="small" effect="light">{{ meta.label }}</el-tag>
</template>
