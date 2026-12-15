<template>
  <view class="page-plain profile">
    <view class="head">
      <view v-if="loggedIn" class="user">
        <image v-if="user.avatar_url" :src="user.avatar_url" class="avatar-lg" mode="aspectFill" />
        <view v-else class="avatar-lg avatar-text-lg">{{ initial }}</view>
        <view class="grow user-info">
          <view class="row">
            <text class="nickname">{{ user.nickname || '求职者' }}</text>
            <text v-if="scopeText" class="scope">{{ scopeText }}</text>
          </view>
          <text class="mobile">{{ user.mobile_masked || '已登录' }}</text>
        </view>
        <view class="edit-entry" @tap="openEdit">编辑</view>
      </view>
      <view v-else class="guest">
        <view class="avatar-lg avatar-text-lg">?</view>
        <view class="grow user-info">
          <view class="nickname">登录后开启求职</view>
          <text class="mobile">投递简历 · 查看面试 · 与企业沟通</text>
        </view>
        <view class="login-btn" @tap="login">登录</view>
      </view>
    </view>

    <view class="stats card">
      <view class="stat" @tap="go('/pages/sub/applications/index')">
        <text class="stat-num">{{ stats.applications }}</text>
        <text class="stat-label">投递</text>
      </view>
      <view class="stat" @tap="go('/pages/sub/interviews/index')">
        <text class="stat-num">{{ stats.interviews }}</text>
        <text class="stat-label">面试</text>
      </view>
      <view class="stat" @tap="go('/pages/sub/profile/favorites')">
        <text class="stat-num">{{ stats.favorites }}</text>
        <text class="stat-label">收藏</text>
      </view>
      <view class="stat" @tap="go('/pages/sub/profile/history')">
        <text class="stat-num">{{ stats.views }}</text>
        <text class="stat-label">足迹</text>
      </view>
    </view>

    <view class="activity-banner" @tap="go('/pages/sub/activities/index')">
      <view class="grow">
        <view class="banner-title">活动中心</view>
        <view class="banner-sub">招聘会 · 直播带岗 · 求职红包</view>
      </view>
      <text class="banner-arrow">›</text>
    </view>

    <view class="card menu-card">
      <view class="menu-title">求职管理</view>
      <view class="menu" @tap="goAuth('/pages/sub/applications/index')">
        <text class="menu-icon blue">投</text>
        <text class="menu-label grow">我的投递</text>
        <text class="nav-arrow">›</text>
      </view>
      <view class="menu" @tap="goAuth('/pages/sub/interviews/index')">
        <text class="menu-icon orange">面</text>
        <text class="menu-label grow">我的面试</text>
        <text class="nav-arrow">›</text>
      </view>
      <view class="menu" @tap="goAuth('/pages/sub/profile/favorites')">
        <text class="menu-icon pink">藏</text>
        <text class="menu-label grow">我的收藏</text>
        <text class="nav-arrow">›</text>
      </view>
      <view class="menu" @tap="goAuth('/pages/sub/profile/history')">
        <text class="menu-icon green">迹</text>
        <text class="menu-label grow">浏览历史</text>
        <text class="nav-arrow">›</text>
      </view>
    </view>

    <view class="card menu-card">
      <view class="menu-title">更多服务</view>
      <view class="menu" @tap="goAuth('/pages/sub/notifications/index')">
        <text class="menu-icon indigo">信</text>
        <text class="menu-label grow">消息通知</text>
        <text v-if="unread" class="badge">{{ unread > 99 ? '99+' : unread }}</text>
        <text class="nav-arrow">›</text>
      </view>
      <view class="menu" @tap="go('/pages/sub/profile/feedback')">
        <text class="menu-icon teal">馈</text>
        <text class="menu-label grow">意见反馈</text>
        <text class="nav-arrow">›</text>
      </view>
      <view class="menu" @tap="go('/pages/sub/profile/about')">
        <text class="menu-icon slate">关</text>
        <text class="menu-label grow">关于我们</text>
        <text class="nav-arrow">›</text>
      </view>
    </view>

    <view v-if="loggedIn" class="logout-card" @tap="logoutConfirm">退出登录</view>
    <view class="version">招聘小程序 v{{ version }}</view>
  </view>
</template>

<script>
import { listApplications, listFavorites, listBrowseHistory, listInterviews } from '@/api'
import { logout } from '@/auth/session'
import { APP_VERSION } from '@/config'
import { useSessionStore } from '@/store/session'
import { goLogin } from '@/utils/navigation'
import { confirm, errorMessage, toast } from '@/utils/toast'

export default {
  data() {
    return {
      stats: { applications: 0, interviews: 0, favorites: 0, views: 0 },
      version: APP_VERSION
    }
  },
  computed: {
    loggedIn() {
      return useSessionStore().isLoggedIn
    },
    user() {
      return useSessionStore().user || {}
    },
    unread() {
      return useSessionStore().unreadNotifications
    },
    initial() {
      return String(this.user.nickname || '求').slice(0, 1)
    },
    scopeText() {
      const scope = useSessionStore().scope
      return scope === 'user' ? '求职者' : ''
    }
  },
  onShow() {
    if (this.loggedIn) this.loadStats()
  },
  methods: {
    go(url) {
      uni.navigateTo({
        url,
        fail: () => uni.switchTab({ url })
      })
    },
    goAuth(url) {
      if (!this.loggedIn) {
        goLogin(url)
        return
      }
      this.go(url)
    },
    login() {
      goLogin('/pages/profile/index')
    },
    openEdit() {
      if (!this.loggedIn) {
        this.login()
        return
      }
      uni.navigateTo({ url: '/pages/sub/profile/edit' })
    },
    async loadStats() {
      try {
        const [applications, interviews, favorites, history] = await Promise.all([
          listApplications({ page: 1, page_size: 1 }),
          listInterviews({ page: 1, page_size: 1 }),
          listFavorites({ page: 1, page_size: 1 }),
          listBrowseHistory({ page: 1, page_size: 1 })
        ])
        this.stats = {
          applications: Number(applications.total || 0),
          interviews: Number(interviews.total || 0),
          favorites: Number(favorites.total || 0),
          views: Number(history.total || 0)
        }
      } catch (error) {
        // 统计失败不影响主页使用。
      }
    },
    async logoutConfirm() {
      const ok = await confirm('确定退出当前账号吗？', '退出登录')
      if (!ok) return
      try {
        await logout()
        toast('已退出登录')
        setTimeout(() => uni.switchTab({ url: '/pages/home/index' }), 400)
      } catch (error) {
        toast(errorMessage(error, '退出失败'))
      }
    }
  }
}
</script>

<style scoped>
.profile {
  padding-bottom: 60rpx;
}

.head {
  background: linear-gradient(150deg, var(--primary-strong), var(--primary) 60%, var(--primary-bright));
  padding: 40rpx 32rpx 80rpx;
}

.user,
.guest {
  display: flex;
  align-items: center;
  color: var(--card);
}

.avatar-lg {
  width: 124rpx;
  height: 124rpx;
  border-radius: 50%;
  border: 4rpx solid rgba(255, 255, 255, 0.4);
  flex-shrink: 0;
}

.avatar-text-lg {
  display: flex;
  align-items: center;
  justify-content: center;
  background: rgba(255, 255, 255, 0.2);
  color: var(--card);
  font-size: 48rpx;
  font-weight: 600;
}

.user-info {
  margin-left: 26rpx;
}

.nickname {
  font-size: 38rpx;
  font-weight: 700;
}

.scope {
  margin-left: 12rpx;
  padding: 4rpx 14rpx;
  border-radius: 8rpx;
  background: rgba(255, 255, 255, 0.2);
  font-size: 20rpx;
}

.mobile {
  display: block;
  margin-top: 10rpx;
  font-size: 24rpx;
  color: rgba(255, 255, 255, 0.78);
}

.edit-entry,
.login-btn {
  height: 60rpx;
  padding: 0 30rpx;
  border-radius: 30rpx;
  background: rgba(255, 255, 255, 0.18);
  border: 2rpx solid rgba(255, 255, 255, 0.4);
  font-size: 24rpx;
  display: flex;
  align-items: center;
}

.stats {
  margin: -48rpx 24rpx 0;
  display: flex;
  padding: 28rpx 0;
}

.stat {
  flex: 1;
  display: flex;
  flex-direction: column;
  align-items: center;
}

.stat-num {
  font-size: 36rpx;
  font-weight: 700;
  color: var(--ink);
}

.stat-label {
  margin-top: 8rpx;
  font-size: 22rpx;
  color: var(--muted);
}

.activity-banner {
  margin: 24rpx;
  padding: 28rpx;
  border-radius: 24rpx;
  background: linear-gradient(120deg, var(--accent-soft), var(--accent-soft-2));
  display: flex;
  align-items: center;
}

.banner-title {
  font-size: 30rpx;
  font-weight: 600;
  color: var(--accent-strong);
}

.banner-sub {
  margin-top: 8rpx;
  font-size: 22rpx;
  color: var(--accent-strong);
}

.banner-arrow {
  color: var(--accent-strong);
  font-size: 40rpx;
}

.menu-card {
  margin: 24rpx;
  padding: 8rpx 28rpx 12rpx;
}

.menu-title {
  padding: 20rpx 0 8rpx;
  font-size: 24rpx;
  color: var(--muted);
}

.menu {
  display: flex;
  align-items: center;
  padding: 24rpx 0;
  border-bottom: 2rpx solid var(--bg);
}

.menu:last-child {
  border-bottom: none;
}

.menu-icon {
  width: 56rpx;
  height: 56rpx;
  border-radius: 16rpx;
  margin-right: 22rpx;
  display: flex;
  align-items: center;
  justify-content: center;
  font-size: 24rpx;
  font-weight: 600;
}

.blue {
  background: var(--primary-soft);
  color: var(--primary);
}

.orange {
  background: var(--accent-soft);
  color: var(--accent-strong);
}

.pink {
  background: var(--pink-soft);
  color: var(--pink);
}

.green {
  background: var(--success-soft);
  color: var(--success-strong);
}

.indigo {
  background: var(--indigo-soft);
  color: var(--indigo);
}

.teal {
  background: var(--teal-soft);
  color: var(--teal);
}

.slate {
  background: var(--line-soft);
  color: var(--ink-soft);
}

.menu-label {
  font-size: 28rpx;
  color: var(--ink-deep);
}

.logout-card {
  margin: 32rpx 24rpx 0;
  background: var(--card);
  border-radius: 24rpx;
  padding: 30rpx;
  text-align: center;
  color: var(--danger);
  font-size: 28rpx;
}

.version {
  margin-top: 36rpx;
  text-align: center;
  font-size: 22rpx;
  color: var(--line-strong);
}
</style>
