<template>
  <view class="page-plain">
    <scroll-view scroll-x class="filter">
      <view class="filter-row">
        <view
          v-for="item in categories"
          :key="item.value"
          class="chip"
          :class="{ 'chip-active': category === item.value }"
          @tap="select(item.value)"
        >
          {{ item.label }}
        </view>
      </view>
    </scroll-view>

    <view class="list">
      <view v-for="item in list" :key="item.id" class="article" @tap="open(item)">
        <view class="grow">
          <view class="row">
            <text class="tag tag-primary category-tag">{{ articleCategoryText(item.category) }}</text>
            <text v-if="item.is_top" class="tag tag-accent">置顶</text>
          </view>
          <view class="article-title line-2">{{ item.title }}</view>
          <view v-if="item.summary" class="article-summary line-2">{{ item.summary }}</view>
          <view class="row meta">
            <text class="tiny muted">{{ item.author || '' }}</text>
            <text class="tiny muted">{{ relativeTime(item.published_at) }}</text>
            <text v-if="item.view_count !== undefined" class="tiny muted">{{ item.view_count }} 阅读</text>
          </view>
        </view>
        <image v-if="item.cover_url" :src="item.cover_url" class="cover" mode="aspectFill" />
      </view>

      <EmptyState v-if="!loading && !list.length" text="暂无资讯" />
      <view v-if="loading && !list.length" class="spinner">加载中…</view>
    </view>
  </view>
</template>

<script>
import { listArticles } from '@/api'
import EmptyState from '@/components/EmptyState.vue'
import { articleCategoryText, relativeTime } from '@/utils/format'
import { errorMessage, toast } from '@/utils/toast'

export default {
  components: { EmptyState },
  data() {
    return {
      category: '',
      categories: [
        { label: '全部', value: '' },
        { label: '资讯', value: 'news' },
        { label: '求职指南', value: 'guide' },
        { label: '政策', value: 'policy' }
      ],
      list: [],
      loading: false
    }
  },
  onLoad(options) {
    if (options.category) this.category = options.category
    this.load()
  },
  onPullDownRefresh() {
    this.load().finally(() => uni.stopPullDownRefresh())
  },
  methods: {
    articleCategoryText,
    relativeTime,
    select(value) {
      if (this.category === value) return
      this.category = value
      this.load()
    },
    async load() {
      this.loading = true
      try {
        const result = await listArticles({
          category: this.category || undefined,
          page: 1,
          page_size: 50
        })
        this.list = result.list || []
      } catch (error) {
        toast(errorMessage(error, '资讯加载失败'))
      } finally {
        this.loading = false
      }
    },
    open(item) {
      uni.navigateTo({ url: `/pages/sub/articles/detail?id=${item.id}` })
    }
  }
}
</script>

<style scoped>
.filter {
  background: var(--card);
  white-space: nowrap;
  padding: 18rpx 0;
}

.filter-row {
  display: inline-flex;
  gap: 14rpx;
  padding: 0 24rpx;
}

.list {
  padding: 20rpx 24rpx 40rpx;
}

.article {
  display: flex;
  align-items: flex-start;
  background: var(--card);
  border-radius: 24rpx;
  padding: 28rpx;
  margin-bottom: 20rpx;
}

.category-tag {
  margin-right: 10rpx;
}

.article-title {
  margin-top: 14rpx;
  font-size: 30rpx;
  font-weight: 600;
  line-height: 1.5;
}

.article-summary {
  margin-top: 12rpx;
  font-size: 24rpx;
  color: var(--placeholder);
  line-height: 1.6;
}

.meta {
  gap: 20rpx;
  margin-top: 16rpx;
}

.cover {
  width: 180rpx;
  height: 132rpx;
  border-radius: 14rpx;
  margin-left: 24rpx;
  flex-shrink: 0;
}
</style>
