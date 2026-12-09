<script setup lang="ts">
import { computed, ref } from 'vue'
import { ElMessage } from 'element-plus'

const props = defineProps<{ value?: string | null }>()

const copied = ref(false)
const text = computed(() => props.value || '—')

async function copy() {
  if (!props.value) return
  try {
    await navigator.clipboard.writeText(props.value)
    copied.value = true
    ElMessage.success('trace_id 已复制')
    setTimeout(() => {
      copied.value = false
    }, 1500)
  } catch {
    ElMessage.warning('复制失败，请手动选中复制')
  }
}
</script>

<template>
  <span class="trace-id">
    <span class="mono">trace_id: {{ text }}</span>
    <el-button v-if="value" link type="primary" size="small" class="trace-copy" @click="copy">
      {{ copied ? '已复制' : '复制' }}
    </el-button>
  </span>
</template>

<style scoped>
.trace-id {
  display: inline-flex;
  align-items: center;
  gap: 8px;
}

.trace-copy {
  padding: 0;
}
</style>
