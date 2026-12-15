<template>
  <view class="page">
    <view v-if="detail" class="card">
      <view class="row-between">
        <view class="grow">
          <view class="job-title">{{ detail.job && detail.job.title }}</view>
          <view class="company">{{ (detail.company && detail.company.name) || '' }}</view>
        </view>
        <text class="status" :class="`status-${statusTone(detail.status)}`">
          {{ applicationStatusText(detail.status) }}
        </text>
      </view>
      <view class="row actions">
        <button class="btn btn-sm btn-line" @tap="openJob">查看职位</button>
        <button v-if="canWithdraw" class="btn btn-sm btn-danger" @tap="withdraw">撤回投递</button>
      </view>
    </view>

    <view v-if="detail" class="card">
      <view class="subtitle">投递信息</view>
      <view class="info-row">
        <text class="muted small">投递时间</text>
        <text>{{ formatDateTime(detail.created_at) }}</text>
      </view>
      <view class="info-row">
        <text class="muted small">简历</text>
        <text>{{ (detail.resume && detail.resume.title) || '未关联简历' }}</text>
      </view>
      <view v-if="detail.user_remark" class="info-row">
        <text class="muted small">我的备注</text>
        <text class="align-right">{{ detail.user_remark }}</text>
      </view>
      <view v-if="detail.company_remark" class="info-row">
        <text class="muted small">企业留言</text>
        <text class="align-right">{{ detail.company_remark }}</text>
      </view>
    </view>

    <view class="card">
      <view class="subtitle">进度时间线</view>
      <view class="timeline">
        <view v-for="(event, index) in events" :key="event.id || index" class="event">
          <view class="line-col">
            <view class="dot-node" :class="{ first: index === 0 }" />
            <view v-if="index < events.length - 1" class="line" />
          </view>
          <view class="event-body">
            <view class="row-between">
              <text class="event-title">{{ applicationStatusText(event.to_status) }}</text>
              <text class="tiny muted">{{ formatDateTime(event.created_at) }}</text>
            </view>
            <text class="tiny muted event-meta">
              {{ operatorText(event.operator_type) }}{{ event.operator_name ? ` · ${event.operator_name}` : '' }}
            </text>
            <text v-if="event.remark" class="event-remark">{{ event.remark }}</text>
          </view>
        </view>
        <view v-if="!events.length" class="spinner">暂无进度记录</view>
      </view>
    </view>

    <view v-if="detail && detail.resume" class="card">
      <view class="subtitle">投递简历</view>
      <view class="resume-box">
        <view class="row-between">
          <text class="soft">{{ detail.resume.name || detail.resume.title }}</text>
          <text class="tiny muted">
            {{ genderText(detail.resume.gender) }}
            <template v-if="detail.resume.age"> · {{ detail.resume.age }}岁</template>
          </text>
        </view>
        <view class="tags resume-tags">
          <text v-if="detail.resume.education_level" class="tag">
            {{ educationText(detail.resume.education_level) }}
          </text>
          <text v-if="detail.resume.experience_years !== undefined" class="tag">
            {{ detail.resume.experience_years }}年经验
          </text>
        </view>
      </view>
    </view>

    <view v-if="loading" class="spinner">加载中…</view>
  </view>
</template>

<script>
import { getApplication, withdrawApplication } from '@/api'
import {
  applicationStatusText,
  educationText,
  formatDateTime,
  genderText,
  statusTone
} from '@/utils/format'
import { confirm, errorMessage, success, toast } from '@/utils/toast'

export default {
  data() {
    return {
      id: 0,
      detail: null,
      loading: false
    }
  },
  computed: {
    events() {
      return (this.detail && this.detail.events) || []
    },
    canWithdraw() {
      const status = this.detail && this.detail.status
      return ['submitted', 'viewed', 'communicating', 'interviewing'].includes(status)
    }
  },
  onLoad(options) {
    this.id = Number(options.id)
    this.load()
  },
  methods: {
    applicationStatusText,
    formatDateTime,
    genderText,
    educationText,
    statusTone,
    operatorText(type) {
      return type === 'user' ? '我' : type === 'company' ? '企业' : '系统'
    },
    async load() {
      this.loading = true
      try {
        this.detail = await getApplication(this.id)
      } catch (error) {
        toast(errorMessage(error, '投递详情加载失败'))
      } finally {
        this.loading = false
      }
    },
    openJob() {
      const job = this.detail && this.detail.job
      if (!job) return
      uni.navigateTo({ url: `/pages/sub/jobs/detail?id=${job.id}` })
    },
    async withdraw() {
      const ok = await confirm('撤回后企业将看到撤回状态，确定撤回吗？', '撤回投递')
      if (!ok) return
      try {
        await withdrawApplication(this.id, { reason: '求职者主动撤回' })
        this.detail.status = 'withdrawn'
        success('已撤回投递')
        this.load()
      } catch (error) {
        toast(errorMessage(error, '撤回失败'))
      }
    }
  }
}
</script>

<style scoped>
.job-title {
  font-size: 34rpx;
  font-weight: 700;
}

.company {
  margin-top: 10rpx;
  font-size: 26rpx;
  color: var(--placeholder);
}

.actions {
  gap: 16rpx;
  margin-top: 24rpx;
}

.info-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 24rpx;
  padding: 16rpx 0;
  font-size: 26rpx;
  color: var(--ink-deep);
}

.align-right {
  text-align: right;
  flex: 1;
}

.timeline {
  margin-top: 20rpx;
}

.event {
  display: flex;
}

.line-col {
  width: 40rpx;
  display: flex;
  flex-direction: column;
  align-items: center;
  flex-shrink: 0;
}

.dot-node {
  width: 18rpx;
  height: 18rpx;
  border-radius: 50%;
  background: var(--line-strong);
  margin-top: 8rpx;
}

.dot-node.first {
  background: var(--primary);
  box-shadow: 0 0 0 8rpx var(--primary-tint);
}

.line {
  flex: 1;
  width: 2rpx;
  background: var(--line);
  min-height: 60rpx;
}

.event-body {
  flex: 1;
  padding: 0 0 32rpx 12rpx;
}

.event-title {
  font-size: 28rpx;
  font-weight: 600;
}

.event-meta {
  display: block;
  margin-top: 8rpx;
}

.event-remark {
  display: block;
  margin-top: 12rpx;
  padding: 14rpx 18rpx;
  border-radius: 10rpx;
  background: var(--bg);
  font-size: 24rpx;
  color: var(--ink-soft);
  line-height: 1.6;
}

.resume-box {
  margin-top: 16rpx;
  padding: 22rpx;
  border-radius: 14rpx;
  background: var(--bg);
}

.resume-tags {
  margin-top: 14rpx;
}
</style>
