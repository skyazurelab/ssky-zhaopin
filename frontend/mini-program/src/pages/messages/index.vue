<template>
  <view class="page-plain">
    <template v-if="!loggedIn">
      <AuthGate title="登录后查看消息" text="与企业沟通、接收面试通知" @login="login" />
    </template>

    <template v-else>
      <view class="tabs">
        <view class="tab" :class="{ 'tab-active': tab === 'chat' }" @tap="switchTab('chat')">
          沟通
          <text v-if="unreadMessages" class="tab-badge">{{ unreadMessages }}</text>
        </view>
        <view class="tab" :class="{ 'tab-active': tab === 'notice' }" @tap="switchTab('notice')">
          通知
          <text v-if="unreadNotices" class="tab-badge">{{ unreadNotices }}</text>
        </view>
      </view>

      <view v-if="tab === 'chat'" class="list">
        <view
          v-for="item in conversations"
          :key="item.id"
          class="conversation"
          @tap="openChat(item)"
        >
          <view class="avatar avatar-text">{{ peerInitial(item) }}</view>
          <view class="grow">
            <view class="row-between">
              <text class="peer ellipsis">{{ item.peer && item.peer.name }}</text>
              <text class="tiny muted">{{ item.last_message ? relativeTime(item.last_message.sent_at) : relativeTime(item.updated_at) }}</text>
            </view>
            <view class="row-between preview-line">
              <text class="preview ellipsis">
                {{ item.last_message ? item.last_message.preview || messagePreview(item.last_message.type) : '开始沟通吧' }}
              </text>
              <text v-if="item.unread_count" class="badge">{{ item.unread_count > 99 ? '99+' : item.unread_count }}</text>
            </view>
            <text v-if="item.job" class="tiny muted job-ref">沟通职位：{{ item.job.title }}</text>
          </view>
        </view>
        <EmptyState v-if="!loading && !conversations.length" text="暂无沟通消息" action-text="去找职位" @action="openJobs" />
        <view v-if="loading && !conversations.length" class="spinner">加载中…</view>
      </view>

      <view v-else class="list">
        <view class="notice-toolbar">
          <text class="muted small">未读 {{ unreadNotices }} 条</text>
          <text v-if="unreadNotices" class="mark-all" @tap="readAll">全部已读</text>
        </view>
        <text v-if="noticeUnavailable" class="muted small notice-unavailable">通知服务暂不可用，请稍后重试</text>
        <view
          v-for="item in notifications"
          :key="item.id"
          class="notice"
          :class="{ unread: !item.is_read }"
          @tap="tapNotice(item)"
        >
          <view class="notice-head">
            <view class="row grow">
              <text v-if="!item.is_read" class="dot notice-dot" />
              <text class="notice-title ellipsis">{{ item.title }}</text>
            </view>
            <text class="tiny muted">{{ relativeTime(item.created_at) }}</text>
          </view>
          <text v-if="item.content" class="notice-content line-2">{{ item.content }}</text>
        </view>
        <EmptyState v-if="!loading && !notifications.length && !noticeUnavailable" text="暂无通知" />
        <view v-if="loading && !notifications.length" class="spinner">加载中…</view>
        <view v-if="notifications.length" class="all-link" @tap="openAllNotifications">查看全部通知</view>
      </view>
    </template>
  </view>
</template>

<script>
import {
  conversationUnreadCount,
  listConversations,
  listNotifications,
  markAllNotificationsRead,
  notificationUnreadCount
} from '@/api'
import AuthGate from '@/components/AuthGate.vue'
import EmptyState from '@/components/EmptyState.vue'
import { useSessionStore } from '@/store/session'
import { relativeTime } from '@/utils/format'
import { goLogin } from '@/utils/navigation'
import { openNotification } from '@/utils/notification'
import { settle } from '@/utils/settle'
import { errorMessage, success, toast } from '@/utils/toast'

export default {
  components: { AuthGate, EmptyState },
  data() {
    return {
      tab: 'chat',
      loading: false,
      conversations: [],
      notifications: [],
      unreadMessages: 0,
      unreadNotices: 0,
      noticeUnavailable: false
    }
  },
  computed: {
    loggedIn() {
      return useSessionStore().isLoggedIn
    }
  },
  onShow() {
    if (!this.loggedIn) return
    this.load()
  },
  onPullDownRefresh() {
    if (!this.loggedIn) {
      uni.stopPullDownRefresh()
      return
    }
    this.load().finally(() => uni.stopPullDownRefresh())
  },
  methods: {
    relativeTime,
    login() {
      goLogin('/pages/messages/index')
    },
    switchTab(tab) {
      this.tab = tab
      this.load()
    },
    peerInitial(item) {
      const name = (item.peer && item.peer.name) || '企'
      return String(name).slice(0, 1)
    },
    messagePreview(type) {
      return type === 'image' ? '[图片]' : type === 'file' ? '[文件]' : '[消息]'
    },
    async load() {
      this.loading = true
      try {
        const [conversations, unread, notifications, noticeUnread] = await Promise.all(
          [
            listConversations({ page: 1, page_size: 30 }),
            conversationUnreadCount(),
            listNotifications({ page: 1, page_size: 20 }),
            notificationUnreadCount()
          ].map(settle)
        )
        if (conversations.ok) {
          this.conversations = conversations.value.list || []
        }
        if (unread.ok) {
          this.unreadMessages = Number(unread.value.unread_total || 0)
        }
        this.noticeUnavailable = !notifications.ok || !noticeUnread.ok
        if (notifications.ok) {
          this.notifications = notifications.value.list || []
        }
        if (noticeUnread.ok) {
          this.unreadNotices = Number(noticeUnread.value.unread_total || 0)
        }
        if (!conversations.ok) {
          toast(errorMessage(conversations.error, '消息加载失败'))
        }
        useSessionStore().setUnread(this.unreadNotices, this.unreadMessages)
      } catch (error) {
        toast(errorMessage(error, '消息加载失败'))
      } finally {
        this.loading = false
      }
    },
    openChat(item) {
      const name = (item.peer && item.peer.name) || '聊天'
      uni.navigateTo({
        url: `/pages/sub/messages/chat?id=${item.id}&name=${encodeURIComponent(name)}`
      })
    },
    tapNotice(item) {
      item.is_read = true
      this.unreadNotices = Math.max(0, this.unreadNotices - 1)
      openNotification(item)
    },
    async readAll() {
      try {
        await markAllNotificationsRead()
        this.notifications.forEach((item) => {
          item.is_read = true
        })
        this.unreadNotices = 0
        success('已全部标记为已读')
      } catch (error) {
        toast(errorMessage(error, '操作失败'))
      }
    },
    openAllNotifications() {
      uni.navigateTo({ url: '/pages/sub/notifications/index' })
    },
    openJobs() {
      uni.switchTab({ url: '/pages/jobs/index' })
    }
  }
}
</script>

<style scoped>
.list {
  padding: 20rpx 24rpx 40rpx;
}

.tab-badge {
  display: inline-block;
  min-width: 28rpx;
  height: 28rpx;
  line-height: 28rpx;
  padding: 0 8rpx;
  margin-left: 8rpx;
  border-radius: 14rpx;
  background: var(--danger-strong);
  color: var(--card);
  font-size: 18rpx;
  text-align: center;
  vertical-align: 4rpx;
}

.conversation {
  display: flex;
  align-items: center;
  background: var(--card);
  border-radius: 24rpx;
  padding: 26rpx;
  margin-bottom: 18rpx;
}

.conversation .avatar {
  margin-right: 22rpx;
  font-size: 32rpx;
}

.peer {
  font-size: 30rpx;
  font-weight: 600;
  max-width: 70%;
}

.preview-line {
  margin-top: 10rpx;
}

.preview {
  font-size: 25rpx;
  color: var(--placeholder);
  max-width: 78%;
}

.job-ref {
  display: block;
  margin-top: 8rpx;
}

.notice-toolbar {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 4rpx 4rpx 18rpx;
}

.mark-all {
  font-size: 24rpx;
  color: var(--primary);
}

.notice-unavailable {
  display: block;
  padding: 0 4rpx 16rpx;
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

.all-link {
  padding: 20rpx 0;
  text-align: center;
  font-size: 24rpx;
  color: var(--primary);
}
</style>
