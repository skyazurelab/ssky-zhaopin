<script setup lang="ts">
import { computed } from 'vue'
import { usePermission } from '@/composables/usePermission'

const props = defineProps<{
  code: string | string[]
  type?: 'primary' | 'success' | 'warning' | 'danger' | 'info' | 'default'
  size?: 'large' | 'default' | 'small'
  plain?: boolean
  disabled?: boolean
  loading?: boolean
  hideWhenDenied?: boolean
}>()

const { can, readonly } = usePermission()
const allowed = computed(() => can(props.code) && !readonly.value)
</script>

<template>
  <el-button
    v-if="allowed || !hideWhenDenied"
    :type="type"
    :size="size"
    :plain="plain"
    :disabled="disabled || !allowed"
    :loading="loading"
  >
    <slot />
  </el-button>
</template>
