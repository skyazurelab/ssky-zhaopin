<template>
  <view class="page-plain">
    <view class="tabs">
      <view class="tab" :class="{ 'tab-active': onlyUpcoming }" @tap="setUpcoming(true)">即将开始</view>
      <view class="tab" :class="{ 'tab-active': !onlyUpcoming }" @tap="setUpcoming(false)">全部</view>
    </view>

    <view class="list">
      <view v-for="item in list" :key="item.id" class="interview-card">
        <view class="row-between">
          <view class="date-box">
            <text class="date">{{ formatDate(item.scheduled_at) }}</text>
            <text class="time">{{ clock(item.scheduled_at) }}</text>
          </view>
          <view class="grow main">
            <view class="row">
              <text class="job-title ellipsis">{{ item.job && item.job.title }}</text>
              <text class="status" :class="`status-${statusTone(item.status)}`">
                {{ interviewStatusText(item.status) }}
              </text>
            </view>
            <text class="company">{{ (item.company && item.company.name) || '' }}</text>
            <view class="tags detail-tags">
              <text class="tag">{{ interviewTypeText(item.type) }}</text>
              <text class="tag">第 {{ item.round }} 轮</text>
              <text class="tag">{{ item.duration_minutes }} 分钟</text>
              <text v-if="item.status === 'pending'" class="tag tag-accent">
                {{ interviewCountdown(item.scheduled_at) }}
              </text>
            </view>
            <text v-if="item.location" class="meta">地点：{{ item.location }}</text>
            <text v-if="item.meeting_url" class="meta break">链接：{{ item.meeting_url }}</text>
            <text v-if="item.canceled_reason" class="meta danger">取消原因：{{ item.canceled_reason }}</text>
          </view>
        </view>

        <view v-if="item.status === 'pending' || item.status === 'confirmed'" class="row card-actions">
          <button
            v-if="item.status === 'pending'"
            class="btn btn-sm confirm"
            @tap="confirm(item)"
          >
            确认参加
          </button>
          <button v-if="item.meeting_url" class="btn btn-sm btn-ghost" @tap="copyLink(item)">复制面试链接</button>
          <button class="btn btn-sm btn-danger" @tap="cancel(item)">取消面试</button>
        </view>
      </view>

      <EmptyState
        v-if="!loading && !list.length"
        :text="onlyUpcoming ? '暂无即将开始的面试' : '暂无面试记录'"
      />
      <view v-if="loading && !list.length" class="spinner">加载中…</view>
    </view>
  </view>
</template>

<script>
import { cancelInterview, confirmInterview, listInterviews } from '@/api'
import EmptyState from '@/components/EmptyState.vue'
import {
  formatDate,
  interviewCountdown,
  interviewStatusText,
  interviewTypeText,
  statusTone
} from '@/utils/format'
import { confirm as confirmDialog, errorMessage, success, toast } from '@/utils/toast'
import { requireLogin } from '@/utils/navigation'

export default {
  components: { EmptyState },
  data() {
    return {
      onlyUpcoming: true,
      list: [],
      loading: false
    }
  },
  onShow() {
    if (!requireLogin()) return
    this.load()
  },
  onPullDownRefresh() {
    if (!requireLogin()) { uni.stopPullDownRefresh(); return }
    this.load().finally(() => uni.stopPullDownRefresh())
  },
  methods: {
    formatDate,
    interviewStatusText,
    interviewTypeText,
    interviewCountdown,
    statusTone,
    clock(value) {
      const date = new Date(String(value).replace(' ', 'T'))
      if (Number.isNaN(date.getTime())) return ''
      return `${String(date.getHours()).padStart(2, '0')}:${String(date.getMinutes()).padStart(2, '0')}`
    },
    setUpcoming(value) {
      if (this.onlyUpcoming === value) return
      this.onlyUpcoming = value
      this.load()
    },
    async load() {
      if (!requireLogin()) return
      this.loading = true
      try {
        const result = await listInterviews({
          upcoming_only: this.onlyUpcoming ? true : undefined,
          page: 1,
          page_size: 50
        })
        this.list = result.list || []
      } catch (error) {
        toast(errorMessage(error, '面试加载失败'))
      } finally {
        this.loading = false
      }
    },
    async confirm(item) {
      try {
        await confirmInterview(item.id)
        item.status = 'confirmed'
        success('已确认参加')
      } catch (error) {
        toast(errorMessage(error, '确认失败'))
      }
    },
    async cancel(item) {
      const ok = await confirmDialog('取消后企业会收到通知，确定取消该面试吗？', '取消面试')
      if (!ok) return
      try {
        await cancelInterview(item.id, '求职者主动取消')
        item.status = 'cancelled'
        item.canceled_reason = '求职者主动取消'
        success('已取消面试')
      } catch (error) {
        toast(errorMessage(error, '取消失败'))
      }
    },
    copyLink(item) {
      uni.setClipboardData({
        data: item.meeting_url,
        success: () => toast('面试链接已复制')
      })
    }
  }
}
</script>

<style scoped>
.list {
  padding: 20rpx 24rpx 40rpx;
}

.interview-card {
  background: var(--card);
  border-radius: 24rpx;
  padding: 28rpx;
  margin-bottom: 20rpx;
}

.date-box {
  width: 132rpx;
  padding: 16rpx 0;
  border-radius: 16rpx;
  background: var(--primary-soft);
  display: flex;
  flex-direction: column;
  align-items: center;
  flex-shrink: 0;
  margin-right: 24rpx;
}

.date {
  font-size: 22rpx;
  color: var(--primary);
}

.time {
  margin-top: 6rpx;
  font-size: 30rpx;
  font-weight: 700;
  color: var(--primary-strong);
}

.main {
  min-width: 0;
}

.job-title {
  font-size: 30rpx;
  font-weight: 600;
  flex: 1;
  margin-right: 12rpx;
}

.company {
  display: block;
  margin-top: 10rpx;
  font-size: 24rpx;
  color: var(--placeholder);
}

.detail-tags {
  margin-top: 14rpx;
}

.meta {
  display: block;
  margin-top: 12rpx;
  font-size: 23rpx;
  color: var(--ink-soft);
  line-height: 1.5;
}

.meta.danger {
  color: var(--danger);
}

.break {
  word-break: break-all;
}

.card-actions {
  gap: 16rpx;
  margin-top: 24rpx;
  padding-top: 20rpx;
  border-top: 2rpx solid var(--bg);
  flex-wrap: wrap;
}

.confirm {
  background: var(--primary);
}
</style>
