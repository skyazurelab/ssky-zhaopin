export type Tone = 'success' | 'warning' | 'danger' | 'info' | 'primary'

export interface StatusMeta {
  label: string
  tone: Tone
}

export const JOB_POST_STATUS: Record<string, StatusMeta> = {
  draft: { label: '草稿', tone: 'info' },
  pending_review: { label: '待审核', tone: 'warning' },
  published: { label: '招聘中', tone: 'success' },
  rejected: { label: '已驳回', tone: 'danger' },
  offline: { label: '已下架', tone: 'info' },
  closed: { label: '已关闭', tone: 'info' },
  expired: { label: '已过期', tone: 'info' }
}

export const COMPANY_STATUS: Record<string, StatusMeta> = {
  pending_review: { label: '待审核', tone: 'warning' },
  active: { label: '正常', tone: 'success' },
  rejected: { label: '已驳回', tone: 'danger' },
  disabled: { label: '已停用', tone: 'info' },
  closed: { label: '已注销', tone: 'danger' }
}

export const APPLICATION_STATUS: Record<string, StatusMeta> = {
  submitted: { label: '已投递', tone: 'info' },
  viewed: { label: '已查看', tone: 'info' },
  communicating: { label: '沟通中', tone: 'primary' },
  interviewing: { label: '面试中', tone: 'primary' },
  offered: { label: '已录用', tone: 'success' },
  rejected: { label: '未通过', tone: 'danger' },
  withdrawn: { label: '已撤回', tone: 'info' }
}

export const INTERVIEW_STATUS: Record<string, StatusMeta> = {
  pending: { label: '待确认', tone: 'warning' },
  confirmed: { label: '已确认', tone: 'success' },
  completed: { label: '已完成', tone: 'info' },
  cancelled: { label: '已取消', tone: 'danger' },
  no_show: { label: '未到场', tone: 'danger' }
}

export const ARTICLE_STATUS: Record<string, StatusMeta> = {
  draft: { label: '草稿', tone: 'info' },
  published: { label: '已发布', tone: 'success' },
  offline: { label: '已下线', tone: 'info' }
}

export const BANNER_STATUS: Record<string, StatusMeta> = {
  enabled: { label: '启用', tone: 'success' },
  disabled: { label: '停用', tone: 'info' }
}

export const AGREEMENT_STATUS: Record<string, StatusMeta> = {
  draft: { label: '草稿', tone: 'info' },
  published: { label: '已发布', tone: 'success' },
  offline: { label: '已下线', tone: 'info' }
}

export const JOB_FAIR_STATUS: Record<string, StatusMeta> = {
  draft: { label: '草稿', tone: 'info' },
  published: { label: '报名中', tone: 'success' },
  ended: { label: '已结束', tone: 'info' },
  cancelled: { label: '已取消', tone: 'danger' }
}

export const LIVE_ROOM_STATUS: Record<string, StatusMeta> = {
  scheduled: { label: '未开始', tone: 'warning' },
  live: { label: '直播中', tone: 'success' },
  ended: { label: '已结束', tone: 'info' },
  cancelled: { label: '已取消', tone: 'danger' }
}

export const RED_PACKET_STATUS: Record<string, StatusMeta> = {
  scheduled: { label: '未开始', tone: 'warning' },
  active: { label: '进行中', tone: 'success' },
  ended: { label: '已结束', tone: 'info' },
  disabled: { label: '已停用', tone: 'info' }
}

export const ORDER_STATUS: Record<string, StatusMeta> = {
  pending_payment: { label: '待支付', tone: 'warning' },
  paid: { label: '已支付', tone: 'success' },
  cancelled: { label: '已取消', tone: 'info' },
  expired: { label: '已过期', tone: 'info' },
  refunding: { label: '退款中', tone: 'primary' },
  refunded: { label: '已退款', tone: 'danger' }
}

export const SUBSCRIPTION_STATUS: Record<string, StatusMeta> = {
  active: { label: '生效中', tone: 'success' },
  expired: { label: '已过期', tone: 'info' },
  cancelled: { label: '已取消', tone: 'danger' }
}

export const INVOICE_STATUS: Record<string, StatusMeta> = {
  pending: { label: '待开票', tone: 'warning' },
  issuing: { label: '开票中', tone: 'primary' },
  issued: { label: '已开票', tone: 'success' },
  rejected: { label: '已驳回', tone: 'danger' },
  cancelled: { label: '已取消', tone: 'info' }
}

export const FEEDBACK_STATUS: Record<string, StatusMeta> = {
  pending: { label: '待处理', tone: 'warning' },
  processing: { label: '处理中', tone: 'primary' },
  resolved: { label: '已解决', tone: 'success' },
  closed: { label: '已关闭', tone: 'info' }
}

export const COMPLAINT_STATUS: Record<string, StatusMeta> = {
  pending: { label: '待处理', tone: 'warning' },
  processing: { label: '处理中', tone: 'primary' },
  upheld: { label: '已受理', tone: 'success' },
  rejected: { label: '已驳回', tone: 'danger' },
  closed: { label: '已关闭', tone: 'info' }
}

export const MODERATION_STATUS: Record<string, StatusMeta> = {
  pending: { label: '待审核', tone: 'warning' },
  approved: { label: '已通过', tone: 'success' },
  rejected: { label: '已驳回', tone: 'danger' }
}

export const RESUME_STATUS: Record<string, StatusMeta> = {
  active: { label: '正常', tone: 'success' },
  blocked: { label: '已屏蔽', tone: 'danger' }
}

export const TENANT_STATUS: Record<string, StatusMeta> = {
  provisioning: { label: '开通中', tone: 'warning' },
  active: { label: '正常', tone: 'success' },
  grace: { label: '宽限期', tone: 'warning' },
  frozen: { label: '已冻结', tone: 'danger' },
  disabled: { label: '已停用', tone: 'info' },
  archived: { label: '已归档', tone: 'info' }
}

export const ACCOUNT_STATUS: Record<string, StatusMeta> = {
  active: { label: '启用', tone: 'success' },
  disabled: { label: '停用', tone: 'info' },
  locked: { label: '锁定', tone: 'danger' }
}

export const JOB_SEEKER_STATUS: Record<string, StatusMeta> = {
  active: { label: '正常', tone: 'success' },
  disabled: { label: '已封禁', tone: 'danger' }
}

export const COMMISSION_STATUS: Record<string, StatusMeta> = {
  pending: { label: '待结算', tone: 'warning' },
  settled: { label: '已结算', tone: 'success' },
  cancelled: { label: '已取消', tone: 'info' }
}

export const COMMISSION_SCENE: Record<string, StatusMeta> = {
  invite_register: { label: '邀请注册', tone: 'info' },
  invite_purchase: { label: '邀请购买', tone: 'primary' },
  activity: { label: '活动奖励', tone: 'success' }
}

export const SENSITIVE_LEVEL: Record<string, StatusMeta> = {
  block: { label: '拦截', tone: 'danger' },
  review: { label: '人工审核', tone: 'warning' }
}

export const TASK_STATUS: Record<string, StatusMeta> = {
  pending: { label: '排队中', tone: 'info' },
  running: { label: '执行中', tone: 'primary' },
  succeeded: { label: '成功', tone: 'success' },
  failed: { label: '失败', tone: 'danger' }
}

export function statusMeta(dict: Record<string, StatusMeta>, value?: string | null): StatusMeta {
  if (!value) return { label: '—', tone: 'info' }
  return dict[value] ?? { label: value, tone: 'info' }
}
