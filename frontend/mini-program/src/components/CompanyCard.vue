<template>
  <view class="company-card" @tap="$emit('tap', company)">
    <image v-if="company.logo_url" :src="company.logo_url" class="logo" mode="aspectFill" />
    <view v-else class="logo logo-text">{{ initial }}</view>
    <view class="grow">
      <view class="row">
        <text class="name ellipsis">{{ company.name }}</text>
        <text v-if="company.verified" class="verified">已认证</text>
      </view>
      <view class="tags">
        <text v-if="company.industry" class="tag">{{ company.industry.name }}</text>
        <text v-if="company.scale" class="tag">{{ companyScaleText(company.scale) }}</text>
        <text v-if="company.city" class="tag">{{ company.city.name }}</text>
      </view>
    </view>
    <text v-if="company.job_count" class="count">{{ company.job_count }} 个职位</text>
  </view>
</template>

<script>
import { companyScaleText } from '@/utils/format'

export default {
  name: 'CompanyCard',
  props: {
    company: {
      type: Object,
      required: true
    }
  },
  emits: ['tap'],
  computed: {
    initial() {
      return String(this.company.name || '企').slice(0, 1)
    }
  },
  methods: {
    companyScaleText
  }
}
</script>

<style scoped>
.company-card {
  display: flex;
  align-items: center;
  background: var(--card);
  border-radius: 24rpx;
  padding: 28rpx;
  margin-bottom: 20rpx;
}

.logo {
  width: 96rpx;
  height: 96rpx;
  border-radius: 20rpx;
  margin-right: 24rpx;
  flex-shrink: 0;
}

.logo-text {
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--primary-soft);
  color: var(--primary);
  font-size: 38rpx;
  font-weight: 600;
}

.name {
  font-size: 30rpx;
  font-weight: 600;
  max-width: 70%;
}

.verified {
  margin-left: 10rpx;
  padding: 2rpx 10rpx;
  border-radius: 6rpx;
  background: var(--primary-soft);
  color: var(--primary);
  font-size: 20rpx;
  flex-shrink: 0;
}

.tags {
  margin-top: 14rpx;
}

.count {
  font-size: 22rpx;
  color: var(--primary);
  margin-left: 16rpx;
  flex-shrink: 0;
}
</style>
