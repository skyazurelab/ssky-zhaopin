<template>
  <view class="page">
    <view class="card">
      <view class="field">
        <view class="field-label">昵称 *</view>
        <input v-model="form.nickname" class="input" maxlength="20" placeholder="请输入昵称" />
      </view>
      <view class="field">
        <view class="field-label">头像地址</view>
        <input v-model="form.avatar_url" class="input" placeholder="https://…" />
      </view>
      <view class="field">
        <view class="field-label">性别</view>
        <picker mode="selector" :range="genderOptions" range-key="label" :value="genderIndex" @change="onGender">
          <view class="picker">{{ genderLabel }}</view>
        </picker>
      </view>
      <view class="field">
        <view class="field-label">生日</view>
        <picker mode="date" :value="form.birthday" @change="onBirthday">
          <view class="picker">{{ form.birthday || '请选择' }}</view>
        </picker>
      </view>
      <view class="field">
        <view class="field-label">所在城市</view>
        <picker mode="selector" :range="cityOptions" range-key="label" :value="cityIndex" @change="onCity">
          <view class="picker">{{ cityLabel }}</view>
        </picker>
      </view>
      <view class="field">
        <view class="field-label">邮箱</view>
        <input v-model="form.email" class="input" maxlength="60" placeholder="用于接收通知" />
      </view>
      <view class="field">
        <view class="field-label">求职状态</view>
        <picker mode="selector" :range="jobStatusOptions" range-key="label" :value="jobStatusIndex" @change="onJobStatus">
          <view class="picker">{{ jobStatusLabel }}</view>
        </picker>
      </view>
    </view>

    <view class="tip">性别、生日、城市与求职状态首次编辑将按当前选择保存。</view>
    <button class="btn save" :class="{ 'btn-disabled': saving }" @tap="save">
      {{ saving ? '保存中…' : '保存资料' }}
    </button>

    <view class="card password-card">
      <view class="subtitle">修改密码</view>
      <view class="field">
        <input v-model="password.old" class="input" password placeholder="当前密码（微信注册可留空）" />
      </view>
      <view class="field">
        <input v-model="password.next" class="input" password placeholder="新密码（至少 8 位）" />
      </view>
      <view class="field">
        <input v-model="password.confirm" class="input" password placeholder="确认新密码" />
      </view>
      <button class="btn btn-line" @tap="changePassword">更新密码</button>
      <view class="tiny muted pwd-tip">修改密码后需要重新登录</view>
    </view>
  </view>
</template>

<script>
import { changePassword, listRegions, updateProfile } from '@/api'
import { logout } from '@/auth/session'
import { useSessionStore } from '@/store/session'
import { requireLogin } from '@/utils/navigation'
import { genderText, jobStatusText } from '@/utils/format'
import { errorMessage, success, toast } from '@/utils/toast'

const GENDER_OPTIONS = [
  { value: 'male', label: '男' },
  { value: 'female', label: '女' },
  { value: 'undisclosed', label: '保密' }
]

const JOB_STATUS_OPTIONS = ['looking', 'open', 'not_looking'].map((value) => ({
  value,
  label: jobStatusText(value)
}))

export default {
  data() {
    return {
      form: {
        nickname: '',
        avatar_url: '',
        gender: 'undisclosed',
        birthday: '',
        city: null,
        email: '',
        job_status: 'looking'
      },
      password: { old: '', next: '', confirm: '' },
      cities: [],
      saving: false,
      genderOptions: GENDER_OPTIONS,
      jobStatusOptions: JOB_STATUS_OPTIONS
    }
  },
  computed: {
    genderIndex() {
      return Math.max(0, GENDER_OPTIONS.findIndex((item) => item.value === this.form.gender))
    },
    genderLabel() {
      return GENDER_OPTIONS[this.genderIndex].label
    },
    jobStatusIndex() {
      return Math.max(0, JOB_STATUS_OPTIONS.findIndex((item) => item.value === this.form.job_status))
    },
    jobStatusLabel() {
      return JOB_STATUS_OPTIONS[this.jobStatusIndex].label
    },
    cityOptions() {
      return [{ code: '', label: '不设置' }].concat(
        this.cities.map((city) => ({ code: city.code, label: city.name }))
      )
    },
    cityIndex() {
      const code = (this.form.city && this.form.city.code) || ''
      const index = this.cityOptions.findIndex((item) => item.code === code)
      return index < 0 ? 0 : index
    },
    cityLabel() {
      return this.cityOptions[this.cityIndex].label
    }
  },
  onLoad() {
    if (!requireLogin()) return
    const user = useSessionStore().user || {}
    this.form.nickname = user.nickname || ''
    this.form.avatar_url = user.avatar_url || ''
    this.loadCities()
  },
  methods: {
    genderText,
    async loadCities() {
      try {
        const result = await listRegions({ level: 'city' })
        this.cities = result.list || []
      } catch (error) {
        // 城市列表失败不阻断保存。
      }
    },
    onGender(event) {
      this.form.gender = GENDER_OPTIONS[Number(event.detail.value)].value
    },
    onJobStatus(event) {
      this.form.job_status = JOB_STATUS_OPTIONS[Number(event.detail.value)].value
    },
    onBirthday(event) {
      this.form.birthday = event.detail.value
    },
    onCity(event) {
      const option = this.cityOptions[Number(event.detail.value)]
      this.form.city = option.code ? { code: option.code, name: option.label } : null
    },
    async save() {
      if (this.saving) return
      if (!this.form.nickname.trim()) {
        toast('请填写昵称')
        return
      }
      this.saving = true
      try {
        const profile = await updateProfile({
          nickname: this.form.nickname.trim(),
          avatar_url: this.form.avatar_url || null,
          gender: this.form.gender,
          birthday: this.form.birthday || null,
          city: this.form.city,
          email: this.form.email || null,
          job_status: this.form.job_status
        })
        useSessionStore().setUser({
          ...(useSessionStore().user || {}),
          nickname: profile.nickname,
          avatar_url: profile.avatar_url
        })
        success('资料已保存')
        setTimeout(() => uni.navigateBack(), 500)
      } catch (error) {
        toast(errorMessage(error, '保存失败'))
      } finally {
        this.saving = false
      }
    },
    async changePassword() {
      if (this.password.next.length < 8) return toast('新密码至少 8 位')
      if (this.password.next !== this.password.confirm) return toast('两次密码输入不一致')
      try {
        await changePassword({ old_password: this.password.old, new_password: this.password.next })
        await logout()
        success('密码已更新，请重新登录')
        setTimeout(() => {
          uni.reLaunch({ url: '/pages/sub/auth/login' })
        }, 600)
      } catch (error) {
        toast(errorMessage(error, '密码修改失败'))
      }
    }
  }
}
</script>

<style scoped>
.picker {
  height: 80rpx;
  line-height: 80rpx;
  padding: 0 24rpx;
  background: var(--bg);
  border-radius: 14rpx;
  font-size: 28rpx;
  color: var(--ink-deep);
}

.tip {
  padding: 20rpx 8rpx 0;
  font-size: 22rpx;
  color: var(--muted);
  line-height: 1.6;
}

.save {
  margin-top: 28rpx;
}

.password-card {
  margin-top: 32rpx;
}

.pwd-tip {
  margin-top: 16rpx;
  text-align: center;
}
</style>
