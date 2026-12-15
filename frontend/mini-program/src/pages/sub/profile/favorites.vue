<template>
  <view class="page">
    <view v-if="list.length" class="summary">
      <text class="muted small">共收藏 {{ total }} 个职位</text>
    </view>
    <view v-for="item in list" :key="item.id" class="favorite">
      <JobCard :job="item.job" @tap="openJob(item.job)" />
      <view class="remove-link" @tap="remove(item)">取消收藏</view>
    </view>
    <EmptyState
      v-if="!loading && !list.length"
      text="还没有收藏职位"
      action-text="去逛逛职位"
      @action="openJobs"
    />
    <view v-if="loading && !list.length" class="spinner">加载中…</view>
  </view>
</template>

<script>
import { listFavorites, removeFavorite } from '@/api'
import EmptyState from '@/components/EmptyState.vue'
import JobCard from '@/components/JobCard.vue'
import { confirm, errorMessage, success, toast } from '@/utils/toast'
import { requireLogin } from '@/utils/navigation'

export default {
  components: { JobCard, EmptyState },
  data() {
    return {
      list: [],
      total: 0,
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
    async load() {
      if (!requireLogin()) return
      this.loading = true
      try {
        const result = await listFavorites({ page: 1, page_size: 50 })
        this.list = result.list || []
        this.total = Number(result.total || 0)
      } catch (error) {
        toast(errorMessage(error, '收藏加载失败'))
      } finally {
        this.loading = false
      }
    },
    openJob(job) {
      uni.navigateTo({ url: `/pages/sub/jobs/detail?id=${job.id}` })
    },
    async remove(item) {
      const ok = await confirm('确定取消收藏该职位吗？')
      if (!ok) return
      try {
        await removeFavorite(item.job.id)
        this.list = this.list.filter((row) => row.id !== item.id)
        this.total = Math.max(0, this.total - 1)
        success('已取消收藏')
      } catch (error) {
        toast(errorMessage(error, '操作失败'))
      }
    },
    openJobs() {
      uni.switchTab({ url: '/pages/jobs/index' })
    }
  }
}
</script>

<style scoped>
.summary {
  padding: 0 4rpx 16rpx;
}

.favorite {
  position: relative;
}

.remove-link {
  position: absolute;
  right: 28rpx;
  bottom: 44rpx;
  font-size: 22rpx;
  color: var(--muted);
  padding: 8rpx 12rpx;
}
</style>
