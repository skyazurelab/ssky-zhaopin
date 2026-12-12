/** 求职者资料里的枚举文案，后台展示统一走这里，避免页面各写一份。 */

export const GENDER: Record<string, string> = {
  male: '男',
  female: '女',
  undisclosed: '保密'
}

export const EDUCATION_LEVEL: Record<string, string> = {
  none: '不限',
  high_school: '高中',
  associate: '大专',
  bachelor: '本科',
  master: '硕士',
  doctor: '博士'
}

export const JOB_INTENT_STATUS: Record<string, string> = {
  looking: '求职中',
  open: '看看机会',
  not_looking: '暂不考虑'
}

export function profileLabel(dict: Record<string, string>, value?: string | null): string {
  if (!value) return '—'
  return dict[value] ?? value
}
