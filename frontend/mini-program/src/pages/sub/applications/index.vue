<template>
  <view class="page-plain">
    <scroll-view scroll-x class="filter">
      <view class="filter-row">
        <view
          v-for="item in statusOptions"
          :key="item.value"
          class="chip"
          :class="{ 'chip-active': status === item.value }"
          @tap="select(item.value)"
        >
          {{ item.label }}
        </view>
      </view>
    </scroll-view>

    <view class="list">
      <view v-for="item in list" :key="item.id" class="app-card" @tap="open(item)">
        <view class="row-between">
          <text class="job-title ellipsis">{{ item.job && item.job.title }}</text>
          <text class="status" :class="`status-${statusTone(item.status)}`">
            {{ applicationStatusText(item.status) }}
          </text>
        </view>
        <view class="row company-row">
          <image v-if="item.company && item.company.logo_url" :src="item.company.logo_url" class="logo" mode="aspectFill" />
          <view v-else class="logo logo-text">{{ initial(item) }}</view>
          <text class="company ellipsis">{{ (item.company && item.company.name) || '企业' }}</text>
        </view>
        <view class="row-between footer">
          <text class="tiny muted">投递于 {{ relativeTime(item.created_at) }}</text>
          <text class="tiny muted">{{ item.last_action_at ? `更新于 ${relativeTime(item.last_action_at)}` : '' }}</text>
        </view>
      </view>

      <EmptyState
        v-if="!loading && !list.length"
        :text="status ? '该状态下暂无投递' : '还没有投递记录'"
        action-text="去找工作"
        @action="openJobs"
      />
      <view v-if="loading && !list.length" class="spinner">加载中…</view>
      <ListFooter :loading="loading" :finished="finished" :total="total" />
    </view>
  </view>
</template>

<script>
import { listApplications } from '@/api'
import EmptyState from '@/components/EmptyState.vue'
import ListFooter from '@/components/ListFooter.vue'
import { applicationStatusText, relativeTime, statusTone } from '@/utils/format'
import { requireLogin } from '@/utils/navigation'
import { errorMessage, toast } from '@/utils/toast'

export default {
  components: { EmptyState, ListFooter },
  data() {
    return {
      status: '',
      statusOptions: [
        { label: '全部', value: '' },
        { label: '已投递', value: 'submitted' },
        { label: '已查看', value: 'viewed' },
        { label: '沟通中', value: 'communicating' },
        { label: '面试中', value: 'interviewing' },
        { label: '已录用', value: 'offered' },
        { label: '不合适', value: 'rejected' },
        { label: '已撤回', value: 'withdrawn' }
      ],
      list: [],
      page: 1,
      pageSize: 20,
      total: 0,
      loading: false,
      finished: false
    }
  },
  onShow() {
    if (!requireLogin()) return
    this.reload()
  },
  onPullDownRefresh() {
    if (!requireLogin()) { uni.stopPullDownRefresh(); return }
    this.reload().finally(() => uni.stopPullDownRefresh())
  },
  onReachBottom() {
    this.loadMore()
  },
  methods: {
    applicationStatusText,
    relativeTime,
    statusTone,
    initial(item) {
      return String((item.company && item.company.name) || '企').slice(0, 1)
    },
    select(value) {
      if (this.status === value) return
      this.status = value
      this.reload()
    },
    async load(reset = false) {
      if (!requireLogin()) return
      if (this.loading) return
      if (reset) {
        this.page = 1
        this.finished = false
      }
      if (this.finished && !reset) return
      this.loading = true
      try {
        const result = await listApplications({
          status: this.status || undefined,
          page: this.page,
          page_size: this.pageSize
        })
        const rows = result.list || []
        this.list = reset ? rows : this.list.concat(rows)
        this.total = Number(result.total || 0)
        this.finished = rows.length < this.pageSize || this.list.length >= this.total
      } catch (error) {
        toast(errorMessage(error, '投递记录加载失败'))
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
    open(item) {
      uni.navigateTo({ url: `/pages/sub/applications/detail?id=${item.id}` })
    },
    openJobs() {
      uni.switchTab({ url: '/pages/jobs/index' })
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

.app-card {
  background: var(--card);
  border-radius: 24rpx;
  padding: 28rpx;
  margin-bottom: 20rpx;
}

.job-title {
  flex: 1;
  font-size: 30rpx;
  font-weight: 600;
  margin-right: 16rpx;
}

.company-row {
  margin-top: 18rpx;
}

.logo {
  width: 44rpx;
  height: 44rpx;
  border-radius: 10rpx;
  margin-right: 12rpx;
}

.logo-text {
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--primary-soft);
  color: var(--primary);
  font-size: 22rpx;
}

.company {
  font-size: 25rpx;
  color: var(--ink-soft);
  max-width: 70%;
}

.footer {
  margin-top: 20rpx;
  padding-top: 18rpx;
  border-top: 2rpx solid var(--bg);
}
</style>
