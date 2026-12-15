<template>
  <view class="page-plain home">
    <view class="head">
      <view class="row-between">
        <view class="city" @tap="chooseCity">
          <text class="city-name">{{ city.name || '全国' }}</text>
          <text class="city-arrow">▾</text>
        </view>
        <view class="bell" @tap="openNotifications">
          <view class="bell-icon" />
          <text v-if="unread" class="badge bell-badge">{{ unread > 99 ? '99+' : unread }}</text>
        </view>
      </view>
      <view class="head-title">发现好工作</view>
      <view class="head-sub">真实企业 · 快速反馈 · 安心求职</view>
      <view class="search" @tap="focusSearch">
        <view class="search-icon" />
        <input
          v-model="keyword"
          class="search-input"
          placeholder="搜索职位、公司"
          placeholder-class="search-placeholder"
          confirm-type="search"
          @confirm="search"
        />
        <view class="search-btn" @tap.stop="search">搜索</view>
      </view>
    </view>

    <view class="body">
      <view v-if="degraded.length" class="degraded">部分内容暂时不可用，下拉可重试</view>

      <view class="card quick-card">
        <view
          v-for="entry in quickEntries"
          :key="entry.code"
          class="quick-item"
          @tap="openQuick(entry)"
        >
          <view class="quick-icon" :class="`quick-${entry.code}`">{{ entry.label.slice(0, 1) }}</view>
          <text class="quick-label">{{ entry.label }}</text>
        </view>
      </view>

      <swiper v-if="feed.banners && feed.banners.length" class="banners" circular autoplay :interval="4500">
        <swiper-item v-for="banner in feed.banners" :key="banner.id">
          <image class="banner" :src="banner.image_url" mode="aspectFill" @tap="openBanner(banner)" />
        </swiper-item>
      </swiper>

      <view v-if="categories.length" class="section">
        <SectionHeader title="热门职位" subtitle="按方向浏览" />
        <view class="chips">
          <view
            v-for="category in categories"
            :key="category.id"
            class="chip"
            @tap="openCategory(category)"
          >
            {{ category.name }}
          </view>
        </view>
      </view>

      <view class="section">
        <SectionHeader title="为你推荐" subtitle="精选岗位" more @more="openJobs" />
        <view v-if="loading && !feed.recommend_jobs.length" class="spinner">加载中…</view>
        <JobCard
          v-for="job in feed.recommend_jobs"
          :key="job.id"
          :job="job"
          @tap="openJob(job)"
        />
        <EmptyState
          v-if="!loading && !feed.recommend_jobs.length"
          text="暂无推荐职位"
          action-text="去职位大厅看看"
          @action="openJobs"
        />
      </view>

      <view v-if="feed.notices && feed.notices.length" class="card notice-card">
        <view class="row-between notice-head">
          <text class="subtitle">公告</text>
          <text class="tiny muted" @tap="openNotifications">查看全部</text>
        </view>
        <view v-for="notice in feed.notices" :key="notice.id" class="notice-row" @tap="openNotifications">
          <text class="notice-dot" />
          <text class="notice-title ellipsis">{{ notice.title }}</text>
          <text class="tiny muted">{{ relativeTime(notice.published_at) }}</text>
        </view>
      </view>

      <view v-if="feed.latest_articles && feed.latest_articles.length" class="section">
        <SectionHeader title="求职资讯" more @more="openArticles" />
        <view class="card article-card">
          <view
            v-for="article in feed.latest_articles"
            :key="article.id"
            class="article-row"
            @tap="openArticle(article)"
          >
            <view class="grow">
              <view class="article-title line-2">{{ article.title }}</view>
              <text class="tiny muted">{{ relativeTime(article.published_at) }}</text>
            </view>
            <image
              v-if="article.cover_url"
              :src="article.cover_url"
              class="article-cover"
              mode="aspectFill"
            />
          </view>
        </view>
      </view>

      <view class="footer-note">已到底部 · 好工作不将就</view>
    </view>
  </view>
</template>

<script>
import { getHome } from '@/api'
import JobCard from '@/components/JobCard.vue'
import SectionHeader from '@/components/SectionHeader.vue'
import EmptyState from '@/components/EmptyState.vue'
import { relativeTime } from '@/utils/format'
import { goLogin, switchTabWithFilter } from '@/utils/navigation'
import { errorMessage, toast } from '@/utils/toast'

const DEFAULT_ENTRIES = [
  { code: 'full_time', label: '全职', path: '/jobs?employment_type=full_time' },
  { code: 'part_time', label: '兼职', path: '/jobs?employment_type=part_time' },
  { code: 'internship', label: '实习', path: '/jobs?employment_type=internship' },
  { code: 'company', label: '找企业', path: '/companies' }
]

export default {
  components: { JobCard, SectionHeader, EmptyState },
  data() {
    return {
      loading: false,
      keyword: '',
      city: { code: '', name: '全国' },
      feed: {
        banners: [],
        quick_entries: [],
        categories: [],
        recommend_jobs: [],
        latest_articles: [],
        notices: [],
        unread_notification_count: 0,
        degraded: []
      }
    }
  },
  computed: {
    unread() {
      return Number(this.feed.unread_notification_count || 0)
    },
    degraded() {
      return this.feed.degraded || []
    },
    quickEntries() {
      return this.feed.quick_entries && this.feed.quick_entries.length
        ? this.feed.quick_entries
        : DEFAULT_ENTRIES
    },
    categories() {
      return (this.feed.categories || []).slice(0, 10)
    }
  },
  onLoad() {
    const saved = uni.getStorageSync('recruit_city')
    if (saved && saved.code) this.city = saved
    this.load()
    uni.$on('city:change', this.onCityChange)
  },
  onShow() {
    const saved = uni.getStorageSync('recruit_city')
    if (saved && saved.code && saved.code !== this.city.code) {
      this.city = saved
      this.load()
    }
  },
  onUnload() {
    uni.$off('city:change', this.onCityChange)
  },
  onPullDownRefresh() {
    this.load().finally(() => uni.stopPullDownRefresh())
  },
  methods: {
    relativeTime,
    onCityChange(city) {
      if (!city) return
      this.city = city
      this.load()
    },
    async load() {
      this.loading = true
      try {
        this.feed = await getHome({ city_code: this.city.code || undefined, job_limit: 6, article_limit: 4 })
      } catch (error) {
        toast(errorMessage(error, '首页加载失败'))
      } finally {
        this.loading = false
      }
    },
    chooseCity() {
      uni.navigateTo({ url: '/pages/sub/jobs/city' })
    },
    focusSearch() {},
    search() {
      switchTabWithFilter({ keyword: this.keyword.trim() || undefined })
    },
    openJobs() {
      switchTabWithFilter({})
    },
    openQuick(entry) {
      if (entry.code === 'company') {
        uni.navigateTo({ url: '/pages/sub/companies/index' })
        return
      }
      const path = entry.path || ''
      const query = {}
      const match = path.match(/\?(.+)$/)
      if (match) {
        match[1].split('&').forEach((pair) => {
          const [key, value] = pair.split('=')
          if (key) query[decodeURIComponent(key)] = decodeURIComponent(value || '')
        })
      }
      switchTabWithFilter(query)
    },
    openCategory(category) {
      switchTabWithFilter({ category_id: category.id })
    },
    openJob(job) {
      uni.navigateTo({ url: `/pages/sub/jobs/detail?id=${job.id}` })
    },
    openBanner(banner) {
      const value = banner.link_value
      if (banner.link_type === 'job' && value) {
        uni.navigateTo({ url: `/pages/sub/jobs/detail?id=${value}` })
      } else if (banner.link_type === 'company' && value) {
        uni.navigateTo({ url: `/pages/sub/companies/detail?id=${value}` })
      } else if (banner.link_type === 'article' && value) {
        uni.navigateTo({ url: `/pages/sub/articles/detail?id=${value}` })
      } else if (banner.link_type === 'activity') {
        uni.navigateTo({ url: '/pages/sub/activities/index' })
      }
    },
    openArticles() {
      uni.navigateTo({ url: '/pages/sub/articles/index' })
    },
    openArticle(article) {
      uni.navigateTo({ url: `/pages/sub/articles/detail?id=${article.id}` })
    },
    openNotifications() {
      if (!uni.getStorageSync('recruit_access_token')) {
        goLogin('/pages/sub/notifications/index')
        return
      }
      uni.navigateTo({ url: '/pages/sub/notifications/index' })
    }
  }
}
</script>

<style scoped>
.home {
  padding-bottom: 40rpx;
}

.head {
  background: linear-gradient(150deg, var(--primary-strong), var(--primary) 55%, var(--primary-bright));
  padding: 28rpx 32rpx 96rpx;
  color: var(--card);
}

.city {
  display: flex;
  align-items: center;
  height: 56rpx;
  padding: 0 20rpx;
  border-radius: 28rpx;
  background: rgba(255, 255, 255, 0.16);
}

.city-name {
  font-size: 26rpx;
}

.city-arrow {
  font-size: 20rpx;
  margin-left: 8rpx;
  opacity: 0.8;
}

.bell {
  position: relative;
  width: 64rpx;
  height: 64rpx;
  display: flex;
  align-items: center;
  justify-content: center;
}

.bell-icon {
  width: 28rpx;
  height: 30rpx;
  border: 4rpx solid var(--card);
  border-radius: 14rpx 14rpx 8rpx 8rpx;
  position: relative;
}

.bell-icon::after {
  content: '';
  position: absolute;
  left: 6rpx;
  bottom: -10rpx;
  width: 10rpx;
  height: 6rpx;
  border-radius: 3rpx;
  background: var(--card);
}

.bell-badge {
  position: absolute;
  top: 0;
  right: 0;
}

.head-title {
  margin-top: 40rpx;
  font-size: 48rpx;
  font-weight: 700;
  letter-spacing: 2rpx;
}

.head-sub {
  margin-top: 12rpx;
  font-size: 24rpx;
  color: rgba(255, 255, 255, 0.78);
}

.search {
  margin-top: 36rpx;
  height: 88rpx;
  background: var(--card);
  border-radius: 16rpx;
  display: flex;
  align-items: center;
  padding: 0 12rpx 0 24rpx;
}

.search-icon {
  width: 26rpx;
  height: 26rpx;
  border: 4rpx solid var(--muted);
  border-radius: 50%;
  margin-right: 16rpx;
  position: relative;
  flex-shrink: 0;
}

.search-icon::after {
  content: '';
  position: absolute;
  right: -10rpx;
  bottom: -6rpx;
  width: 12rpx;
  height: 4rpx;
  background: var(--muted);
  transform: rotate(45deg);
}

.search-input {
  flex: 1;
  font-size: 28rpx;
  color: var(--ink);
}

.search-placeholder {
  color: var(--muted);
}

.search-btn {
  height: 64rpx;
  padding: 0 28rpx;
  border-radius: 12rpx;
  background: var(--primary);
  color: var(--card);
  font-size: 26rpx;
  display: flex;
  align-items: center;
}

.body {
  margin-top: -56rpx;
  padding: 0 24rpx;
}

.degraded {
  margin-bottom: 16rpx;
  padding: 14rpx 20rpx;
  border-radius: 12rpx;
  background: var(--warning-soft);
  color: var(--warning);
  font-size: 22rpx;
}

.quick-card {
  display: flex;
  justify-content: space-between;
  padding: 28rpx 12rpx;
}

.quick-item {
  width: 25%;
  display: flex;
  flex-direction: column;
  align-items: center;
}

.quick-icon {
  width: 84rpx;
  height: 84rpx;
  border-radius: 24rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 30rpx;
  font-weight: 600;
  background: var(--primary-soft);
  color: var(--primary);
}

.quick-part_time {
  background: var(--accent-soft);
  color: var(--accent-strong);
}

.quick-internship {
  background: var(--success-soft);
  color: var(--success-strong);
}

.quick-company {
  background: var(--violet-soft);
  color: var(--violet);
}

.quick-label {
  margin-top: 14rpx;
  font-size: 24rpx;
  color: var(--ink-deep);
}

.banners {
  height: 240rpx;
  margin-top: 24rpx;
  border-radius: 24rpx;
  overflow: hidden;
}

.banner {
  width: 100%;
  height: 240rpx;
}

.notice-card {
  margin-top: 28rpx;
}

.notice-head {
  margin-bottom: 10rpx;
}

.notice-row {
  display: flex;
  align-items: center;
  padding: 16rpx 0;
}

.notice-dot {
  width: 10rpx;
  height: 10rpx;
  border-radius: 50%;
  background: var(--primary);
  margin-right: 14rpx;
  flex-shrink: 0;
}

.notice-title {
  flex: 1;
  font-size: 26rpx;
  color: var(--ink-deep);
  margin-right: 16rpx;
}

.article-card {
  padding: 8rpx 28rpx;
}

.article-row {
  display: flex;
  align-items: center;
  padding: 24rpx 0;
  border-bottom: 2rpx solid var(--line-soft);
}

.article-row:last-child {
  border-bottom: none;
}

.article-title {
  font-size: 28rpx;
  color: var(--ink-deep);
  line-height: 1.5;
  margin-bottom: 10rpx;
}

.article-cover {
  width: 150rpx;
  height: 96rpx;
  border-radius: 12rpx;
  margin-left: 24rpx;
}

.footer-note {
  padding: 40rpx 0 20rpx;
  text-align: center;
  font-size: 22rpx;
  color: var(--line-strong);
}
</style>
