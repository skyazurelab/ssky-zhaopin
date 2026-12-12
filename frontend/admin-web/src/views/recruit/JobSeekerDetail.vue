<template>
  <div class="page-container">
    <a-card title="求职者详情">
      <p>功能开发中，敬请期待。</p>
    </a-card>
  </div>
</template>

<script setup lang="ts">
// TODO: 实现求职者详情页
import { useRoute } from 'vue-router'
const route = useRoute()
console.log('JobSeeker ID:', route.params.id)
</script>
