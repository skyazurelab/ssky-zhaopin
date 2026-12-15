<template>
  <view class="page">
    <view v-if="fair" class="card">
      <view class="title">{{ fair.title }}</view>
      <view class="tags head-tags">
        <text class="tag">{{ fair.type === 'online' ? '线上' : '线下' }}</text>
        <text v-if="fair.venue" class="tag">{{ fair.venue }}</text>
        <text v-if="fair.company_count" class="tag">{{ fair.company_count }} 家企业</text>
        <text v-if="fair.job_count" class="tag">{{ fair.job_count }} 个职位</text>
      </view>
      <view class="info-row">
        <text class="muted small">活动时间</text>
        <text>{{ formatDateTime(fair.start_at) }} - {{ formatDateTime(fair.end_at) }}</text>
      </view>
      <view v-if="fair.signup_deadline" class="info-row">
        <text class="muted small">报名截止</text>
        <text>{{ formatDateTime(fair.signup_deadline) }}</text>
      </view>
      <view v-if="fair.capacity" class="info-row">
        <text class="muted small">名额</text>
        <text>{{ fair.signup_count || 0 }} / {{ fair.capacity }}</text>
      </view>
    </view>

    <view v-if="fair" class="card">
      <view class="subtitle">活动介绍</view>
      <rich-text class="rich-text intro" :nodes="descriptionHtml" />
    </view>

    <view v-if="fair" class="card">
      <view class="subtitle">{{ fair.my_signup ? '我的报名' : '立即报名' }}</view>
      <template v-if="fair.my_signup">
        <view class="info-row">
          <text class="muted small">姓名</text>
          <text>{{ fair.my_signup.name }}</text>
        </view>
        <view class="info-row">
          <text class="muted small">手机号</text>
          <text>{{ fair.my_signup.phone }}</text>
        </view>
        <view class="info-row">
          <text class="muted small">状态</text>
          <text>{{ signupStatus(fair.my_signup.status) }}</text>
        </view>
        <button class="btn btn-danger cancel" @tap="cancel">取消报名</button>
      </template>
      <template v-else>
        <view class="field">
          <view class="field-label">姓名 *</view>
          <input v-model="form.name" class="input" maxlength="30" placeholder="请输入姓名" />
        </view>
        <view class="field">
          <view class="field-label">手机号 *</view>
          <input v-model="form.phone" class="input" type="number" maxlength="11" placeholder="请输入手机号" />
        </view>
        <view class="field">
          <view class="field-label">使用简历</view>
          <picker mode="selector" :range="resumeOptions" range-key="label" :value="resumeIndex" @change="onResume">
            <view class="picker">{{ resumeLabel }}</view>
          </picker>
        </view>
        <button class="btn" :class="{ 'btn-disabled': submitting }" @tap="signup">
          {{ submitting ? '提交中…' : '提交报名' }}
        </button>
      </template>
    </view>

    <view v-if="loading" class="spinner">加载中…</view>
  </view>
</template>

<script>
import { cancelJobFairSignup, getJobFair, listResumes, signupJobFair } from '@/api'
import { isLoggedIn } from '@/auth/session'
import { formatDateTime } from '@/utils/format'
import { requireLogin } from '@/utils/navigation'
import { confirm, errorMessage, success, toast } from '@/utils/toast'

function toHtml(value) {
  const text = String(value || '')
  if (!text) return '<p>暂无介绍</p>'
  if (/<[a-z][\s\S]*>/i.test(text)) return text
  return text
    .split(/\n+/)
    .filter(Boolean)
    .map((line) => `<p>${line}</p>`)
    .join('')
}

export default {
  data() {
    return {
      id: 0,
      fair: null,
      loading: false,
      submitting: false,
      form: { name: '', phone: '' },
      resumes: [],
      resumeId: 0
    }
  },
  computed: {
    descriptionHtml() {
      return toHtml(this.fair && this.fair.description)
    },
    resumeOptions() {
      return [{ id: 0, label: '不关联简历' }].concat(
        this.resumes.map((item) => ({ id: item.id, label: item.title }))
      )
    },
    resumeIndex() {
      const index = this.resumeOptions.findIndex((item) => item.id === this.resumeId)
      return index < 0 ? 0 : index
    },
    resumeLabel() {
      return this.resumeOptions[this.resumeIndex].label
    }
  },
  onLoad(options) {
    this.id = Number(options.id)
    this.load()
  },
  methods: {
    formatDateTime,
    signupStatus(status) {
      const map = {
        pending: '待确认',
        confirmed: '已确认',
        checked_in: '已签到',
        cancelled: '已取消',
        rejected: '未通过'
      }
      return map[status] || status
    },
    async load() {
      this.loading = true
      try {
        this.fair = await getJobFair(this.id)
      } catch (error) {
        toast(errorMessage(error, '招聘会加载失败'))
      } finally {
        this.loading = false
      }
    },
    async loadResumes() {
      try {
        const result = await listResumes({ page: 1, page_size: 20 })
        this.resumes = result.list || []
        const def = this.resumes.find((item) => item.is_default)
        if (def) this.resumeId = def.id
      } catch (error) {
        // 简历列表失败时仍可不关联简历报名。
      }
    },
    onResume(event) {
      this.resumeId = this.resumeOptions[Number(event.detail.value)].id
    },
    async signup() {
      if (!requireLogin()) return
      if (this.submitting) return
      if (!this.form.name.trim()) return toast('请填写姓名')
      if (!/^1\d{10}$/.test(this.form.phone)) return toast('请填写正确的手机号')
      this.submitting = true
      try {
        const signup = await signupJobFair(this.id, {
          name: this.form.name.trim(),
          phone: this.form.phone,
          resume_id: this.resumeId || undefined
        })
        this.fair.my_signup = signup
        success('报名成功')
      } catch (error) {
        toast(errorMessage(error, '报名失败'))
      } finally {
        this.submitting = false
      }
    },
    async cancel() {
      const ok = await confirm('确定取消该招聘会报名吗？')
      if (!ok) return
      try {
        await cancelJobFairSignup(this.id)
        this.fair.my_signup = null
        success('已取消报名')
      } catch (error) {
        toast(errorMessage(error, '取消失败'))
      }
    }
  },
  onShow() {
    // 未登录时不请求简历接口，避免 401 把访客直接踢到登录页。
    if (isLoggedIn() && !this.resumes.length) this.loadResumes()
  }
}
</script>

<style scoped>
.title {
  font-size: 36rpx;
  font-weight: 700;
}

.head-tags {
  margin-top: 18rpx;
}

.info-row {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 24rpx;
  padding: 16rpx 0;
  font-size: 26rpx;
}

.intro {
  display: block;
  margin-top: 16rpx;
}

.picker {
  height: 80rpx;
  line-height: 80rpx;
  padding: 0 24rpx;
  background: var(--bg);
  border-radius: 14rpx;
  font-size: 28rpx;
}

.cancel {
  margin-top: 20rpx;
}
</style>
