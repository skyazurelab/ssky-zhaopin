<template>
  <view class="footer">
    <text v-if="loading">加载中…</text>
    <text v-else-if="finished && total > 0">没有更多了</text>
    <text v-else-if="!total" />
  </view>
</template>

<script>
export default {
  name: 'ListFooter',
  props: {
    loading: { type: Boolean, default: false },
    finished: { type: Boolean, default: false },
    total: { type: Number, default: 0 }
  }
}
</script>

<style scoped>
.footer {
  padding: 24rpx 0 8rpx;
  text-align: center;
  font-size: 22rpx;
  color: var(--muted);
}
</style>
