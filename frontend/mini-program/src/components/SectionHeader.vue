<template>
  <view class="section-header">
    <view class="row">
      <text class="title">{{ title }}</text>
      <text v-if="subtitle" class="subtitle-text">{{ subtitle }}</text>
    </view>
    <view v-if="more" class="more" @tap="$emit('more')">
      <text>{{ moreText }}</text>
      <text class="arrow">›</text>
    </view>
  </view>
</template>

<script>
export default {
  name: 'SectionHeader',
  props: {
    title: { type: String, default: '' },
    subtitle: { type: String, default: '' },
    more: { type: Boolean, default: false },
    moreText: { type: String, default: '更多' }
  },
  emits: ['more']
}
</script>

<style scoped>
.section-header {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 8rpx 0 20rpx;
}

.title {
  font-size: 32rpx;
  font-weight: 600;
  color: var(--ink);
}

.subtitle-text {
  margin-left: 14rpx;
  font-size: 22rpx;
  color: var(--muted);
}

.more {
  font-size: 24rpx;
  color: var(--placeholder);
}

.arrow {
  margin-left: 6rpx;
  color: var(--line-strong);
}
</style>
