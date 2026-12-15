<template>
  <view class="page-plain">
    <view class="head">
      <view class="city" @tap="chooseCity">
        <text class="city-name ellipsis">{{ city.name || '全国' }}</text>
        <text class="city-arrow">▾</text>
      </view>
      <view class="search">
        <input
          v-model="keyword"
          class="search-input"
          placeholder="搜索职位、公司"
          confirm-type="search"
          @confirm="reload"
        />
        <text v-if="keyword" class="clear" @tap="clearKeyword">×</text>
        <view class="search-btn" @tap="reload">搜索</view>
      </view>
    </view>

    <scroll-view scroll-x class="filter-scroll">
      <view class="filter-row">
        <view
          v-for="item in employmentOptions"
          :key="item.value"
          class="chip"
          :class="{ 'chip-active': employmentType === item.value }"
          @tap="selectEmployment(item.value)"
        >
          {{ item.label }}
        </view>
        <view class="chip-divider" />
        <view
          v-for="item in sortOptions"
          :key="item.value"
          class="chip"
          :class="{ 'chip-active': sort === item.value }"
          @tap="selectSort(item.value)"
        >
          {{ item.label }}
        </view>
      </view>
    </scroll-view>

    <view class="list">
      <view class="result-line">
        <text class="muted small">共 {{ total }} 个职位</text>
        <text v-if="activeCategory" class="tag tag-primary">{{ activeCategory }}</text>
      </view>

      <view v-if="loading && !list.length" class="spinner">正在寻找好职位…</view>
      <JobCard v-for="job in list" :key="job.id" :job="job" @tap="openJob" />
      <EmptyState
        v-if="!loading && !list.length"
        text="没有找到匹配的职位"
        action-text="清空筛选条件"
        @action="resetFilters"
      />
      <ListFooter :loading="loading" :finished="finished" :total="total" />
    </view>
  </view>
</template>

<script>
import { listJobPosts } from '@/api'
import JobCard from '@/components/JobCard.vue'
import EmptyState from '@/components/EmptyState.vue'
import ListFooter from '@/components/ListFooter.vue'
import { errorMessage, toast } from '@/utils/toast'
import { takeJobFilter } from '@/utils/navigation'

export default {
  components: { JobCard, EmptyState, ListFooter },
  data() {
    return {
      keyword: '',
      city: { code: '', name: '全国' },
      employmentType: '',
      sort: 'latest',
      categoryId: '',
      activeCategory: '',
      employmentOptions: [
        { label: '全部', value: '' },
        { label: '全职', value: 'full_time' },
        { label: '兼职', value: 'part_time' },
        { label: '实习', value: 'internship' }
      ],
      sortOptions: [
        { label: '最新', value: 'latest' },
        { label: '薪资优先', value: 'salary' }
      ],
      list: [],
      page: 1,
      pageSize: 20,
      total: 0,
      loading: false,
      finished: false,
      mounted: false
    }
  },
  onLoad(options) {
    const saved = uni.getStorageSync('recruit_city')
    if (saved && saved.code) this.city = saved
    if (options.keyword) this.keyword = decodeURIComponent(options.keyword)
    if (options.employment_type) this.employmentType = options.employment_type
    if (options.category_id) this.categoryId = options.category_id
    this.applyPendingFilter()
    this.reload()
    this.mounted = true
    uni.$on('city:change', this.onCityChange)
  },
  onShow() {
    if (!this.mounted) return
    this.applyPendingFilter()
    const saved = uni.getStorageSync('recruit_city')
    if (saved && saved.code !== this.city.code) {
      this.city = saved || { code: '', name: '全国' }
      this.reload()
    }
  },
  onUnload() {
    uni.$off('city:change', this.onCityChange)
  },
  onPullDownRefresh() {
    this.reload().finally(() => uni.stopPullDownRefresh())
  },
  onReachBottom() {
    this.loadMore()
  },
  methods: {
    applyPendingFilter() {
      const filter = takeJobFilter()
      if (!filter) return
      if (filter.keyword !== undefined) this.keyword = filter.keyword || ''
      if (filter.employment_type !== undefined) this.employmentType = filter.employment_type || ''
      if (filter.category_id !== undefined) {
        this.categoryId = filter.category_id || ''
        this.activeCategory = filter.category_name || ''
      }
      if (Object.keys(filter).length) this.reload()
    },
    onCityChange(city) {
      if (!city) return
      this.city = city
      this.reload()
    },
    chooseCity() {
      uni.navigateTo({ url: '/pages/sub/jobs/city' })
    },
    clearKeyword() {
      this.keyword = ''
      this.reload()
    },
    selectEmployment(value) {
      if (this.employmentType === value) return
      this.employmentType = value
      this.reload()
    },
    selectSort(value) {
      if (this.sort === value) return
      this.sort = value
      this.reload()
    },
    resetFilters() {
      this.keyword = ''
      this.employmentType = ''
      this.categoryId = ''
      this.activeCategory = ''
      this.sort = 'latest'
      this.reload()
    },
    async load(reset = false) {
      if (this.loading) return
      if (reset) {
        this.page = 1
        this.finished = false
      }
      if (this.finished && !reset) return
      this.loading = true
      try {
        const result = await listJobPosts({
          keyword: this.keyword.trim() || undefined,
          city_code: this.city.code || undefined,
          employment_type: this.employmentType || undefined,
          category_id: this.categoryId || undefined,
          sort: this.sort === 'salary' ? 'salary_desc' : 'published_at_desc',
          page: this.page,
          page_size: this.pageSize
        })
        const rows = result.list || []
        this.list = reset || this.page === 1 ? rows : this.list.concat(rows)
        this.total = Number(result.total || 0)
        this.finished = rows.length < this.pageSize || this.list.length >= this.total
      } catch (error) {
        toast(errorMessage(error, '职位加载失败'))
      } finally {
        this.loading = false
      }
    },
    reload() {
      return this.load(true)
    },
    loadMore() {
      if (this.finished || this.loading) return
      this.page += 1
      this.load(false)
    },
    openJob(job) {
      uni.navigateTo({ url: `/pages/sub/jobs/detail?id=${job.id}` })
    }
  }
}
</script>

<style scoped>
.head {
  display: flex;
  align-items: center;
  padding: 20rpx 24rpx 12rpx;
  background: var(--card);
}

.city {
  display: flex;
  align-items: center;
  max-width: 180rpx;
  flex-shrink: 0;
  margin-right: 16rpx;
}

.city-name {
  font-size: 26rpx;
  color: var(--ink);
  max-width: 140rpx;
}

.city-arrow {
  font-size: 18rpx;
  color: var(--muted);
  margin-left: 6rpx;
}

.search {
  flex: 1;
  height: 76rpx;
  border-radius: 38rpx;
  background: var(--line-soft);
  display: flex;
  align-items: center;
  padding: 0 8rpx 0 24rpx;
}

.search-input {
  flex: 1;
  font-size: 26rpx;
}

.clear {
  color: var(--muted);
  font-size: 34rpx;
  padding: 0 12rpx;
}

.search-btn {
  height: 60rpx;
  padding: 0 26rpx;
  border-radius: 30rpx;
  background: var(--primary);
  color: var(--card);
  font-size: 24rpx;
  display: flex;
  align-items: center;
}

.filter-scroll {
  background: var(--card);
  white-space: nowrap;
  padding: 12rpx 0 18rpx;
}

.filter-row {
  display: inline-flex;
  align-items: center;
  padding: 0 24rpx;
}

.filter-row .chip {
  background: var(--bg);
  border-color: var(--line-soft);
  margin-right: 14rpx;
}

.filter-row .chip-active {
  background: var(--primary);
  border-color: var(--primary);
}

.chip-divider {
  width: 2rpx;
  height: 32rpx;
  background: var(--line);
  margin-right: 14rpx;
}

.list {
  padding: 20rpx 24rpx 40rpx;
}

.result-line {
  display: flex;
  align-items: center;
  gap: 12rpx;
  padding-bottom: 16rpx;
}
</style>
