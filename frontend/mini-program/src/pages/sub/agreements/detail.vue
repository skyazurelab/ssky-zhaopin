<template>
  <view class="page article-page">
    <view v-if="agreement">
      <view class="title">{{ agreement.title }}</view>
      <view class="meta">
        <text class="tag tag-primary">v{{ agreement.version }}</text>
        <text class="tiny muted">生效于 {{ formatDate(agreement.effective_at) }}</text>
        <text v-if="agreement.requires_consent" class="tag tag-accent">需同意</text>
      </view>
      <view v-if="agreement.summary" class="summary">{{ agreement.summary }}</view>
      <rich-text class="rich-text content" :nodes="content" />
    </view>
    <view v-if="loading" class="spinner">加载中…</view>
    <EmptyState v-if="!loading && !agreement" text="协议不存在或未发布" />
  </view>
</template>

<script>
import { getAgreement } from '@/api'
import EmptyState from '@/components/EmptyState.vue'
import { formatDate } from '@/utils/format'
import { errorMessage, toast } from '@/utils/toast'

function toHtml(value) {
  const text = String(value || '')
  if (!text) return '<p>暂无内容</p>'
  if (/<[a-z][\s\S]*>/i.test(text)) return text
  return text
    .split(/\n+/)
    .filter(Boolean)
    .map((line) => `<p>${line}</p>`)
    .join('')
}

export default {
  components: { EmptyState },
  data() {
    return {
      code: '',
      agreement: null,
      loading: false
    }
  },
  computed: {
    content() {
      return toHtml(this.agreement && this.agreement.content)
    }
  },
  onLoad(options) {
    this.code = options.code || 'user_agreement'
    this.load()
  },
  methods: {
    formatDate,
    async load() {
      this.loading = true
      try {
        this.agreement = await getAgreement(this.code)
        uni.setNavigationBarTitle({ title: this.agreement.title || '协议' })
      } catch (error) {
        toast(errorMessage(error, '协议加载失败'))
      } finally {
        this.loading = false
      }
    }
  }
}
</script>

<style scoped>
.article-page {
  background: var(--card);
  padding: 32rpx;
  min-height: 100vh;
}

.title {
  font-size: 38rpx;
  font-weight: 700;
}

.meta {
  display: flex;
  align-items: center;
  gap: 16rpx;
  margin-top: 20rpx;
}

.summary {
  margin-top: 24rpx;
  padding: 20rpx;
  border-radius: 12rpx;
  background: var(--bg);
  font-size: 25rpx;
  color: var(--placeholder);
  line-height: 1.6;
}

.content {
  display: block;
  margin-top: 30rpx;
  line-height: 1.9;
  font-size: 28rpx;
}
</style>
