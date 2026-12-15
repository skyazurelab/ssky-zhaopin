<template>
  <view class="page resume-edit">
    <view class="card">
      <view class="block-title">基本信息</view>
      <view class="field">
        <view class="field-label">简历名称 *</view>
        <input v-model="form.title" class="input" maxlength="40" placeholder="如：Java 开发工程师简历" />
      </view>
      <view class="field">
        <view class="field-label">姓名 *</view>
        <input v-model="form.name" class="input" maxlength="30" placeholder="请输入真实姓名" />
      </view>
      <view class="field">
        <view class="field-label">性别</view>
        <picker mode="selector" :range="genderOptions" range-key="label" :value="genderIndex" @change="onGender">
          <view class="picker">{{ genderLabel }}</view>
        </picker>
      </view>
      <view class="field">
        <view class="field-label">出生年份</view>
        <input v-model="birthYear" class="input" type="number" maxlength="4" placeholder="如：1998" />
      </view>
      <view class="field">
        <view class="field-label">手机号</view>
        <input v-model="form.mobile" class="input" type="number" maxlength="11" placeholder="用于企业联系" />
      </view>
      <view class="field">
        <view class="field-label">邮箱</view>
        <input v-model="form.email" class="input" maxlength="60" placeholder="用于接收面试通知" />
      </view>
      <view class="field">
        <view class="field-label">所在城市</view>
        <picker mode="selector" :range="cityOptions" range-key="label" :value="cityIndex" @change="onCity">
          <view class="picker">{{ cityLabel }}</view>
        </picker>
      </view>
      <view class="field">
        <view class="field-label">工作年限</view>
        <input v-model="workYears" class="input" type="number" placeholder="0 表示应届/无经验" />
      </view>
      <view class="field">
        <view class="field-label">最高学历</view>
        <picker mode="selector" :range="educationOptions" range-key="label" :value="educationIndex" @change="onEducation">
          <view class="picker">{{ educationLabel }}</view>
        </picker>
      </view>
      <view class="field">
        <view class="field-label">求职状态</view>
        <picker mode="selector" :range="jobStatusOptions" range-key="label" :value="jobStatusIndex" @change="onJobStatus">
          <view class="picker">{{ jobStatusLabel }}</view>
        </picker>
      </view>
      <view class="field">
        <view class="field-label">自我介绍</view>
        <textarea v-model="form.self_intro" class="textarea" maxlength="800" placeholder="用 3-5 句话介绍你的优势" />
      </view>
      <view class="field switch-field">
        <view>
          <view class="switch-title">公开简历</view>
          <view class="tiny muted">公开后可被企业搜索到</view>
        </view>
        <switch :checked="form.is_public" color="#2563eb" @change="onPublicChange" />
      </view>
    </view>

    <view class="card">
      <view class="block-title">求职意向</view>
      <view class="field">
        <view class="field-label">期望职位</view>
        <picker mode="selector" :range="categoryOptions" range-key="label" :value="categoryIndex" @change="onCategory">
          <view class="picker">{{ categoryLabel }}</view>
        </picker>
      </view>
      <view class="field">
        <view class="field-label">期望城市</view>
        <picker mode="selector" :range="cityOptions" range-key="label" :value="expectCityIndex" @change="onExpectCity">
          <view class="picker">{{ expectCityLabel }}</view>
        </picker>
      </view>
      <view class="field">
        <view class="field-label">期望月薪（元）</view>
        <view class="row salary-row">
          <input v-model="salaryMin" class="input grow" type="number" placeholder="最低" />
          <text class="salary-sep">—</text>
          <input v-model="salaryMax" class="input grow" type="number" placeholder="最高" />
        </view>
      </view>
    </view>

    <view class="card">
      <view class="row-between block-head">
        <text class="block-title no-margin">教育经历</text>
        <text class="add-link" @tap="addEducation">+ 添加</text>
      </view>
      <view v-for="(item, index) in form.educations" :key="`edu-${index}`" class="sub-card">
        <view class="row-between">
          <text class="sub-title">教育经历 {{ index + 1 }}</text>
          <text class="remove" @tap="removeEducation(index)">删除</text>
        </view>
        <input v-model="item.school" class="input sub-input" placeholder="学校名称" />
        <input v-model="item.major" class="input sub-input" placeholder="专业" />
        <picker mode="selector" :range="educationOptions" range-key="label" :value="degreeIndex(item)" @change="onDegree(index, $event)">
          <view class="picker sub-input">{{ degreeLabel(item) }}</view>
        </picker>
        <view class="row date-row">
          <picker mode="date" fields="month" :value="item.start_on" @change="setDate(item, 'start_on', $event)">
            <view class="picker grow">{{ item.start_on || '入学时间' }}</view>
          </picker>
          <text class="salary-sep">—</text>
          <picker mode="date" fields="month" :value="item.end_on" @change="setDate(item, 'end_on', $event)">
            <view class="picker grow">{{ item.end_on || '毕业时间' }}</view>
          </picker>
        </view>
      </view>
      <view v-if="!form.educations.length" class="hint">暂无教育经历</view>
    </view>

    <view class="card">
      <view class="row-between block-head">
        <text class="block-title no-margin">工作经历</text>
        <text class="add-link" @tap="addWork">+ 添加</text>
      </view>
      <view v-for="(item, index) in form.works" :key="`work-${index}`" class="sub-card">
        <view class="row-between">
          <text class="sub-title">工作经历 {{ index + 1 }}</text>
          <text class="remove" @tap="removeWork(index)">删除</text>
        </view>
        <input v-model="item.company_name" class="input sub-input" placeholder="公司名称" />
        <input v-model="item.position" class="input sub-input" placeholder="职位名称" />
        <view class="row date-row">
          <picker mode="date" fields="month" :value="item.start_on" @change="setDate(item, 'start_on', $event)">
            <view class="picker grow">{{ item.start_on || '开始时间' }}</view>
          </picker>
          <text class="salary-sep">—</text>
          <picker mode="date" fields="month" :value="item.end_on" :disabled="item.is_current" @change="setDate(item, 'end_on', $event)">
            <view class="picker grow">{{ item.is_current ? '至今' : item.end_on || '结束时间' }}</view>
          </picker>
        </view>
        <view class="row switch-inline">
          <text class="small soft">目前在职</text>
          <switch :checked="item.is_current" color="#2563eb" @change="onCurrentWork(index, $event)" />
        </view>
        <textarea v-model="item.description" class="textarea sub-input" maxlength="600" placeholder="工作内容与业绩" />
      </view>
      <view v-if="!form.works.length" class="hint">暂无工作经历</view>
    </view>

    <view class="card">
      <view class="row-between block-head">
        <text class="block-title no-margin">项目经历</text>
        <text class="add-link" @tap="addProject">+ 添加</text>
      </view>
      <view v-for="(item, index) in form.projects" :key="`proj-${index}`" class="sub-card">
        <view class="row-between">
          <text class="sub-title">项目经历 {{ index + 1 }}</text>
          <text class="remove" @tap="removeProject(index)">删除</text>
        </view>
        <input v-model="item.name" class="input sub-input" placeholder="项目名称" />
        <input v-model="item.role" class="input sub-input" placeholder="担任角色" />
        <textarea v-model="item.description" class="textarea sub-input" maxlength="600" placeholder="项目描述与成果" />
      </view>
      <view v-if="!form.projects.length" class="hint">暂无项目经历</view>
    </view>

    <view class="save-bar">
      <button class="btn" :class="{ 'btn-disabled': saving }" @tap="save">
        {{ saving ? '保存中…' : isEdit ? '保存修改' : '创建简历' }}
      </button>
    </view>
  </view>
</template>

<script>
import {
  createResume,
  getResume,
  listJobCategories,
  listRegions,
  replaceResume
} from '@/api'
import {
  educationText,
  genderText,
  inputToSalaryCent,
  jobStatusText,
  salaryCentToInput
} from '@/utils/format'
import { requireLogin } from '@/utils/navigation'
import { errorMessage, success, toast } from '@/utils/toast'

const GENDER_OPTIONS = [
  { value: 'male', label: '男' },
  { value: 'female', label: '女' },
  { value: 'undisclosed', label: '保密' }
]

const EDUCATION_OPTIONS = ['none', 'high_school', 'associate', 'bachelor', 'master', 'doctor'].map((value) => ({
  value,
  label: educationText(value)
}))

const JOB_STATUS_OPTIONS = ['looking', 'open', 'not_looking'].map((value) => ({
  value,
  label: jobStatusText(value)
}))

function emptyForm() {
  return {
    title: '',
    name: '',
    gender: 'undisclosed',
    mobile: '',
    email: '',
    current_city_code: '',
    work_years: 0,
    education_level: 'bachelor',
    job_status: 'looking',
    self_intro: '',
    is_public: true,
    expect: {
      category_id: undefined,
      city_code: '',
      salary_min_cent: undefined,
      salary_max_cent: undefined
    },
    educations: [],
    works: [],
    projects: []
  }
}

export default {
  data() {
    return {
      id: 0,
      form: emptyForm(),
      birthYear: '',
      workYears: '0',
      salaryMin: '',
      salaryMax: '',
      cities: [],
      categories: [],
      saving: false,
      genderOptions: GENDER_OPTIONS,
      educationOptions: EDUCATION_OPTIONS,
      jobStatusOptions: JOB_STATUS_OPTIONS
    }
  },
  computed: {
    isEdit() {
      return Boolean(this.id)
    },
    genderIndex() {
      return Math.max(0, GENDER_OPTIONS.findIndex((item) => item.value === this.form.gender))
    },
    genderLabel() {
      return GENDER_OPTIONS[this.genderIndex].label
    },
    educationIndex() {
      return Math.max(0, EDUCATION_OPTIONS.findIndex((item) => item.value === this.form.education_level))
    },
    educationLabel() {
      return EDUCATION_OPTIONS[this.educationIndex].label
    },
    jobStatusIndex() {
      return Math.max(0, JOB_STATUS_OPTIONS.findIndex((item) => item.value === this.form.job_status))
    },
    jobStatusLabel() {
      return JOB_STATUS_OPTIONS[this.jobStatusIndex].label
    },
    cityOptions() {
      return [{ code: '', label: '不限制' }].concat(
        this.cities.map((city) => ({ code: city.code, label: city.name }))
      )
    },
    cityIndex() {
      const index = this.cityOptions.findIndex((item) => item.code === this.form.current_city_code)
      return index < 0 ? 0 : index
    },
    cityLabel() {
      return this.cityOptions[this.cityIndex].label
    },
    expectCityIndex() {
      const index = this.cityOptions.findIndex(
        (item) => item.code === ((this.form.expect && this.form.expect.city_code) || '')
      )
      return index < 0 ? 0 : index
    },
    expectCityLabel() {
      return this.cityOptions[this.expectCityIndex].label
    },
    categoryOptions() {
      return [{ id: '', label: '不限制' }].concat(
        this.categories.map((item) => ({ id: item.id, label: item.label }))
      )
    },
    categoryIndex() {
      const id = this.form.expect && this.form.expect.category_id
      const index = this.categoryOptions.findIndex((item) => item.id === id)
      return index < 0 ? 0 : index
    },
    categoryLabel() {
      return this.categoryOptions[this.categoryIndex].label
    }
  },
  onLoad(options) {
    if (!requireLogin()) return
    this.id = Number(options.id) || 0
    this.loadOptions()
    if (this.id) this.load()
  },
  methods: {
    async loadOptions() {
      try {
        const [cities, categories] = await Promise.all([
          listRegions({ level: 'city' }),
          listJobCategories()
        ])
        this.cities = cities.list || []
        this.categories = this.flattenCategories(categories.list || [])
      } catch (error) {
        // 选项加载失败不阻断简历编辑。
      }
    },
    flattenCategories(nodes, depth = 0, result = []) {
      nodes.forEach((node) => {
        result.push({ id: node.id, label: `${'　'.repeat(depth)}${node.name}` })
        if (node.children && node.children.length) {
          this.flattenCategories(node.children, depth + 1, result)
        }
      })
      return result
    },
    async load() {
      try {
        const resume = await getResume(this.id)
        this.form = {
          ...emptyForm(),
          ...resume,
          expect: resume.expect || emptyForm().expect,
          educations: resume.educations || [],
          works: resume.works || [],
          projects: resume.projects || []
        }
        this.birthYear = resume.birth_year ? String(resume.birth_year) : ''
        this.workYears = resume.work_years !== undefined && resume.work_years !== null ? String(resume.work_years) : '0'
        this.form.current_city_code = (resume.current_city && resume.current_city.code) || ''
        this.salaryMin = salaryCentToInput(resume.expect && resume.expect.salary_min_cent)
        this.salaryMax = salaryCentToInput(resume.expect && resume.expect.salary_max_cent)
      } catch (error) {
        toast(errorMessage(error, '简历加载失败'))
      }
    },
    onGender(event) {
      this.form.gender = GENDER_OPTIONS[Number(event.detail.value)].value
    },
    onEducation(event) {
      this.form.education_level = EDUCATION_OPTIONS[Number(event.detail.value)].value
    },
    onJobStatus(event) {
      this.form.job_status = JOB_STATUS_OPTIONS[Number(event.detail.value)].value
    },
    onCity(event) {
      this.form.current_city_code = this.cityOptions[Number(event.detail.value)].code
    },
    onExpectCity(event) {
      this.form.expect.city_code = this.cityOptions[Number(event.detail.value)].code
    },
    onCategory(event) {
      const option = this.categoryOptions[Number(event.detail.value)]
      this.form.expect.category_id = option.id || undefined
    },
    onPublicChange(event) {
      this.form.is_public = Boolean(event.detail.value)
    },
    degreeIndex(item) {
      const index = EDUCATION_OPTIONS.findIndex((option) => option.value === item.degree)
      return index < 0 ? 3 : index
    },
    degreeLabel(item) {
      return EDUCATION_OPTIONS[this.degreeIndex(item)].label
    },
    onDegree(index, event) {
      this.form.educations[index].degree = EDUCATION_OPTIONS[Number(event.detail.value)].value
    },
    setDate(item, key, event) {
      item[key] = event.detail.value
    },
    onCurrentWork(index, event) {
      const value = Boolean(event.detail.value)
      this.form.works[index].is_current = value
      if (value) this.form.works[index].end_on = null
    },
    addEducation() {
      this.form.educations.push({ school: '', major: '', degree: 'bachelor', start_on: '', end_on: '' })
    },
    removeEducation(index) {
      this.form.educations.splice(index, 1)
    },
    addWork() {
      this.form.works.push({
        company_name: '',
        position: '',
        start_on: '',
        end_on: '',
        is_current: false,
        description: ''
      })
    },
    removeWork(index) {
      this.form.works.splice(index, 1)
    },
    addProject() {
      this.form.projects.push({ name: '', role: '', description: '' })
    },
    removeProject(index) {
      this.form.projects.splice(index, 1)
    },
    buildPayload() {
      if (!this.form.title.trim()) throw new Error('请填写简历名称')
      if (!this.form.name.trim()) throw new Error('请填写姓名')
      const expect = this.form.expect || {}
      const clean = (rows, requiredKey) =>
        rows
          .filter((item) => String(item[requiredKey] || '').trim())
          .map((item) => {
            const copy = { ...item }
            Object.keys(copy).forEach((key) => {
              if (copy[key] === '' || copy[key] === undefined) copy[key] = null
            })
            return copy
          })
      return {
        title: this.form.title.trim(),
        name: this.form.name.trim(),
        gender: this.form.gender,
        birth_year: this.birthYear ? Number(this.birthYear) : undefined,
        mobile: this.form.mobile || undefined,
        email: this.form.email || undefined,
        current_city_code: this.form.current_city_code || undefined,
        work_years: Number(this.workYears) || 0,
        education_level: this.form.education_level,
        job_status: this.form.job_status,
        self_intro: this.form.self_intro || undefined,
        is_public: this.form.is_public,
        expect: {
          category_id: expect.category_id || undefined,
          city_code: expect.city_code || undefined,
          salary_min_cent: inputToSalaryCent(this.salaryMin),
          salary_max_cent: inputToSalaryCent(this.salaryMax),
          job_status: this.form.job_status
        },
        educations: clean(this.form.educations, 'school'),
        works: clean(this.form.works, 'company_name'),
        projects: clean(this.form.projects, 'name')
      }
    },
    async save() {
      if (this.saving) return
      let payload
      try {
        payload = this.buildPayload()
      } catch (error) {
        toast(error.message)
        return
      }
      this.saving = true
      try {
        if (this.id) await replaceResume(this.id, payload)
        else await createResume(payload)
        success(this.id ? '已保存' : '简历创建成功')
        setTimeout(() => uni.navigateBack(), 500)
      } catch (error) {
        toast(errorMessage(error, '保存失败'))
      } finally {
        this.saving = false
      }
    }
  }
}
</script>

<style scoped>
.resume-edit {
  padding-bottom: 40rpx;
}

.block-title {
  font-size: 30rpx;
  font-weight: 600;
  margin-bottom: 8rpx;
}

.no-margin {
  margin-bottom: 0;
}

.block-head {
  margin-bottom: 12rpx;
}

.picker {
  height: 80rpx;
  line-height: 80rpx;
  padding: 0 24rpx;
  background: var(--bg);
  border-radius: 14rpx;
  font-size: 28rpx;
  color: var(--ink-deep);
}

.switch-field {
  display: flex;
  align-items: center;
  justify-content: space-between;
}

.switch-title {
  font-size: 28rpx;
  color: var(--ink-deep);
}

.salary-row {
  gap: 16rpx;
}

.salary-sep {
  color: var(--muted);
}

.add-link {
  font-size: 24rpx;
  color: var(--primary);
}

.sub-card {
  background: var(--bg);
  border-radius: 16rpx;
  padding: 20rpx;
  margin-top: 18rpx;
}

.sub-title {
  font-size: 26rpx;
  color: var(--ink-deep);
  margin-bottom: 14rpx;
  display: block;
}

.sub-input {
  margin-top: 12rpx;
  background: var(--card);
}

.remove {
  font-size: 22rpx;
  color: var(--danger);
}

.date-row {
  gap: 12rpx;
  margin-top: 12rpx;
}

.switch-inline {
  justify-content: space-between;
  margin-top: 8rpx;
  padding: 0 4rpx;
}

.hint {
  padding: 24rpx 0 8rpx;
  text-align: center;
  font-size: 24rpx;
  color: var(--muted);
}

.save-bar {
  margin-top: 28rpx;
}
</style>
