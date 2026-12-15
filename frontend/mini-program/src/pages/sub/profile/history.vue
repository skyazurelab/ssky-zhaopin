<template>
  <view class="page">
    <view class="toolbar">
      <text class="muted small">最近 {{ days }} 天浏览 {{ total }} 条</text>
      <text v-if="list.length" class="clear" @tap="clear">清空历史</text>
    </view>
    <view v-for="item in list" :key="item.id">
      <JobCard :job="item.job" :show-meta="false" @tap="openJob(item.job)" />
      <view class="viewed">{{ relativeTime(item.viewed_at) }}浏览</view>
    </view>
    <EmptyState
      v-if="!loading && !list.length"
      text="暂无浏览记录"
      action-text="去看看职位"
      @action="openJobs"
    />
    <view v-if="loading && !list.length" class="spinner">加载中…</view>
  </view>
</template>

<script>
import { clearBrowseHistory, listBrowseHistory } from '@/api'
import EmptyState from '@/components/EmptyState.vue'
import JobCard from '@/components/JobCard.vue'
import { relativeTime } from '@/utils/format'
import { confirm, errorMessage, success, toast } from '@/utils/toast'
import { requireLogin } from '@/utils/navigation'

export default {
  components: { JobCard, EmptyState },
  data() {
    return {
      list: [],
      total: 0,
      days: 30,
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
    relativeTime,
    async load() {
      if (!requireLogin()) return
      this.loading = true
      try {
        const result = await listBrowseHistory({ days: this.days, page: 1, page_size: 50 })
        this.list = result.list || []
        this.total = Number(result.total || 0)
      } catch (error) {
        toast(errorMessage(error, '历史加载失败'))
      } finally {
        this.loading = false
      }
    },
    openJob(job) {
      uni.navigateTo({ url: `/pages/sub/jobs/detail?id=${job.id}` })
    },
    async clear() {
      const ok = await confirm('确定清空全部浏览历史吗？', '清空历史')
      if (!ok) return
      try {
        await clearBrowseHistory()
        this.list = []
        this.total = 0
        success('已清空')
      } catch (error) {
        toast(errorMessage(error, '清空失败'))
      }
    },
    openJobs() {
      uni.switchTab({ url: '/pages/jobs/index' })
    }
  }
}
</script>

<style scoped>
.toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 0 4rpx 16rpx;
}

.clear {
  font-size: 24rpx;
  color: var(--danger);
}

.viewed {
  margin: -8rpx 0 18rpx;
  padding-right: 8rpx;
  text-align: right;
  font-size: 20rpx;
  color: var(--line-strong);
}
</style>
