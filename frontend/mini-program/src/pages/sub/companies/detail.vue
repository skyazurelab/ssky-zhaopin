<template>
  <view class="page">
    <view v-if="detail" class="card head-card">
      <view class="row">
        <image v-if="company.logo_url" :src="company.logo_url" class="logo" mode="aspectFill" />
        <view v-else class="logo logo-text">{{ initial }}</view>
        <view class="grow">
          <view class="row">
            <text class="name">{{ company.name }}</text>
            <text v-if="company.verified" class="verified">已认证</text>
          </view>
          <view class="tags tags-row">
            <text v-if="company.industry" class="tag">{{ company.industry.name }}</text>
            <text v-if="company.scale" class="tag">{{ companyScaleText(company.scale) }}</text>
            <text v-if="company.financing_stage" class="tag">{{ financingText(company.financing_stage) }}</text>
          </view>
        </view>
      </view>
      <view class="stats">
        <view class="stat">
          <text class="stat-num">{{ detail.active_job_count || jobs.length }}</text>
          <text class="stat-label">在招职位</text>
        </view>
        <view class="stat">
          <text class="stat-num">{{ company.city ? company.city.name : '—' }}</text>
          <text class="stat-label">所在城市</text>
        </view>
      </view>
      <button class="btn btn-ghost chat" @tap="chat">与企业沟通</button>
    </view>

    <view v-if="detail" class="card">
      <view class="subtitle">企业介绍</view>
      <text class="intro">{{ company.description || '暂无企业介绍' }}</text>
      <view v-if="benefitTags.length" class="tags benefit-tags">
        <text v-for="tag in benefitTags" :key="tag" class="tag tag-accent">{{ tag }}</text>
      </view>
      <text v-if="company.address" class="address">{{ company.address }}</text>
    </view>

    <view class="section-title">在招职位</view>
    <JobCard v-for="job in jobs" :key="job.id" :job="job" @tap="openJob(job)" />
    <EmptyState v-if="!loading && !jobs.length" text="该企业暂无在招职位" />
    <view v-if="loading" class="spinner">加载中…</view>
  </view>
</template>

<script>
import { getCompany, openConversation } from '@/api'
import EmptyState from '@/components/EmptyState.vue'
import JobCard from '@/components/JobCard.vue'
import { companyScaleText, financingText } from '@/utils/format'
import { requireLogin } from '@/utils/navigation'
import { errorMessage, toast } from '@/utils/toast'

export default {
  components: { JobCard, EmptyState },
  data() {
    return {
      id: 0,
      detail: null,
      loading: false
    }
  },
  computed: {
    company() {
      return (this.detail && this.detail.company) || {}
    },
    jobs() {
      return (this.detail && this.detail.jobs) || []
    },
    benefitTags() {
      return (this.company && this.company.benefit_tags) || []
    },
    initial() {
      return String(this.company.name || '企').slice(0, 1)
    }
  },
  onLoad(options) {
    this.id = Number(options.id)
    this.load()
  },
  methods: {
    companyScaleText,
    financingText,
    async load() {
      this.loading = true
      try {
        this.detail = await getCompany(this.id, { job_limit: 20 })
      } catch (error) {
        toast(errorMessage(error, '企业信息加载失败'))
      } finally {
        this.loading = false
      }
    },
    async chat() {
      if (!requireLogin()) return
      const job = this.jobs[0]
      if (!job) {
        toast('该企业暂无可沟通职位')
        return
      }
      try {
        const conversation = await openConversation({ company_id: this.id, job_id: job.id })
        uni.navigateTo({
          url: `/pages/sub/messages/chat?id=${conversation.id}&name=${encodeURIComponent(
            this.company.name || '企业'
          )}`
        })
      } catch (error) {
        toast(errorMessage(error, '发起沟通失败'))
      }
    },
    openJob(job) {
      uni.navigateTo({ url: `/pages/sub/jobs/detail?id=${job.id}` })
    }
  }
}
</script>

<style scoped>
.head-card {
  padding: 32rpx;
}

.logo {
  width: 112rpx;
  height: 112rpx;
  border-radius: 24rpx;
  margin-right: 24rpx;
  flex-shrink: 0;
}

.logo-text {
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--primary-soft);
  color: var(--primary);
  font-size: 44rpx;
  font-weight: 600;
}

.name {
  font-size: 34rpx;
  font-weight: 700;
  max-width: 75%;
}

.verified {
  margin-left: 10rpx;
  padding: 2rpx 10rpx;
  border-radius: 6rpx;
  background: var(--primary-soft);
  color: var(--primary);
  font-size: 20rpx;
}

.tags-row {
  margin-top: 14rpx;
}

.stats {
  display: flex;
  margin-top: 28rpx;
  padding: 22rpx 0;
  border-radius: 16rpx;
  background: var(--bg);
}

.stat {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
}

.stat-num {
  font-size: 32rpx;
  font-weight: 700;
  color: var(--primary-strong);
}

.stat-label {
  margin-top: 6rpx;
  font-size: 22rpx;
  color: var(--muted);
}

.chat {
  margin-top: 24rpx;
}

.intro {
  display: block;
  margin-top: 16rpx;
  font-size: 26rpx;
  color: var(--ink-soft);
  line-height: 1.8;
}

.benefit-tags {
  margin-top: 18rpx;
}

.address {
  display: block;
  margin-top: 18rpx;
  font-size: 24rpx;
  color: var(--placeholder);
}

.section-title {
  margin: 30rpx 4rpx 16rpx;
  font-size: 30rpx;
  font-weight: 600;
}
</style>
