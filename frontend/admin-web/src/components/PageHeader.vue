<script setup lang="ts">
defineProps<{ title: string; description?: string }>()
</script>

<template>
  <div class="page-title">
    <div>
      <h2>{{ title }}</h2>
      <div v-if="description" class="sub">{{ description }}</div>
    </div>
    <div class="actions">
      <slot />
    </div>
  </div>
</template>

<style scoped>
.actions {
  display: flex;
  align-items: center;
  gap: 8px;
}
</style>
