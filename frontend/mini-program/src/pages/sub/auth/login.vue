<template>
  <view class="page auth-page">
    <view class="brand">
      <view class="brand-mark">聘</view>
      <view class="brand-title">欢迎回来</view>
      <view class="brand-sub">登录后投递简历、查看面试进度</view>
    </view>

    <view class="card form-card">
      <view class="mode-tabs">
        <view class="mode" :class="{ active: mode === 'password' }" @tap="mode = 'password'">
          密码登录
        </view>
        <view class="mode" :class="{ active: mode === 'sms' }" @tap="mode = 'sms'">验证码登录</view>
      </view>

      <view class="input-wrap">
        <text class="prefix">+86</text>
        <input
          v-model="mobile"
          class="code-input"
          type="number"
          maxlength="11"
          placeholder="请输入手机号"
          placeholder-class="ph"
        />
      </view>

      <view v-if="mode === 'password'" class="input-wrap">
        <input
          v-model="password"
          class="code-input"
          password
          placeholder="请输入密码"
          placeholder-class="ph"
          @confirm="submit"
        />
      </view>
      <view v-else class="input-wrap">
        <input
          v-model="smsCode"
          class="code-input"
          type="number"
          maxlength="6"
          placeholder="请输入验证码"
          placeholder-class="ph"
          @confirm="submit"
        />
        <text class="send-code" :class="{ disabled: countdown > 0 || sending }" @tap="sendCode">
          {{ countdown > 0 ? `${countdown}s` : sending ? '发送中' : '获取验证码' }}
        </text>
      </view>

      <button class="btn submit" :class="{ 'btn-disabled': submitting }" @tap="submit">
        {{ submitting ? '登录中…' : '登录' }}
      </button>

      <!-- #ifdef MP-WEIXIN -->
      <button class="wx-btn" @tap="wechatLogin">微信一键登录</button>
      <!-- #endif -->

      <view class="links">
        <text @tap="openRegister">注册账号</text>
        <text @tap="openForgot">忘记密码</text>
      </view>

      <view class="agree" @tap="agreed = !agreed">
        <view class="checkbox" :class="{ checked: agreed }">{{ agreed ? '✓' : '' }}</view>
        <text class="agree-text">
          已阅读并同意
          <text class="link" @tap.stop="openAgreement('user_agreement')">《用户协议》</text>
          和
          <text class="link" @tap.stop="openAgreement('privacy_policy')">《隐私政策》</text>
        </text>
      </view>

      <view v-if="isDev" class="dev-hint">本地联调：短信验证码固定 123456</view>
    </view>
  </view>
</template>

<script>
import { sendSmsCode } from '@/api'
import { loginWithPassword, loginWithSms, loginWithWechat } from '@/auth/session'
import { errorMessage, success, toast } from '@/utils/toast'

const TAB_PAGES = [
  '/pages/home/index',
  '/pages/jobs/index',
  '/pages/messages/index',
  '/pages/resumes/index',
  '/pages/profile/index'
]

export default {
  data() {
    return {
      mode: 'password',
      mobile: '',
      password: '',
      smsCode: '',
      agreed: false,
      redirect: '',
      countdown: 0,
      timer: null,
      sending: false,
      submitting: false,
      isDev: Boolean(import.meta.env.DEV)
    }
  },
  onLoad(options) {
    this.redirect = options.redirect ? decodeURIComponent(options.redirect) : ''
    if (options.mode === 'sms') this.mode = 'sms'
  },
  onUnload() {
    if (this.timer) clearInterval(this.timer)
  },
  methods: {
    validMobile() {
      if (!/^1\d{10}$/.test(this.mobile)) {
        toast('请输入正确的手机号')
        return false
      }
      return true
    },
    async sendCode() {
      if (this.countdown > 0 || this.sending) return
      if (!this.validMobile()) return
      this.sending = true
      try {
        await sendSmsCode(this.mobile, 'login')
        success('验证码已发送')
        this.countdown = 60
        this.timer = setInterval(() => {
          this.countdown -= 1
          if (this.countdown <= 0) clearInterval(this.timer)
        }, 1000)
      } catch (error) {
        toast(errorMessage(error, '验证码发送失败'))
      } finally {
        this.sending = false
      }
    },
    async submit() {
      if (this.submitting) return
      if (!this.validMobile()) return
      if (!this.agreed) {
        toast('请先同意用户协议和隐私政策')
        return
      }
      if (this.mode === 'password' && !this.password) {
        toast('请输入密码')
        return
      }
      if (this.mode === 'sms' && !/^\d{4,6}$/.test(this.smsCode)) {
        toast('请输入验证码')
        return
      }
      this.submitting = true
      try {
        if (this.mode === 'password') await loginWithPassword(this.mobile, this.password)
        else await loginWithSms(this.mobile, this.smsCode)
        success('登录成功')
        setTimeout(() => this.afterLogin(), 400)
      } catch (error) {
        toast(errorMessage(error, '登录失败'))
      } finally {
        this.submitting = false
      }
    },
    afterLogin() {
      const target = this.redirect
      if (target) {
        const [path] = target.split('?')
        if (TAB_PAGES.includes(path)) {
          uni.switchTab({ url: path })
        } else {
          uni.redirectTo({ url: target })
        }
        return
      }
      const pages = getCurrentPages()
      if (pages.length > 1) uni.navigateBack()
      else uni.switchTab({ url: '/pages/home/index' })
    },
    async wechatLogin() {
      if (!this.agreed) {
        toast('请先同意用户协议和隐私政策')
        return
      }
      uni.login({
        provider: 'weixin',
        success: async (res) => {
          if (!res.code) {
            toast('微信授权失败')
            return
          }
          try {
            await loginWithWechat(res.code)
            success('登录成功')
            setTimeout(() => this.afterLogin(), 400)
          } catch (error) {
            toast(errorMessage(error, '微信登录失败，请使用手机号登录'))
          }
        },
        fail: () => toast('微信授权失败')
      })
    },
    openRegister() {
      uni.navigateTo({ url: `/pages/sub/auth/register${this.redirect ? `?redirect=${encodeURIComponent(this.redirect)}` : ''}` })
    },
    openForgot() {
      uni.navigateTo({ url: '/pages/sub/auth/forgot' })
    },
    openAgreement(code) {
      uni.navigateTo({ url: `/pages/sub/agreements/detail?code=${code}` })
    }
  }
}
</script>

<style scoped>
.auth-page {
  padding-top: 60rpx;
}

.brand {
  display: flex;
  flex-direction: column;
  align-items: center;
}

.brand-mark {
  width: 112rpx;
  height: 112rpx;
  border-radius: 30rpx;
  background: linear-gradient(135deg, var(--primary-strong), var(--primary-bright));
  color: var(--card);
  font-size: 48rpx;
  font-weight: 700;
  display: flex;
  align-items: center;
  justify-content: center;
  box-shadow: 0 12rpx 30rpx rgba(37, 99, 235, 0.28);
}

.brand-title {
  margin-top: 28rpx;
  font-size: 40rpx;
  font-weight: 700;
}

.brand-sub {
  margin-top: 10rpx;
  font-size: 24rpx;
  color: var(--muted);
}

.form-card {
  margin-top: 44rpx;
}

.mode-tabs {
  display: flex;
  gap: 40rpx;
  margin-bottom: 28rpx;
}

.mode {
  font-size: 30rpx;
  color: var(--muted);
  padding-bottom: 12rpx;
  border-bottom: 4rpx solid transparent;
}

.mode.active {
  color: var(--ink);
  font-weight: 600;
  border-bottom-color: var(--primary);
}

.input-wrap {
  display: flex;
  align-items: center;
  height: 96rpx;
  background: var(--bg);
  border-radius: 14rpx;
  padding: 0 24rpx;
  margin-bottom: 20rpx;
}

.prefix {
  font-size: 28rpx;
  color: var(--ink-soft);
  margin-right: 20rpx;
  padding-right: 20rpx;
  border-right: 2rpx solid var(--line);
}

.code-input {
  flex: 1;
  font-size: 28rpx;
}

.ph {
  color: var(--muted);
}

.send-code {
  font-size: 26rpx;
  color: var(--primary);
  padding-left: 20rpx;
}

.send-code.disabled {
  color: var(--muted);
}

.submit {
  margin-top: 12rpx;
}

.wx-btn {
  margin-top: 20rpx;
  height: 88rpx;
  border-radius: 16rpx;
  background: var(--success-soft);
  color: var(--success-strong);
  font-size: 30rpx;
  display: flex;
  align-items: center;
  justify-content: center;
}

.wx-btn::after {
  border: none;
}

.links {
  display: flex;
  justify-content: space-between;
  margin-top: 30rpx;
  font-size: 26rpx;
  color: var(--primary);
}

.agree {
  display: flex;
  align-items: flex-start;
  margin-top: 32rpx;
}

.checkbox {
  width: 32rpx;
  height: 32rpx;
  border: 2rpx solid var(--line-strong);
  border-radius: 8rpx;
  margin-right: 12rpx;
  font-size: 22rpx;
  color: var(--card);
  display: flex;
  align-items: center;
  justify-content: center;
  flex-shrink: 0;
  margin-top: 2rpx;
}

.checkbox.checked {
  background: var(--primary);
  border-color: var(--primary);
}

.agree-text {
  font-size: 22rpx;
  color: var(--muted);
  line-height: 1.6;
}

.link {
  color: var(--primary);
}

.dev-hint {
  margin-top: 24rpx;
  padding: 12rpx 16rpx;
  border-radius: 10rpx;
  background: var(--warning-soft);
  color: var(--warning);
  font-size: 22rpx;
  text-align: center;
}
</style>
