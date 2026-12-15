<template>
  <view class="page-plain">
    <template v-if="!loggedIn">
      <AuthGate title="登录后管理简历" text="一份好简历，是求职的第一步" @login="login" />
    </template>

    <template v-else>
      <view class="head">
        <view>
          <view class="title">我的简历</view>
          <view class="muted small head-sub">公开简历可被企业搜索到</view>
        </view>
        <view class="create-btn" @tap="create">+ 新建</view>
      </view>

      <view class="list">
        <view v-for="resume in list" :key="resume.id" class="resume-card" @tap="edit(resume)">
          <view class="row-between">
            <view class="row">
              <text class="resume-title">{{ resume.title }}</text>
              <text v-if="resume.is_default" class="tag tag-primary default-tag">默认</text>
            </view>
            <text class="status" :class="`status-${resume.status === 'blocked' ? 'danger' : 'success'}`">
              {{ resumeStatusText(resume.status) }}
            </text>
          </view>

          <view class="summary-row">
            <text class="soft">{{ resume.name || '未填写姓名' }}</text>
            <text class="soft">{{ genderText(resume.gender) }}</text>
            <text v-if="resume.age" class="soft">{{ resume.age }}岁</text>
            <text class="soft">{{ educationText(resume.education_level) }}</text>
            <text v-if="resume.work_years !== undefined && resume.work_years !== null" class="soft">
              {{ resume.work_years }}年经验
            </text>
          </view>

          <view class="tags expect-row">
            <text v-if="resume.current_city" class="tag">{{ resume.current_city.name }}</text>
            <text v-if="resume.expect && resume.expect.salary_min_cent" class="tag tag-accent">
              {{ expectSalary(resume.expect) }}
            </text>
            <text class="tag" :class="resume.is_public ? 'tag-primary' : ''">
              {{ resume.is_public ? '公开' : '仅投递可见' }}
            </text>
          </view>

          <view class="card-footer">
            <text class="tiny muted">{{ resume.updated_at ? `更新于 ${relativeTime(resume.updated_at)}` : '' }}</text>
            <view class="row actions">
              <text class="action" @tap.stop="togglePublic(resume)">
                {{ resume.is_public ? '设为私密' : '设为公开' }}
              </text>
              <text v-if="!resume.is_default" class="action" @tap.stop="makeDefault(resume)">设为默认</text>
              <text class="action danger" @tap.stop="remove(resume)">删除</text>
            </view>
          </view>
        </view>

        <EmptyState
          v-if="!loading && !list.length"
          text="还没有简历，创建一份开始投递"
          action-text="创建简历"
          @action="create"
        />
        <view v-if="loading && !list.length" class="spinner">加载中…</view>
      </view>

      <view class="fab" @tap="create">+</view>
    </template>
  </view>
</template>

<script>
import { deleteResume, listResumes, setDefaultResume, updateResumeVisibility } from '@/api'
import AuthGate from '@/components/AuthGate.vue'
import EmptyState from '@/components/EmptyState.vue'
import { useSessionStore } from '@/store/session'
import {
  educationText,
  formatSalaryUnit,
  genderText,
  relativeTime,
  resumeStatusText
} from '@/utils/format'
import { goLogin } from '@/utils/navigation'
import { confirm, errorMessage, success, toast } from '@/utils/toast'

export default {
  components: { AuthGate, EmptyState },
  data() {
    return {
      list: [],
      loading: false
    }
  },
  computed: {
    loggedIn() {
      return useSessionStore().isLoggedIn
    }
  },
  onShow() {
    if (this.loggedIn) this.load()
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
    resumeStatusText,
    educationText,
    genderText,
    login() {
      goLogin('/pages/resumes/index')
    },
    expectSalary(expect) {
      if (!expect || !expect.salary_min_cent) return ''
      const min = formatSalaryUnit(expect.salary_min_cent)
      const max = expect.salary_max_cent ? formatSalaryUnit(expect.salary_max_cent) : ''
      return max ? `${min}-${max}` : `${min}以上`
    },
    async load() {
      this.loading = true
      try {
        const result = await listResumes({ page: 1, page_size: 50 })
        this.list = result.list || []
      } catch (error) {
        toast(errorMessage(error, '简历加载失败'))
      } finally {
        this.loading = false
      }
    },
    create() {
      uni.navigateTo({ url: '/pages/sub/resumes/edit' })
    },
    edit(resume) {
      uni.navigateTo({ url: `/pages/sub/resumes/edit?id=${resume.id}` })
    },
    async makeDefault(resume) {
      try {
        await setDefaultResume(resume.id)
        this.list.forEach((item) => {
          item.is_default = item.id === resume.id
        })
        success('已设为默认简历')
      } catch (error) {
        toast(errorMessage(error, '操作失败'))
      }
    },
    async togglePublic(resume) {
      try {
        const next = !resume.is_public
        await updateResumeVisibility(resume.id, next)
        resume.is_public = next
        success(next ? '已设为公开' : '已设为私密')
      } catch (error) {
        toast(errorMessage(error, '操作失败'))
      }
    },
    async remove(resume) {
      const ok = await confirm(`确定删除「${resume.title}」吗？删除后不可恢复。`, '删除简历')
      if (!ok) return
      try {
        await deleteResume(resume.id)
        this.list = this.list.filter((item) => item.id !== resume.id)
        success('已删除')
      } catch (error) {
        toast(errorMessage(error, '删除失败'))
      }
    }
  }
}
</script>

<style scoped>
.head {
  display: flex;
  align-items: center;
  justify-content: space-between;
  padding: 32rpx 28rpx 20rpx;
}

.head .title {
  font-size: 40rpx;
  font-weight: 700;
}

.head-sub {
  margin-top: 8rpx;
}

.create-btn {
  height: 64rpx;
  padding: 0 26rpx;
  border-radius: 32rpx;
  background: var(--primary-soft);
  color: var(--primary);
  font-size: 26rpx;
  display: flex;
  align-items: center;
}

.list {
  padding: 8rpx 24rpx 160rpx;
}

.resume-card {
  background: var(--card);
  border-radius: 24rpx;
  padding: 28rpx;
  margin-bottom: 20rpx;
}

.resume-title {
  font-size: 32rpx;
  font-weight: 600;
  margin-right: 12rpx;
}

.default-tag {
  font-size: 20rpx;
}

.summary-row {
  display: flex;
  flex-wrap: wrap;
  gap: 20rpx;
  margin-top: 20rpx;
  font-size: 26rpx;
}

.expect-row {
  margin-top: 18rpx;
}

.card-footer {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-top: 24rpx;
  padding-top: 20rpx;
  border-top: 2rpx solid var(--line-soft);
}

.actions {
  gap: 24rpx;
}

.action {
  font-size: 24rpx;
  color: var(--primary);
}

.action.danger {
  color: var(--danger);
}
</style>
