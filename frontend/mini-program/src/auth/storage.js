import { STORAGE_KEYS } from '@/config'

function read(key, fallback = null) {
  try {
    const value = uni.getStorageSync(key)
    return value === '' || value === undefined ? fallback : value
  } catch (error) {
    return fallback
  }
}

function write(key, value) {
  try {
    uni.setStorageSync(key, value)
  } catch (error) {
    // 存储失败不阻断主流程，下次进入重新登录即可。
  }
}

function remove(key) {
  try {
    uni.removeStorageSync(key)
  } catch (error) {
    // 同上。
  }
}

export function getAccessToken() {
  return read(STORAGE_KEYS.accessToken)
}

export function getRefreshToken() {
  return read(STORAGE_KEYS.refreshToken)
}

export function getStoredUser() {
  return read(STORAGE_KEYS.user)
}

export function getStoredTenant() {
  return read(STORAGE_KEYS.tenant)
}

export function getStoredScope() {
  return read(STORAGE_KEYS.scope)
}

export function saveSession(result) {
  if (!result || !result.access_token) return
  write(STORAGE_KEYS.accessToken, result.access_token)
  write(STORAGE_KEYS.refreshToken, result.refresh_token || '')
  write(STORAGE_KEYS.user, result.user || null)
  write(STORAGE_KEYS.tenant, result.tenant || null)
  write(STORAGE_KEYS.scope, result.scope || 'user')
}

export function saveUser(user) {
  write(STORAGE_KEYS.user, user)
}

export function clearSession() {
  remove(STORAGE_KEYS.accessToken)
  remove(STORAGE_KEYS.refreshToken)
  remove(STORAGE_KEYS.user)
  remove(STORAGE_KEYS.tenant)
  remove(STORAGE_KEYS.scope)
}

export function getSelectedCity() {
  return read(STORAGE_KEYS.city)
}

export function saveSelectedCity(city) {
  write(STORAGE_KEYS.city, city)
}
