import { markNotificationRead } from '@/api'

export function openNotification(notification) {
  if (!notification) return
  if (!notification.is_read) {
    markNotificationRead(notification.id).catch(() => {})
  }
  const link = notification.link
  if (!link || !link.value) return
  const value = link.value
  switch (link.type) {
    case 'job':
      uni.navigateTo({ url: `/pages/sub/jobs/detail?id=${value}` })
      break
    case 'company':
      uni.navigateTo({ url: `/pages/sub/companies/detail?id=${value}` })
      break
    case 'application':
      uni.navigateTo({ url: `/pages/sub/applications/detail?id=${value}` })
      break
    case 'interview':
      uni.navigateTo({ url: '/pages/sub/interviews/index' })
      break
    case 'article':
      uni.navigateTo({ url: `/pages/sub/articles/detail?id=${value}` })
      break
    case 'activity':
      uni.navigateTo({ url: '/pages/sub/activities/index' })
      break
    case 'url':
      if (/^https?:\/\//.test(value)) {
        uni.setClipboardData({ data: value })
      }
      break
    default:
      break
  }
}
