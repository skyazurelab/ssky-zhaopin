<template>
  <view class="page">
    <view class="card gate">
      <view class="gate-icon">求职</view>
      <text class="gate-title">{{ title }}</text>
      <text class="gate-text">{{ text }}</text>
      <button class="btn gate-btn" @tap="$emit('login')">登录 / 注册</button>
    </view>
  </view>
</template>

<script>
export default {
  name: 'AuthGate',
  props: {
    title: { type: String, default: '登录后查看' },
    text: { type: String, default: '登录后可使用完整求职服务' }
  },
  emits: ['login']
}
</script>

<style scoped>
.gate {
  margin-top: 160rpx;
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 60rpx 40rpx;
}

.gate-icon {
  width: 120rpx;
  height: 120rpx;
  border-radius: 32rpx;
  background: var(--primary-soft);
  color: var(--primary);
  font-size: 32rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  font-weight: 600;
}

.gate-title {
  margin-top: 32rpx;
  font-size: 34rpx;
  font-weight: 600;
}

.gate-text {
  margin-top: 14rpx;
  font-size: 26rpx;
  color: var(--muted);
}

.gate-btn {
  margin-top: 44rpx;
  width: 100%;
}
</style>
