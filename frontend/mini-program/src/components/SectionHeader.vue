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
  color: #0f172a;
}

.subtitle-text {
  margin-left: 14rpx;
  font-size: 22rpx;
  color: #94a3b8;
}

.more {
  font-size: 24rpx;
  color: #64748b;
}

.arrow {
  margin-left: 6rpx;
  color: #cbd5e1;
}
</style>
