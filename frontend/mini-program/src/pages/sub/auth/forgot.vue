<template>
  <view class="page auth-page">
    <view class="head">
      <view class="title">找回密码</view>
      <view class="muted small head-sub">通过手机号验证后设置新密码</view>
    </view>

    <view class="card">
      <view class="input-wrap">
        <text class="prefix">+86</text>
        <input v-model="mobile" class="code-input" type="number" maxlength="11" placeholder="手机号" />
      </view>
      <view class="input-wrap">
        <input v-model="smsCode" class="code-input" type="number" maxlength="6" placeholder="验证码" />
        <text class="send-code" :class="{ disabled: countdown > 0 }" @tap="sendCode">
          {{ countdown > 0 ? `${countdown}s` : '获取验证码' }}
        </text>
      </view>
      <view class="input-wrap">
        <input v-model="password" class="code-input" password placeholder="新密码（至少 8 位）" />
      </view>
      <view class="input-wrap">
        <input v-model="confirmPassword" class="code-input" password placeholder="确认新密码" />
      </view>
      <button class="btn submit" :class="{ 'btn-disabled': submitting }" @tap="submit">
        {{ submitting ? '提交中…' : '重置密码' }}
      </button>
    </view>
  </view>
</template>

<script>
import { resetPassword, sendSmsCode } from '@/api'
import { errorMessage, success, toast } from '@/utils/toast'

export default {
  data() {
    return {
      mobile: '',
      smsCode: '',
      password: '',
      confirmPassword: '',
      countdown: 0,
      timer: null,
      submitting: false
    }
  },
  onUnload() {
    if (this.timer) clearInterval(this.timer)
  },
  methods: {
    async sendCode() {
      if (this.countdown > 0) return
      if (!/^1\d{10}$/.test(this.mobile)) return toast('请输入正确的手机号')
      try {
        await sendSmsCode(this.mobile, 'reset')
        success('验证码已发送')
        this.countdown = 60
        this.timer = setInterval(() => {
          this.countdown -= 1
          if (this.countdown <= 0) clearInterval(this.timer)
        }, 1000)
      } catch (error) {
        toast(errorMessage(error, '验证码发送失败'))
      }
    },
    async submit() {
      if (!/^1\d{10}$/.test(this.mobile)) return toast('请输入正确的手机号')
      if (!/^\d{4,6}$/.test(this.smsCode)) return toast('请输入验证码')
      if (this.password.length < 8) return toast('密码至少 8 位')
      if (this.password !== this.confirmPassword) return toast('两次密码输入不一致')
      this.submitting = true
      try {
        await resetPassword({ mobile: this.mobile, sms_code: this.smsCode, new_password: this.password })
        success('密码已重置')
        setTimeout(() => uni.navigateBack(), 600)
      } catch (error) {
        toast(errorMessage(error, '重置失败'))
      } finally {
        this.submitting = false
      }
    }
  }
}
</script>

<style scoped>
.auth-page {
  padding-top: 40rpx;
}

.head {
  padding: 0 8rpx 32rpx;
}

.head .title {
  font-size: 44rpx;
  font-weight: 700;
}

.head-sub {
  margin-top: 12rpx;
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
</style>
