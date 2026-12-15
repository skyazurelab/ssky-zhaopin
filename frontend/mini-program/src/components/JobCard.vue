<template>
  <view class="job-card" @tap="$emit('tap', job)">
    <view class="row-between">
      <view class="job-title ellipsis">{{ job.title }}</view>
      <text class="salary">{{ salaryText(job.salary) }}</text>
    </view>
    <view class="row company-line">
      <image v-if="job.company && job.company.logo_url" :src="job.company.logo_url" class="logo" mode="aspectFill" />
      <view v-else class="logo logo-text">{{ companyInitial }}</view>
      <text class="company ellipsis">{{ companyName }}</text>
      <text v-if="job.company && job.company.verified" class="verified">已认证</text>
    </view>
    <view class="tags">
      <text v-if="job.city" class="tag">{{ job.city.name }}</text>
      <text v-if="job.experience_level" class="tag">{{ experienceText(job.experience_level) }}</text>
      <text v-if="job.education_level" class="tag">{{ educationText(job.education_level) }}</text>
      <text v-if="job.employment_type" class="tag">{{ employmentText(job.employment_type) }}</text>
      <text v-if="job.category" class="tag tag-primary">{{ job.category.name }}</text>
    </view>
    <view v-if="showMeta" class="row-between meta">
      <text class="tiny muted">{{ job.published_at ? relativeTime(job.published_at) : '刚刚刷新' }}</text>
      <text v-if="job.application_count" class="tiny muted">{{ job.application_count }} 人投递</text>
    </view>
  </view>
</template>

<script>
import {
  educationText,
  employmentText,
  experienceText,
  relativeTime,
  salaryText
} from '@/utils/format'

export default {
  name: 'JobCard',
  props: {
    job: {
      type: Object,
      required: true
    },
    showMeta: {
      type: Boolean,
      default: true
    }
  },
  emits: ['tap'],
  computed: {
    companyName() {
      const company = this.job.company || {}
      return company.short_name || company.name || '企业'
    },
    companyInitial() {
      return this.companyName.slice(0, 1)
    }
  },
  methods: {
    salaryText,
    experienceText,
    educationText,
    employmentText,
    relativeTime
  }
}
</script>

<style scoped>
.job-card {
  background: var(--card);
  border-radius: 24rpx;
  padding: 28rpx;
  margin-bottom: 20rpx;
  box-shadow: 0 6rpx 24rpx rgba(15, 23, 42, 0.04);
}

.job-title {
  font-size: 32rpx;
  font-weight: 600;
  color: var(--ink);
  flex: 1;
  margin-right: 20rpx;
}

.company-line {
  margin-top: 18rpx;
}

.logo {
  width: 40rpx;
  height: 40rpx;
  border-radius: 10rpx;
  margin-right: 12rpx;
  flex-shrink: 0;
}

.logo-text {
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--primary-soft);
  color: var(--primary);
  font-size: 22rpx;
}

.company {
  font-size: 26rpx;
  color: var(--ink-soft);
  max-width: 60%;
}

.verified {
  margin-left: 10rpx;
  padding: 2rpx 10rpx;
  border-radius: 6rpx;
  background: var(--primary-soft);
  color: var(--primary);
  font-size: 20rpx;
}

.tags {
  margin-top: 18rpx;
}

.meta {
  margin-top: 18rpx;
}
</style>
