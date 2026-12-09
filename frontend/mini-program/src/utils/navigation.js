const TAB_PAGES = [
  '/pages/home/index',
  '/pages/jobs/index',
  '/pages/messages/index',
  '/pages/resumes/index',
  '/pages/profile/index'
]

export const JOB_FILTER_KEY = 'recruit_job_filter'

function normalize(url) {
  return url.startsWith('/') ? url : `/${url}`
}

export function go(url) {
  const target = normalize(url)
  const [path, query] = target.split('?')
  if (TAB_PAGES.includes(path)) {
    uni.switchTab({ url: path })
    return
  }
  uni.navigateTo({
    url: target,
    fail: () => {
      uni.redirectTo({ url: target })
    }
  })
}

export function redirect(url) {
  uni.redirectTo({ url: normalize(url) })
}

export function back(delta = 1) {
  uni.navigateBack({ delta })
}

export function goLogin(redirectUrl) {
  const current = getCurrentPages()
  const page = current.length ? current[current.length - 1] : null
  // H5 下页面实例把路由参数放在 $page.options，小程序端是 page.options，两者都要兼容。
  const options = (page && ((page.$page && page.$page.options) || page.options)) || {}
  const query = Object.keys(options).length
    ? Object.keys(options)
        .map((key) => `${key}=${encodeURIComponent(options[key])}`)
        .join('&')
    : ''
  const fullPath = page ? `/${page.route}${query ? `?${query}` : ''}` : ''
  const target = redirectUrl || fullPath
  uni.navigateTo({
    url: `/pages/sub/auth/login${target ? `?redirect=${encodeURIComponent(target)}` : ''}`
  })
}

export function requireLogin(redirectUrl) {
  const token = uni.getStorageSync('recruit_access_token')
  if (token) return true
  goLogin(redirectUrl)
  return false
}

export function switchTabWithFilter(filter) {
  uni.setStorageSync(JOB_FILTER_KEY, filter || {})
  uni.switchTab({ url: '/pages/jobs/index' })
}

export function takeJobFilter() {
  const filter = uni.getStorageSync(JOB_FILTER_KEY)
  if (filter) uni.removeStorageSync(JOB_FILTER_KEY)
  return filter || null
}
