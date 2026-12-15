<template>
  <view class="page">
    <view class="card">
      <view class="field">
        <view class="field-label">反馈类型</view>
        <picker mode="selector" :range="typeOptions" range-key="label" :value="typeIndex" @change="onType">
          <view class="picker">{{ typeLabel }}</view>
        </picker>
      </view>
      <view class="field">
        <view class="field-label">问题描述 *</view>
        <textarea
          v-model="content"
          class="textarea"
          maxlength="500"
          placeholder="请描述你遇到的问题或建议，越详细越好"
        />
        <view class="counter">{{ content.length }}/500</view>
      </view>
      <view class="field">
        <view class="field-label">联系方式</view>
        <input v-model="contact" class="input" maxlength="60" placeholder="手机号或邮箱（选填）" />
      </view>
      <button class="btn submit" :class="{ 'btn-disabled': submitting }" @tap="submit">
        {{ submitting ? '提交中…' : '提交反馈' }}
      </button>
    </view>

    <view class="section-title">我的反馈</view>
    <view v-for="item in list" :key="item.id" class="card feedback-item">
      <view class="row-between">
        <text class="tag tag-primary">{{ feedbackTypeText(item.type) }}</text>
        <text class="status" :class="`status-${statusTone(item.status)}`">
          {{ feedbackStatusText(item.status) }}
        </text>
      </view>
      <text class="feedback-content">{{ item.content }}</text>
      <text v-if="item.reply" class="reply">官方回复：{{ item.reply }}</text>
      <text class="tiny muted time">{{ relativeTime(item.created_at) }}</text>
    </view>
    <EmptyState v-if="!loading && !list.length" text="暂无反馈记录" />
  </view>
</template>

<script>
import { createFeedback, listFeedback } from '@/api'
import EmptyState from '@/components/EmptyState.vue'
import { APP_VERSION } from '@/config'
import { feedbackStatusText, feedbackTypeText, relativeTime, statusTone } from '@/utils/format'
import { requireLogin } from '@/utils/navigation'
import { errorMessage, success, toast } from '@/utils/toast'

const TYPE_OPTIONS = [
  { value: 'bug', label: '功能异常' },
  { value: 'suggestion', label: '产品建议' },
  { value: 'complaint', label: '投诉' },
  { value: 'other', label: '其他' }
]

export default {
  components: { EmptyState },
  data() {
    return {
      type: 'bug',
      content: '',
      contact: '',
      submitting: false,
      list: [],
      loading: false,
      typeOptions: TYPE_OPTIONS
    }
  },
  computed: {
    typeIndex() {
      return Math.max(0, TYPE_OPTIONS.findIndex((item) => item.value === this.type))
    },
    typeLabel() {
      return TYPE_OPTIONS[this.typeIndex].label
    }
  },
  onShow() {
    if (!requireLogin()) return
    this.load()
  },
  methods: {
    feedbackTypeText,
    feedbackStatusText,
    statusTone,
    relativeTime,
    onType(event) {
      this.type = TYPE_OPTIONS[Number(event.detail.value)].value
    },
    async submit() {
      if (this.submitting) return
      if (!this.content.trim()) {
        toast('请填写问题描述')
        return
      }
      this.submitting = true
      try {
        await createFeedback({
          type: this.type,
          content: this.content.trim(),
          contact: this.contact || undefined,
          app_version: APP_VERSION,
          device: uni.getSystemInfoSync().platform,
          page_url: '/pages/sub/profile/feedback'
        })
        success('反馈已提交')
        this.content = ''
        this.contact = ''
        this.load()
      } catch (error) {
        toast(errorMessage(error, '提交失败'))
      } finally {
        this.submitting = false
      }
    },
    async load() {
      this.loading = true
      try {
        const result = await listFeedback({ page: 1, page_size: 20 })
        this.list = result.list || []
      } catch (error) {
        // 未登录或网络错误时保留表单。
      } finally {
        this.loading = false
      }
    }
  }
}
</script>

<style scoped>
.picker {
  height: 80rpx;
  line-height: 80rpx;
  padding: 0 24rpx;
  background: var(--bg);
  border-radius: 14rpx;
  font-size: 28rpx;
}

.counter {
  margin-top: 8rpx;
  text-align: right;
  font-size: 20rpx;
  color: var(--line-strong);
}

.submit {
  margin-top: 20rpx;
}

.section-title {
  margin: 32rpx 4rpx 16rpx;
  font-size: 28rpx;
  font-weight: 600;
}

.feedback-item {
  margin-bottom: 16rpx;
}

.feedback-content {
  display: block;
  margin-top: 16rpx;
  font-size: 26rpx;
  color: var(--ink-deep);
  line-height: 1.6;
}

.reply {
  display: block;
  margin-top: 16rpx;
  padding: 16rpx;
  border-radius: 12rpx;
  background: var(--bg);
  font-size: 24rpx;
  color: var(--ink-soft);
  line-height: 1.6;
}

.time {
  display: block;
  margin-top: 14rpx;
  text-align: right;
}
</style>
