<template>
  <view class="empty">
    <view class="empty-icon">
      <view class="empty-line" />
      <view class="empty-line short" />
      <view class="empty-line" />
    </view>
    <text class="empty-text">{{ text }}</text>
    <view v-if="actionText" class="empty-action" @tap="$emit('action')">{{ actionText }}</view>
  </view>
</template>

<script>
export default {
  name: 'EmptyState',
  props: {
    text: { type: String, default: '暂无内容' },
    actionText: { type: String, default: '' }
  },
  emits: ['action']
}
</script>

<style scoped>
.empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 90rpx 24rpx;
}

.empty-icon {
  width: 108rpx;
  height: 132rpx;
  border: 4rpx solid #e2e8f0;
  border-radius: 16rpx;
  padding: 28rpx 18rpx;
  box-sizing: border-box;
}

.empty-line {
  height: 8rpx;
  border-radius: 4rpx;
  background: #e2e8f0;
  margin-bottom: 14rpx;
}

.empty-line.short {
  width: 60%;
}

.empty-text {
  margin-top: 28rpx;
  font-size: 26rpx;
  color: #94a3b8;
  text-align: center;
}

.empty-action {
  margin-top: 30rpx;
  height: 68rpx;
  padding: 0 40rpx;
  border-radius: 34rpx;
  background: #eff6ff;
  color: #2563eb;
  font-size: 26rpx;
  display: flex;
  align-items: center;
}
</style>
