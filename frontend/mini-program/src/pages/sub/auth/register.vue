<template>
  <view class="page auth-page">
    <view class="brand">
      <view class="brand-mark">聘</view>
      <view class="brand-title">创建账号</view>
      <view class="brand-sub">一分钟开启求职之旅</view>
    </view>

    <view class="card form-card">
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
        <input v-model="nickname" class="code-input" maxlength="20" placeholder="昵称（选填）" />
      </view>
      <view class="input-wrap">
        <input v-model="password" class="code-input" password placeholder="设置密码（至少 8 位）" />
      </view>
      <view class="input-wrap">
        <input v-model="confirmPassword" class="code-input" password placeholder="确认密码" />
      </view>

      <button class="btn submit" :class="{ 'btn-disabled': submitting }" @tap="submit">
        {{ submitting ? '注册中…' : '注册并登录' }}
      </button>

      <view class="agree" @tap="agreed = !agreed">
        <view class="checkbox" :class="{ checked: agreed }">{{ agreed ? '✓' : '' }}</view>
        <text class="agree-text">我已阅读并同意《用户协议》和《隐私政策》</text>
      </view>
    </view>
  </view>
</template>

<script>
import { register, sendSmsCode } from '@/api'
import { useSessionStore } from '@/store/session'
import { errorMessage, success, toast } from '@/utils/toast'

export default {
  data() {
    return {
      mobile: '',
      smsCode: '',
      nickname: '',
      password: '',
      confirmPassword: '',
      agreed: false,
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
      if (!/^1\d{10}$/.test(this.mobile)) {
        toast('请输入正确的手机号')
        return
      }
      try {
        await sendSmsCode(this.mobile, 'register')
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
      if (this.submitting) return
      if (!/^1\d{10}$/.test(this.mobile)) return toast('请输入正确的手机号')
      if (!/^\d{4,6}$/.test(this.smsCode)) return toast('请输入验证码')
      if (this.password.length < 8) return toast('密码至少 8 位')
      if (this.password !== this.confirmPassword) return toast('两次密码输入不一致')
      if (!this.agreed) return toast('请先同意用户协议和隐私政策')
      this.submitting = true
      try {
        const result = await register({
          mobile: this.mobile,
          sms_code: this.smsCode,
          password: this.password,
          nickname: this.nickname || undefined
        })
        useSessionStore().setLogin(result)
        success('注册成功')
        setTimeout(() => {
          const pages = getCurrentPages()
          if (pages.length > 1) uni.navigateBack()
          else uni.switchTab({ url: '/pages/home/index' })
        }, 500)
      } catch (error) {
        toast(errorMessage(error, '注册失败'))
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

.brand {
  display: flex;
  flex-direction: column;
  align-items: center;
}

.brand-mark {
  width: 96rpx;
  height: 96rpx;
  border-radius: 26rpx;
  background: linear-gradient(135deg, var(--primary-strong), var(--primary-bright));
  color: var(--card);
  font-size: 42rpx;
  font-weight: 700;
  display: flex;
  align-items: center;
  justify-content: center;
}

.brand-title {
  margin-top: 24rpx;
  font-size: 38rpx;
  font-weight: 700;
}

.brand-sub {
  margin-top: 8rpx;
  font-size: 24rpx;
  color: var(--muted);
}

.form-card {
  margin-top: 36rpx;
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

.agree {
  display: flex;
  align-items: center;
  margin-top: 28rpx;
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
}

.checkbox.checked {
  background: var(--primary);
  border-color: var(--primary);
}

.agree-text {
  font-size: 22rpx;
  color: var(--muted);
}
</style>
