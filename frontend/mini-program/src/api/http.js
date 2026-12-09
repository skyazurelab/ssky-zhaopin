import { ApiError } from '@recruit/sdk'
import { API_BASE_URL } from '@/config'
import {
  clearSession,
  getAccessToken,
  getRefreshToken,
  saveSession
} from '@/auth/storage'
import { goLogin } from '@/utils/navigation'

function buildQuery(query) {
  if (!query) return ''
  const parts = []
  Object.keys(query).forEach((key) => {
    const value = query[key]
    if (value === undefined || value === null || value === '') return
    if (Array.isArray(value)) {
      value.forEach((item) => parts.push(`${encodeURIComponent(key)}=${encodeURIComponent(item)}`))
      return
    }
    parts.push(`${encodeURIComponent(key)}=${encodeURIComponent(value)}`)
  })
  return parts.length ? `?${parts.join('&')}` : ''
}

export function rawRequest(method, path, options = {}) {
  return new Promise((resolve, reject) => {
    const header = {
      Accept: 'application/json',
      ...(options.headers || {})
    }
    const token = getAccessToken()
    if (token) header.Authorization = `Bearer ${token}`
    if (options.body !== undefined) header['Content-Type'] = 'application/json'

    uni.request({
      url: API_BASE_URL + path + buildQuery(options.query),
      method,
      header,
      data: options.body,
      timeout: 20000,
      success(response) {
        const status = response.statusCode
        const payload = response.data
        if (status === 204 || payload === '' || payload === undefined || payload === null) {
          if (status >= 200 && status < 300) resolve(undefined)
          else reject(new ApiError(status, status, `请求失败（${status}）`))
          return
        }
        if (status >= 200 && status < 300) {
          if (payload && typeof payload === 'object' && 'code' in payload && 'msg' in payload) {
            if (Number(payload.code) !== 0) {
              reject(new ApiError(status, Number(payload.code), String(payload.msg), payload.trace_id, payload.data))
              return
            }
            resolve(payload.data)
            return
          }
          resolve(payload)
          return
        }
        const code = payload && typeof payload === 'object' ? Number(payload.code || status) : status
        const message =
          payload && typeof payload === 'object'
            ? String(payload.msg || `请求失败（${status}）`)
            : `请求失败（${status}）`
        reject(new ApiError(status, code, message, payload && payload.trace_id, payload && payload.data))
      },
      fail(error) {
        reject(new ApiError(0, 0, error.errMsg || '网络连接失败，请稍后重试'))
      }
    })
  })
}

let refreshing = null

function refreshTokens() {
  if (refreshing) return refreshing
  const refreshToken = getRefreshToken()
  if (!refreshToken) return Promise.reject(new ApiError(401, 40101, '登录已过期'))
  refreshing = rawRequest('POST', '/api/v1/auth/refresh', { body: { refresh_token: refreshToken } })
    .then((result) => {
      saveSession(result)
      return result
    })
    .catch((error) => {
      clearSession()
      throw error
    })
    .finally(() => {
      refreshing = null
    })
  return refreshing
}

let redirecting = false

function redirectToLogin() {
  if (redirecting) return
  redirecting = true
  setTimeout(() => {
    redirecting = false
  }, 1500)
  const pages = getCurrentPages()
  const current = pages.length ? pages[pages.length - 1] : null
  if (current && String(current.route || '').includes('auth/login')) return
  // 带上当前页面与参数，登录后回跳到原页面，而不是退回首页。
  goLogin()
}

export async function request(method, path, options = {}, retried = false) {
  try {
    return await rawRequest(method, path, options)
  } catch (error) {
    const isAuthError = error && (error.status === 401 || Number(error.code) === 40101)
    if (!isAuthError || retried || path.includes('/auth/refresh') || path.includes('/auth/login')) {
      throw error
    }
    try {
      await refreshTokens()
    } catch (refreshError) {
      clearSession()
      redirectToLogin()
      throw refreshError
    }
    return request(method, path, options, true)
  }
}

export const apiClient = {
  baseUrl: API_BASE_URL,
  request
}
