<template>
  <view class="page-plain">
    <view class="tabs">
      <view class="tab" :class="{ 'tab-active': filter === 'all' }" @tap="setFilter('all')">全部</view>
      <view class="tab" :class="{ 'tab-active': filter === 'unread' }" @tap="setFilter('unread')">
        未读
      </view>
      <view class="grow" />
      <text v-if="unread" class="mark-all" @tap="readAll">全部已读</text>
    </view>

    <view class="list">
      <text v-if="unavailable" class="unavailable">通知服务暂不可用，请稍后重试</text>
      <view
        v-for="item in list"
        :key="item.id"
        class="notice"
        :class="{ unread: !item.is_read }"
        @tap="tap(item)"
      >
        <view class="notice-head">
          <view class="row grow">
            <text v-if="!item.is_read" class="dot notice-dot" />
            <text class="notice-title">{{ item.title }}</text>
          </view>
          <text class="tiny muted">{{ relativeTime(item.created_at) }}</text>
        </view>
        <text v-if="item.content" class="notice-content line-2">{{ item.content }}</text>
        <view v-if="item.link" class="notice-link">查看详情 ›</view>
      </view>
      <EmptyState
        v-if="!loading && !list.length && !unavailable"
        :text="filter === 'unread' ? '没有未读通知' : '暂无通知'"
      />
      <view v-if="loading && !list.length" class="spinner">加载中…</view>
    </view>
  </view>
</template>

<script>
import { listNotifications, markAllNotificationsRead, notificationUnreadCount } from '@/api'
import EmptyState from '@/components/EmptyState.vue'
import { relativeTime } from '@/utils/format'
import { openNotification } from '@/utils/notification'
import { settle } from '@/utils/settle'
import { errorMessage, success, toast } from '@/utils/toast'
import { requireLogin } from '@/utils/navigation'

export default {
  components: { EmptyState },
  data() {
    return {
      filter: 'all',
      list: [],
      unread: 0,
      unavailable: false,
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
    setFilter(filter) {
      this.filter = filter
      this.load()
    },
    async load() {
      if (!requireLogin()) return
      this.loading = true
      try {
        const [result, unread] = await Promise.all(
          [
            listNotifications({
              page: 1,
              page_size: 50,
              is_read: this.filter === 'unread' ? false : undefined
            }),
            notificationUnreadCount()
          ].map(settle)
        )
        this.unavailable = !result.ok || !unread.ok
        if (result.ok) {
          this.list = result.value.list || []
        }
        if (unread.ok) {
          this.unread = Number(unread.value.unread_total || 0)
        }
      } catch (error) {
        toast(errorMessage(error, '通知加载失败'))
      } finally {
        this.loading = false
      }
    },
    tap(item) {
      item.is_read = true
      this.unread = Math.max(0, this.unread - 1)
      openNotification(item)
    },
    async readAll() {
      try {
        await markAllNotificationsRead()
        this.list.forEach((item) => {
          item.is_read = true
        })
        this.unread = 0
        success('已全部标记为已读')
      } catch (error) {
        toast(errorMessage(error, '操作失败'))
      }
    }
  }
}
</script>

<style scoped>
.mark-all {
  font-size: 24rpx;
  color: var(--primary);
  padding: 24rpx 0;
}

.unavailable {
  display: block;
  padding: 4rpx 4rpx 20rpx;
  font-size: 24rpx;
  color: var(--muted);
}

.list {
  padding: 20rpx 24rpx 40rpx;
}

.notice {
  background: var(--card);
  border-radius: 24rpx;
  padding: 26rpx 28rpx;
  margin-bottom: 18rpx;
}

.notice-head {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.notice-dot {
  margin-right: 12rpx;
  flex-shrink: 0;
}

.notice-title {
  font-size: 28rpx;
  color: var(--ink-deep);
  flex: 1;
}

.unread .notice-title {
  font-weight: 600;
}

.notice-content {
  display: block;
  margin-top: 12rpx;
  padding-left: 26rpx;
  font-size: 24rpx;
  color: var(--placeholder);
  line-height: 1.6;
}

.notice-link {
  margin-top: 14rpx;
  padding-left: 26rpx;
  font-size: 22rpx;
  color: var(--primary);
}
</style>
