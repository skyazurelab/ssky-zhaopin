import dayjs from 'dayjs'

export function formatDateTime(value?: string | null, fallback = '—'): string {
  if (!value) return fallback
  const parsed = dayjs(value)
  return parsed.isValid() ? parsed.format('YYYY-MM-DD HH:mm') : fallback
}

export function formatDate(value?: string | null, fallback = '—'): string {
  if (!value) return fallback
  const parsed = dayjs(value)
  return parsed.isValid() ? parsed.format('YYYY-MM-DD') : fallback
}

/** 分 -> 元 */
export function formatMoney(cent?: number | null, fallback = '—'): string {
  if (cent === null || cent === undefined || Number.isNaN(Number(cent))) return fallback
  return `¥${(Number(cent) / 100).toLocaleString('zh-CN', { minimumFractionDigits: 2, maximumFractionDigits: 2 })}`
}

/** 元 -> 分，禁止浮点累加 */
export function yuanToCent(yuan: number | string | null | undefined): number {
  if (yuan === null || yuan === undefined || yuan === '') return 0
  const text = String(yuan).trim()
  if (!/^\d+(\.\d{1,2})?$/.test(text)) throw new Error('金额格式不正确，最多两位小数')
  const [int, dec = ''] = text.split('.')
  return Number(int) * 100 + Number((dec + '00').slice(0, 2))
}

export function maskMobile(mobile?: string | null): string {
  if (!mobile) return '—'
  return mobile.replace(/^(\d{3})\d{4}(\d{4})$/, '$1****$2')
}

export function truncate(text?: string | null, max = 40): string {
  if (!text) return '—'
  return text.length > max ? `${text.slice(0, max)}…` : text
}

const EDUCATION_LABELS: Record<string, string> = {
  none: '学历不限',
  high_school: '高中',
  associate: '大专',
  bachelor: '本科',
  master: '硕士',
  doctor: '博士'
}

/** 学历枚举 -> 中文名称；未知枚举原样返回，便于发现新增取值。 */
export function educationLabel(value?: string | null, fallback = '—'): string {
  if (!value) return fallback
  return EDUCATION_LABELS[value] || value
}

const INTERVIEW_TYPE_LABELS: Record<string, string> = {
  onsite: '现场',
  video: '视频',
  phone: '电话'
}

/** 面试形式枚举 -> 中文名称；未知枚举原样返回，便于发现新增取值。 */
export function interviewTypeLabel(value?: string | null, fallback = '—'): string {
  if (!value) return fallback
  return INTERVIEW_TYPE_LABELS[value] || value
}

const MODERATION_PRIORITY_LABELS: Record<string, string> = {
  low: '低',
  normal: '中',
  high: '高'
}

/** 审核优先级枚举 -> 中文名称；未知枚举原样返回，便于发现新增取值。 */
export function moderationPriorityLabel(value?: string | null, fallback = '—'): string {
  if (!value) return fallback
  return MODERATION_PRIORITY_LABELS[value] || value
}

const ORDER_TYPE_LABELS: Record<string, string> = {
  package: '套餐',
  boost: '职位推广',
  refund: '退款'
}

/** 订单类型枚举 -> 中文名称；未知枚举原样返回，便于发现新增取值。 */
export function orderTypeLabel(value?: string | null, fallback = '—'): string {
  if (!value) return fallback
  return ORDER_TYPE_LABELS[value] || value
}

const PAY_CHANNEL_LABELS: Record<string, string> = {
  wechat: '微信支付',
  wechat_jsapi: '微信支付（JSAPI）',
  wechat_native: '微信支付（Native）',
  wechat_h5: '微信支付（H5）',
  alipay: '支付宝',
  alipay_page: '支付宝（电脑网站）',
  alipay_wap: '支付宝（手机网站）'
}

/** 支付渠道枚举 -> 中文名称；未知枚举原样返回，便于发现新增取值。 */
export function payChannelLabel(value?: string | null, fallback = '—'): string {
  if (!value) return fallback
  return PAY_CHANNEL_LABELS[value] || value
}

export function formatSalary(salary?: { min_cent?: number; max_cent?: number; months?: number; negotiable?: boolean } | null): string {
  if (!salary) return '—'
  if (salary.negotiable) return '面议'
  const min = Math.round(Number(salary.min_cent ?? 0) / 1000)
  const max = Math.round(Number(salary.max_cent ?? 0) / 1000)
  if (!min && !max) return '面议'
  const months = salary.months && salary.months !== 12 ? `·${salary.months}薪` : ''
  return `${min}k-${max}k${months}`
}
