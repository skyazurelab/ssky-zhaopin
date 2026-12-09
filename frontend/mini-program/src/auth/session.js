import { apiLogin, apiLogout, apiMe, apiRefresh } from '@recruit/sdk'
import { apiClient } from '@/api/http'
import { getRefreshToken } from '@/auth/storage'
import { useSessionStore } from '@/store/session'

export async function loginWithPassword(mobile, password) {
  const result = await apiLogin(apiClient, { body: { mobile, password } })
  useSessionStore().setLogin(result)
  return result
}

export async function loginWithSms(mobile, smsCode) {
  const result = await apiLogin(apiClient, { body: { mobile, sms_code: smsCode } })
  useSessionStore().setLogin(result)
  return result
}

export async function loginWithWechat(code) {
  const { apiWechatLogin } = await import('@recruit/sdk')
  const result = await apiWechatLogin(apiClient, { body: { code } })
  useSessionStore().setLogin(result)
  return result
}

export async function refreshSession() {
  const store = useSessionStore()
  if (!store.token) return null
  try {
    const me = await apiMe(apiClient)
    store.setUser(me.user)
    store.scope = me.scope
    return me
  } catch (error) {
    const refreshToken = getRefreshToken()
    if (!refreshToken) {
      store.logout()
      return null
    }
    try {
      const result = await apiRefresh(apiClient, { body: { refresh_token: refreshToken } })
      store.setLogin(result)
      return result
    } catch (refreshError) {
      store.logout()
      return null
    }
  }
}

export async function logout() {
  const store = useSessionStore()
  try {
    await apiLogout(apiClient, { body: { refresh_token: getRefreshToken() || undefined } })
  } catch (error) {
    // 本地会话必须清理，服务端登出失败不阻断。
  }
  store.logout()
}

export function isLoggedIn() {
  return useSessionStore().isLoggedIn
}
