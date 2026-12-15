<template>
  <view class="page-plain detail">
    <view v-if="loading" class="spinner">加载职位详情…</view>

    <template v-if="detail">
      <view class="hero-card">
        <view class="row-between">
          <text class="job-title">{{ job.title }}</text>
          <text class="salary">{{ salaryText(job.salary) }}</text>
        </view>
        <view class="tags">
          <text v-if="job.city" class="tag">{{ job.city.name }}</text>
          <text v-if="job.experience_level" class="tag">{{ experienceText(job.experience_level) }}</text>
          <text v-if="job.education_level" class="tag">{{ educationText(job.education_level) }}</text>
          <text v-if="job.employment_type" class="tag">{{ employmentText(job.employment_type) }}</text>
        </view>
        <view class="meta-row">
          <text class="tiny muted">
            {{ job.published_at ? `${relativeTime(job.published_at)}发布` : '近期发布' }}
          </text>
          <text v-if="job.view_count !== undefined" class="tiny muted">{{ job.view_count }} 次浏览</text>
          <text v-if="job.application_count" class="tiny muted">{{ job.application_count }} 人投递</text>
        </view>
      </view>

      <view class="card company-card" @tap="openCompany">
        <image v-if="company.logo_url" :src="company.logo_url" class="company-logo" mode="aspectFill" />
        <view v-else class="company-logo company-logo-text">{{ companyInitial }}</view>
        <view class="grow">
          <view class="row">
            <text class="company-name ellipsis">{{ company.name }}</text>
            <text v-if="company.verified" class="verified">已认证</text>
          </view>
          <view class="tags company-tags">
            <text v-if="company.industry" class="tag">{{ company.industry.name }}</text>
            <text v-if="company.scale" class="tag">{{ companyScaleText(company.scale) }}</text>
            <text v-if="company.city" class="tag">{{ company.city.name }}</text>
          </view>
        </view>
        <text class="nav-arrow">›</text>
      </view>

      <view v-if="benefitTags.length" class="card">
        <text class="subtitle">职位福利</text>
        <view class="tags benefit-tags">
          <text v-for="tag in benefitTags" :key="tag" class="tag tag-accent">{{ tag }}</text>
        </view>
      </view>

      <view class="card">
        <text class="subtitle">职位描述</text>
        <rich-text class="rich-text block" :nodes="descriptionHtml" />
      </view>

      <view class="card">
        <text class="subtitle">任职要求</text>
        <rich-text class="rich-text block" :nodes="requirementHtml" />
      </view>

      <view class="card address-card">
        <text class="subtitle">工作地址</text>
        <text class="soft address">{{ address }}</text>
      </view>

      <view class="bottom-space" />

      <view class="fixed-bottom action-bar">
        <view class="icon-action" @tap="toggleFavorite">
          <text class="icon-star" :class="{ active: isFavorite }">{{ isFavorite ? '★' : '☆' }}</text>
          <text class="tiny muted">收藏</text>
        </view>
        <button class="btn btn-ghost chat-btn" @tap="openChat">聊一聊</button>
        <button class="btn apply-btn" :class="{ 'btn-disabled': appliedStatus }" @tap="apply">
          {{ appliedStatus ? applicationStatusText(appliedStatus) : '立即投递' }}
        </button>
      </view>
    </template>

    <EmptyState v-if="!loading && !detail" text="职位不存在或已下线" action-text="返回职位列表" @action="back" />
  </view>
</template>

<script>
import {
  addFavorite,
  createApplication,
  getJobPost,
  listResumes,
  openConversation,
  recordBrowseHistory,
  removeFavorite
} from '@/api'
import { isLoggedIn } from '@/auth/session'
import EmptyState from '@/components/EmptyState.vue'
import {
  applicationStatusText,
  companyScaleText,
  educationText,
  employmentText,
  experienceText,
  relativeTime,
  salaryText
} from '@/utils/format'
import { actionSheet, confirm, errorMessage, success, toast } from '@/utils/toast'
import { requireLogin } from '@/utils/navigation'

function toHtml(text) {
  const value = String(text || '')
  if (!value) return '<p>暂无内容</p>'
  if (/<[a-z][\s\S]*>/i.test(value)) return value
  return value
    .split(/\n+/)
    .filter(Boolean)
    .map((line) => `<p>${line}</p>`)
    .join('')
}

function requestId() {
  return `mp-${Date.now().toString(36)}-${Math.random().toString(36).slice(2, 10)}`
}

export default {
  components: { EmptyState },
  data() {
    return {
      id: 0,
      loading: true,
      detail: null,
      isFavorite: false,
      appliedStatus: ''
    }
  },
  computed: {
    job() {
      return (this.detail && this.detail.job) || {}
    },
    company() {
      return (this.detail && this.detail.company) || {}
    },
    companyInitial() {
      return String(this.company.name || '企').slice(0, 1)
    },
    benefitTags() {
      return (this.detail && this.detail.benefit_tags) || []
    },
    descriptionHtml() {
      return toHtml(this.detail && this.detail.description)
    },
    requirementHtml() {
      return toHtml(this.detail && this.detail.requirement)
    },
    address() {
      const job = this.job
      if (job.address) return job.address
      return (job.city && job.city.name) || '详见企业信息'
    }
  },
  onLoad(options) {
    this.id = Number(options.id)
    if (!this.id) {
      this.loading = false
      return
    }
    this.load()
  },
  onShareAppMessage() {
    return {
      title: this.job.title || '职位推荐',
      path: `/pages/sub/jobs/detail?id=${this.id}`
    }
  },
  methods: {
    salaryText,
    experienceText,
    educationText,
    employmentText,
    companyScaleText,
    relativeTime,
    applicationStatusText,
    async load() {
      this.loading = true
      try {
        const detail = await getJobPost(this.id)
        this.detail = detail
        this.isFavorite = Boolean(detail.is_favorite)
        this.appliedStatus = detail.application_status || ''
        // 浏览记录是旁路埋点：未登录不报，失败静默，不影响详情展示。
        if (isLoggedIn()) recordBrowseHistory(this.id).catch(() => {})
      } catch (error) {
        toast(errorMessage(error, '职位加载失败'))
      } finally {
        this.loading = false
      }
    },
    async toggleFavorite() {
      if (!requireLogin()) return
      const next = !this.isFavorite
      this.isFavorite = next
      try {
        if (next) await addFavorite(this.id)
        else await removeFavorite(this.id)
        success(next ? '已收藏' : '已取消收藏')
      } catch (error) {
        this.isFavorite = !next
        toast(errorMessage(error, '操作失败'))
      }
    },
    async openChat() {
      if (!requireLogin()) return
      if (!this.company.id) return
      try {
        const conversation = await openConversation({
          company_id: this.company.id,
          job_id: this.id
        })
        uni.navigateTo({
          url: `/pages/sub/messages/chat?id=${conversation.id}&name=${encodeURIComponent(
            this.company.name || '企业'
          )}`
        })
      } catch (error) {
        toast(errorMessage(error, '发起沟通失败'))
      }
    },
    async apply() {
      if (this.appliedStatus) {
        toast(`当前状态：${applicationStatusText(this.appliedStatus)}`)
        return
      }
      if (!requireLogin()) return
      try {
        const result = await listResumes({ page: 1, page_size: 20 })
        const resumes = result.list || []
        if (!resumes.length) {
          const ok = await confirm('投递前需要先创建一份简历，是否现在创建？')
          if (ok) uni.navigateTo({ url: '/pages/sub/resumes/edit' })
          return
        }
        let resume = resumes.find((item) => item.is_default) || resumes[0]
        if (resumes.length > 1) {
          const index = await actionSheet(resumes.map((item) => item.title || `简历 ${item.id}`))
          if (index < 0) return
          resume = resumes[index]
        }
        uni.showLoading({ title: '投递中', mask: true })
        const application = await createApplication(
          { job_id: this.id, resume_id: resume.id },
          { 'Idempotency-Key': requestId() }
        )
        uni.hideLoading()
        this.appliedStatus = (application && application.status) || 'submitted'
        success('投递成功')
        setTimeout(() => {
          uni.navigateTo({ url: `/pages/sub/applications/detail?id=${application.id}` })
        }, 600)
      } catch (error) {
        uni.hideLoading()
        toast(errorMessage(error, '投递失败'))
      }
    },
    openCompany() {
      if (!this.company.id) return
      uni.navigateTo({ url: `/pages/sub/companies/detail?id=${this.company.id}` })
    },
    back() {
      uni.navigateBack()
    }
  }
}
</script>

<style scoped>
.detail {
  padding: 24rpx 24rpx 0;
  min-height: 100vh;
}

.hero-card {
  background: var(--card);
  border-radius: 24rpx;
  padding: 32rpx;
  box-shadow: 0 6rpx 24rpx rgba(15, 23, 42, 0.04);
}

.job-title {
  flex: 1;
  font-size: 40rpx;
  font-weight: 700;
  margin-right: 20rpx;
}

.tags {
  margin-top: 20rpx;
}

.meta-row {
  display: flex;
  gap: 24rpx;
  margin-top: 22rpx;
}

.company-card {
  display: flex;
  align-items: center;
  margin-top: 20rpx;
}

.company-logo {
  width: 96rpx;
  height: 96rpx;
  border-radius: 20rpx;
  margin-right: 24rpx;
  flex-shrink: 0;
}

.company-logo-text {
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--primary-soft);
  color: var(--primary);
  font-size: 38rpx;
  font-weight: 600;
}

.company-name {
  font-size: 30rpx;
  font-weight: 600;
  max-width: 70%;
}

.verified {
  margin-left: 10rpx;
  padding: 2rpx 10rpx;
  border-radius: 6rpx;
  background: var(--primary-soft);
  color: var(--primary);
  font-size: 20rpx;
}

.company-tags {
  margin-top: 14rpx;
}

.benefit-tags {
  margin-top: 20rpx;
}

.block {
  display: block;
  margin-top: 20rpx;
}

.address-card {
  margin-top: 20rpx;
}

.address {
  display: block;
  margin-top: 14rpx;
  font-size: 26rpx;
  line-height: 1.6;
}

.bottom-space {
  height: 160rpx;
}

.action-bar {
  display: flex;
  align-items: center;
  gap: 20rpx;
}

.icon-action {
  width: 88rpx;
  display: flex;
  flex-direction: column;
  align-items: center;
  flex-shrink: 0;
}

.icon-star {
  font-size: 40rpx;
  color: var(--muted);
  line-height: 1;
}

.icon-star.active {
  color: var(--star);
}

.chat-btn {
  flex: 0 0 220rpx;
}

.apply-btn {
  flex: 1;
}
</style>
