<template>
  <view class="page">
    <view class="search">
      <input
        v-model="keyword"
        class="search-input"
        placeholder="搜索企业名称"
        confirm-type="search"
        @confirm="reload"
      />
      <view class="search-btn" @tap="reload">搜索</view>
    </view>

    <view class="toolbar">
      <text class="muted small">共 {{ total }} 家企业</text>
      <text v-if="cityCode" class="city-tag" @tap="clearCity">{{ cityName }} ×</text>
    </view>

    <CompanyCard v-for="item in list" :key="item.id" :company="item" @tap="open" />
    <EmptyState
      v-if="!loading && !list.length"
      text="暂无匹配企业"
      action-text="清空筛选"
      @action="reset"
    />
    <view v-if="loading && !list.length" class="spinner">加载中…</view>
    <ListFooter :loading="loading" :finished="finished" :total="total" />
  </view>
</template>

<script>
import { listCompanies } from '@/api'
import CompanyCard from '@/components/CompanyCard.vue'
import EmptyState from '@/components/EmptyState.vue'
import ListFooter from '@/components/ListFooter.vue'
import { errorMessage, toast } from '@/utils/toast'

export default {
  components: { CompanyCard, EmptyState, ListFooter },
  data() {
    return {
      keyword: '',
      cityCode: '',
      cityName: '',
      list: [],
      page: 1,
      pageSize: 20,
      total: 0,
      loading: false,
      finished: false
    }
  },
  onLoad() {
    const city = uni.getStorageSync('recruit_city')
    if (city && city.code) {
      this.cityCode = city.code
      this.cityName = city.name
    }
    this.reload()
  },
  onPullDownRefresh() {
    this.reload().finally(() => uni.stopPullDownRefresh())
  },
  onReachBottom() {
    this.loadMore()
  },
  methods: {
    async load(reset = false) {
      if (this.loading) return
      if (reset) {
        this.page = 1
        this.finished = false
      }
      if (this.finished && !reset) return
      this.loading = true
      try {
        const result = await listCompanies({
          keyword: this.keyword.trim() || undefined,
          city_code: this.cityCode || undefined,
          page: this.page,
          page_size: this.pageSize
        })
        const rows = result.list || []
        this.list = reset ? rows : this.list.concat(rows)
        this.total = Number(result.total || 0)
        this.finished = rows.length < this.pageSize || this.list.length >= this.total
      } catch (error) {
        toast(errorMessage(error, '企业加载失败'))
      } finally {
        this.loading = false
      }
    },
    reload() {
      return this.load(true)
    },
    loadMore() {
      if (this.loading || this.finished) return
      this.page += 1
      this.load(false)
    },
    reset() {
      this.keyword = ''
      this.cityCode = ''
      this.cityName = ''
      this.reload()
    },
    clearCity() {
      this.cityCode = ''
      this.cityName = ''
      this.reload()
    },
    open(company) {
      uni.navigateTo({ url: `/pages/sub/companies/detail?id=${company.id}` })
    }
  }
}
</script>

<style scoped>
.search {
  display: flex;
  align-items: center;
  height: 80rpx;
  background: var(--card);
  border-radius: 40rpx;
  padding: 0 8rpx 0 26rpx;
}

.search-input {
  flex: 1;
  font-size: 27rpx;
}

.search-btn {
  height: 62rpx;
  padding: 0 28rpx;
  border-radius: 31rpx;
  background: var(--primary);
  color: var(--card);
  font-size: 24rpx;
  display: flex;
  align-items: center;
}

.toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 22rpx 4rpx 18rpx;
}

.city-tag {
  font-size: 22rpx;
  color: var(--primary);
  background: var(--primary-soft);
  padding: 6rpx 16rpx;
  border-radius: 16rpx;
}
</style>
