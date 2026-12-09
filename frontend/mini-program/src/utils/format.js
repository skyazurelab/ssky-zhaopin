const EMPLOYMENT_TEXT = {
  full_time: '全职',
  part_time: '兼职',
  internship: '实习'
}

const EXPERIENCE_TEXT = {
  none: '经验不限',
  under_1: '1年以内',
  one_to_3: '1-3年',
  three_to_5: '3-5年',
  five_to_10: '5-10年',
  over_10: '10年以上'
}

const EDUCATION_TEXT = {
  none: '学历不限',
  high_school: '高中',
  associate: '大专',
  bachelor: '本科',
  master: '硕士',
  doctor: '博士'
}

const APPLICATION_STATUS_TEXT = {
  submitted: '已投递',
  viewed: '已查看',
  communicating: '沟通中',
  interviewing: '面试中',
  offered: '已录用',
  rejected: '不合适',
  withdrawn: '已撤回'
}

const INTERVIEW_STATUS_TEXT = {
  pending: '待确认',
  confirmed: '已确认',
  completed: '已完成',
  cancelled: '已取消',
  no_show: '未到场'
}

const INTERVIEW_TYPE_TEXT = {
  onsite: '现场面试',
  video: '视频面试',
  phone: '电话面试'
}

const GENDER_TEXT = {
  male: '男',
  female: '女',
  undisclosed: '保密'
}

const JOB_STATUS_TEXT = {
  looking: '正在找工作',
  open: '考虑机会',
  not_looking: '暂不考虑'
}

const RESUME_STATUS_TEXT = {
  active: '正常',
  blocked: '已屏蔽',
  draft: '草稿'
}

const COMPANY_SCALE_TEXT = {
  under_20: '20人以下',
  '20_99': '20-99人',
  '100_499': '100-499人',
  '500_999': '500-999人',
  '1000_9999': '1000-9999人',
  over_10000: '10000人以上'
}

const FINANCING_TEXT = {
  none: '未融资',
  angel: '天使轮',
  seed: '种子轮',
  series_a: 'A轮',
  series_b: 'B轮',
  series_c: 'C轮',
  ipo: '已上市'
}

const ARTICLE_CATEGORY_TEXT = {
  news: '资讯',
  guide: '求职指南',
  policy: '政策',
  notice: '公告'
}

const FEEDBACK_TYPE_TEXT = {
  bug: '功能异常',
  suggestion: '产品建议',
  complaint: '投诉',
  other: '其他'
}

const FEEDBACK_STATUS_TEXT = {
  pending: '待处理',
  processing: '处理中',
  replied: '已回复',
  closed: '已关闭'
}

const AGREEMENT_TEXT = {
  user_agreement: '用户协议',
  privacy_policy: '隐私政策',
  service_agreement: '服务协议',
  company_agreement: '企业服务协议'
}

export function pickText(map, value, fallback = '') {
  return map[value] || fallback
}

export function formatMoney(cent) {
  const value = Number(cent || 0) / 100
  return value.toFixed(2).replace(/\.00$/, '').replace(/(\.\d)0$/, '$1')
}

export function formatSalaryUnit(cent) {
  const yuan = Number(cent || 0) / 100
  if (yuan >= 10000) {
    const k = yuan / 1000
    return `${Number.isInteger(k) ? k : k.toFixed(1)}K`
  }
  return `${Math.round(yuan)}`
}

export function salaryText(salary, withMonths = true) {
  if (!salary || salary.negotiable || (!salary.min_cent && !salary.max_cent)) return '面议'
  const min = formatSalaryUnit(salary.min_cent)
  const max = formatSalaryUnit(salary.max_cent)
  let text = min === max ? `${min}/月` : `${min}-${max}/月`
  if (withMonths && salary.months && salary.months !== 12) text += `·${salary.months}薪`
  return text
}

export function employmentText(value) {
  return pickText(EMPLOYMENT_TEXT, value)
}

export function experienceText(value) {
  return pickText(EXPERIENCE_TEXT, value)
}

export function educationText(value) {
  return pickText(EDUCATION_TEXT, value)
}

export function applicationStatusText(value) {
  return pickText(APPLICATION_STATUS_TEXT, value)
}

export function interviewStatusText(value) {
  return pickText(INTERVIEW_STATUS_TEXT, value)
}

export function interviewTypeText(value) {
  return pickText(INTERVIEW_TYPE_TEXT, value)
}

export function genderText(value) {
  return pickText(GENDER_TEXT, value, '保密')
}

export function jobStatusText(value) {
  return pickText(JOB_STATUS_TEXT, value, '')
}

export function resumeStatusText(value) {
  return pickText(RESUME_STATUS_TEXT, value, '')
}

export function companyScaleText(value) {
  return pickText(COMPANY_SCALE_TEXT, value, '')
}

export function financingText(value) {
  return pickText(FINANCING_TEXT, value, '')
}

export function articleCategoryText(value) {
  return pickText(ARTICLE_CATEGORY_TEXT, value, '资讯')
}

export function feedbackTypeText(value) {
  return pickText(FEEDBACK_TYPE_TEXT, value, '其他')
}

export function feedbackStatusText(value) {
  return pickText(FEEDBACK_STATUS_TEXT, value, '')
}

export function agreementText(value) {
  return pickText(AGREEMENT_TEXT, value, '协议')
}

export function statusTone(value) {
  switch (value) {
    case 'offered':
    case 'completed':
    case 'confirmed':
    case 'replied':
      return 'success'
    case 'rejected':
    case 'no_show':
    case 'cancelled':
    case 'blocked':
      return 'danger'
    case 'interviewing':
    case 'communicating':
    case 'processing':
      return 'warning'
    default:
      return 'info'
  }
}

function toDate(value) {
  if (!value) return null
  const date = new Date(String(value).replace(' ', 'T'))
  return Number.isNaN(date.getTime()) ? null : date
}

function pad(value) {
  return String(value).padStart(2, '0')
}

export function formatDate(value) {
  const date = toDate(value)
  if (!date) return ''
  return `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`
}

export function formatDateTime(value) {
  const date = toDate(value)
  if (!date) return ''
  return `${pad(date.getMonth() + 1)}-${pad(date.getDate())} ${pad(date.getHours())}:${pad(date.getMinutes())}`
}

export function formatTime(value) {
  const date = toDate(value)
  if (!date) return ''
  return `${pad(date.getHours())}:${pad(date.getMinutes())}`
}

export function relativeTime(value) {
  const date = toDate(value)
  if (!date) return ''
  const diff = Date.now() - date.getTime()
  if (diff < 60 * 1000) return '刚刚'
  if (diff < 60 * 60 * 1000) return `${Math.floor(diff / 60000)}分钟前`
  if (diff < 24 * 60 * 60 * 1000) return `${Math.floor(diff / 3600000)}小时前`
  if (diff < 7 * 24 * 60 * 60 * 1000) return `${Math.floor(diff / 86400000)}天前`
  return formatDate(value)
}

export function interviewCountdown(value) {
  const date = toDate(value)
  if (!date) return ''
  const diff = date.getTime() - Date.now()
  if (diff < 0) return '已开始'
  const days = Math.floor(diff / 86400000)
  if (days >= 1) return `${days}天后`
  const hours = Math.floor(diff / 3600000)
  if (hours >= 1) return `${hours}小时后`
  return `${Math.max(1, Math.floor(diff / 60000))}分钟后`
}

export function truncate(value, length = 80) {
  const text = String(value || '').replace(/\s+/g, ' ').trim()
  return text.length > length ? `${text.slice(0, length)}…` : text
}

export function stripHtml(value) {
  return String(value || '')
    .replace(/<[^>]+>/g, '')
    .replace(/&nbsp;/g, ' ')
    .replace(/&amp;/g, '&')
    .replace(/&lt;/g, '<')
    .replace(/&gt;/g, '>')
}

export function salaryCentToInput(cent) {
  if (!cent && cent !== 0) return ''
  return String(Math.round(Number(cent) / 100))
}

export function inputToSalaryCent(value) {
  const number = Number(value)
  return Number.isFinite(number) ? Math.round(number * 100) : undefined
}
