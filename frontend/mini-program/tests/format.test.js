import { describe, expect, it, vi, afterEach } from 'vitest'
import {
  educationText,
  employmentText,
  experienceText,
  formatDate,
  formatDateTime,
  formatMoney,
  formatSalaryUnit,
  formatTime,
  genderText,
  inputToSalaryCent,
  interviewCountdown,
  interviewStatusText,
  relativeTime,
  resumeStatusText,
  salaryCentToInput,
  salaryText,
  stripHtml,
  truncate
} from '@/utils/format'

afterEach(() => {
  vi.useRealTimers()
})

describe('formatMoney', () => {
  it('把分转成元并去掉多余的零', () => {
    expect(formatMoney(123400)).toBe('1234')
    expect(formatMoney(123450)).toBe('1234.5')
    expect(formatMoney(123456)).toBe('1234.56')
  })

  it('空值与 0 显示 0', () => {
    expect(formatMoney(0)).toBe('0')
    expect(formatMoney(null)).toBe('0')
    expect(formatMoney(undefined)).toBe('0')
  })
})

describe('formatSalaryUnit', () => {
  it('万元以上换算成 K', () => {
    expect(formatSalaryUnit(1000000)).toBe('10K')
    expect(formatSalaryUnit(1500000)).toBe('15K')
    // 12500 元 -> 12.5K 保留一位小数
    expect(formatSalaryUnit(1250000)).toBe('12.5K')
  })

  it('万元以下直接显示元', () => {
    expect(formatSalaryUnit(800000)).toBe('8000')
  })
})

describe('salaryText', () => {
  it('区间薪资展示为 min-max/月', () => {
    expect(salaryText({ min_cent: 1000000, max_cent: 1500000, months: 12 })).toBe('10K-15K/月')
  })

  it('上下限一致时只显示一个值', () => {
    expect(salaryText({ min_cent: 1000000, max_cent: 1000000 })).toBe('10K/月')
  })

  it('非 12 薪追加薪数', () => {
    expect(salaryText({ min_cent: 1000000, max_cent: 1000000, months: 13 })).toBe('10K/月·13薪')
  })

  it('可面议或缺失时返回面议', () => {
    expect(salaryText({ negotiable: true })).toBe('面议')
    expect(salaryText(null)).toBe('面议')
    expect(salaryText({})).toBe('面议')
  })
})

describe('字典映射', () => {
  it('常见枚举映射到中文', () => {
    expect(employmentText('full_time')).toBe('全职')
    expect(experienceText('one_to_3')).toBe('1-3年')
    expect(educationText('bachelor')).toBe('本科')
    expect(interviewStatusText('confirmed')).toBe('已确认')
    expect(resumeStatusText('blocked')).toBe('已屏蔽')
  })

  it('未知值回落到默认文案', () => {
    expect(genderText('unknown')).toBe('保密')
    expect(employmentText('unknown')).toBe('')
  })
})

describe('日期格式化', () => {
  it('formatDate 输出 YYYY-MM-DD', () => {
    expect(formatDate('2026-01-05 09:08:07')).toBe('2026-01-05')
  })

  it('formatDateTime 输出 MM-DD HH:mm', () => {
    expect(formatDateTime('2026-01-05 09:08:07')).toBe('01-05 09:08')
  })

  it('formatTime 输出 HH:mm', () => {
    expect(formatTime('2026-01-05 09:08:07')).toBe('09:08')
  })

  it('无效输入返回空串', () => {
    expect(formatDate('')).toBe('')
    expect(formatDateTime(null)).toBe('')
    expect(formatTime('not-a-date')).toBe('')
  })
})

describe('relativeTime', () => {
  it('按时间差选择不同粒度', () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-01-10T12:00:00'))

    expect(relativeTime('2026-01-10T11:59:30')).toBe('刚刚')
    expect(relativeTime('2026-01-10T11:45:00')).toBe('15分钟前')
    expect(relativeTime('2026-01-10T09:00:00')).toBe('3小时前')
    expect(relativeTime('2026-01-08T12:00:00')).toBe('2天前')
    // 超过 7 天回落为日期
    expect(relativeTime('2025-12-01T12:00:00')).toBe('2025-12-01')
  })
})

describe('interviewCountdown', () => {
  it('未来的面试按天/小时/分钟倒计时', () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-01-10T12:00:00'))

    expect(interviewCountdown('2026-01-13T12:00:00')).toBe('3天后')
    expect(interviewCountdown('2026-01-10T15:00:00')).toBe('3小时后')
    expect(interviewCountdown('2026-01-10T12:30:00')).toBe('30分钟后')
  })

  it('已过去的面试返回已开始', () => {
    vi.useFakeTimers()
    vi.setSystemTime(new Date('2026-01-10T12:00:00'))
    expect(interviewCountdown('2026-01-10T11:00:00')).toBe('已开始')
  })
})

describe('truncate', () => {
  it('超长文本截断并加省略号', () => {
    expect(truncate('a'.repeat(100), 10)).toBe(`${'a'.repeat(10)}…`)
  })

  it('短文本原样返回并压缩空白', () => {
    expect(truncate('  hello   world  ')).toBe('hello world')
  })
})

describe('stripHtml', () => {
  it('去掉标签并还原实体', () => {
    expect(stripHtml('<p>a &amp; b</p>')).toBe('a & b')
    expect(stripHtml('<b>x</b>&nbsp;y')).toBe('x y')
  })
})

describe('薪资输入与分互转', () => {
  it('salaryCentToInput 把分转成整元字符串', () => {
    expect(salaryCentToInput(1234567)).toBe('12346')
    expect(salaryCentToInput(0)).toBe('0')
    expect(salaryCentToInput(null)).toBe('')
  })

  it('inputToSalaryCent 把元转成分，非法值返回 undefined', () => {
    expect(inputToSalaryCent('123.45')).toBe(12345)
    expect(inputToSalaryCent('abc')).toBeUndefined()
  })
})
