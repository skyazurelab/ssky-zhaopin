<template>
  <view class="page about">
    <view class="brand">
      <view class="logo">聘</view>
      <view class="name">{{ tenantName }}</view>
      <view class="version">版本 {{ version }}</view>
    </view>

    <view class="card intro">
      <text class="intro-text">
        我们致力于连接求职者与优质企业，提供真实职位、及时反馈与安心沟通的求职体验。
      </text>
    </view>

    <view class="card menu">
      <view class="menu-row" @tap="openAgreement('user_agreement')">
        <text class="grow">用户服务协议</text>
        <text class="nav-arrow">›</text>
      </view>
      <view class="menu-row" @tap="openAgreement('privacy_policy')">
        <text class="grow">隐私政策</text>
        <text class="nav-arrow">›</text>
      </view>
      <view class="menu-row" @tap="openAgreementList">
        <text class="grow">全部协议</text>
        <text class="nav-arrow">›</text>
      </view>
    </view>

    <view class="card contact">
      <view class="contact-title">联系我们</view>
      <view class="contact-row">
        <text class="muted small">客服邮箱</text>
        <text>support@example.com</text>
      </view>
      <view class="contact-row">
        <text class="muted small">服务时间</text>
        <text>工作日 9:00 - 18:00</text>
      </view>
      <view class="contact-row">
        <text class="muted small">接口环境</text>
        <text class="tiny break">{{ apiBase }}</text>
      </view>
    </view>

    <view class="footer">© 2026 {{ tenantName }}</view>
  </view>
</template>

<script>
import { listAgreements } from '@/api'
import { API_BASE_URL, APP_VERSION } from '@/config'
import { useSessionStore } from '@/store/session'
import { errorMessage, toast } from '@/utils/toast'

export default {
  data() {
    return {
      version: APP_VERSION,
      apiBase: API_BASE_URL,
      agreements: []
    }
  },
  computed: {
    tenantName() {
      const tenant = useSessionStore().tenant
      return (tenant && tenant.name) || '招聘平台'
    }
  },
  onLoad() {
    this.loadAgreements()
  },
  methods: {
    async loadAgreements() {
      try {
        const result = await listAgreements()
        this.agreements = result.list || []
      } catch (error) {
        // 协议加载失败不阻断页面。
      }
    },
    openAgreement(code) {
      uni.navigateTo({ url: `/pages/sub/agreements/detail?code=${code}` })
    },
    openAgreementList() {
      if (!this.agreements.length) {
        toast(errorMessage(null, '暂无其他协议'))
        return
      }
      uni.showActionSheet({
        itemList: this.agreements.map((item) => item.title),
        success: (res) => {
          const target = this.agreements[res.tapIndex]
          if (target) this.openAgreement(target.code)
        }
      })
    }
  }
}
</script>

<style scoped>
.about {
  padding-bottom: 60rpx;
}

.brand {
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 40rpx 0 44rpx;
}

.logo {
  width: 128rpx;
  height: 128rpx;
  border-radius: 32rpx;
  background: linear-gradient(135deg, var(--primary-strong), var(--primary-bright));
  color: var(--card);
  font-size: 54rpx;
  font-weight: 700;
  display: flex;
  align-items: center;
  justify-content: center;
  box-shadow: 0 14rpx 32rpx rgba(37, 99, 235, 0.25);
}

.name {
  margin-top: 24rpx;
  font-size: 36rpx;
  font-weight: 700;
}

.version {
  margin-top: 8rpx;
  font-size: 22rpx;
  color: var(--muted);
}

.intro {
  margin-bottom: 24rpx;
}

.intro-text {
  font-size: 26rpx;
  color: var(--ink-soft);
  line-height: 1.8;
}

.menu {
  padding: 8rpx 28rpx;
  margin-bottom: 24rpx;
}

.menu-row {
  display: flex;
  align-items: center;
  padding: 28rpx 0;
  font-size: 28rpx;
  border-bottom: 2rpx solid var(--bg);
}

.menu-row:last-child {
  border-bottom: none;
}

.contact-title {
  font-size: 30rpx;
  font-weight: 600;
  margin-bottom: 16rpx;
}

.contact-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  gap: 20rpx;
  padding: 16rpx 0;
  font-size: 26rpx;
}

.break {
  word-break: break-all;
  text-align: right;
  max-width: 70%;
}

.footer {
  margin-top: 40rpx;
  text-align: center;
  font-size: 22rpx;
  color: var(--line-strong);
}
</style>
