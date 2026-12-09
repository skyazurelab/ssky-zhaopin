<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { usePermission } from '@/composables/usePermission'

export interface SectionTab {
  label: string
  path: string
  permission?: string
}

const props = defineProps<{ tabs: SectionTab[] }>()
const route = useRoute()
const router = useRouter()
const { can } = usePermission()

const visible = computed(() => props.tabs.filter((tab) => can(tab.permission)))
const active = computed(() => props.tabs.find((tab) => route.path.startsWith(tab.path))?.path ?? '')
</script>

<template>
  <el-tabs class="section-tabs" :model-value="active" @tab-change="(path: string | number) => router.push(String(path))">
    <el-tab-pane v-for="tab in visible" :key="tab.path" :label="tab.label" :name="tab.path" />
  </el-tabs>
</template>
