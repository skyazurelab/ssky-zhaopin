export const API_BASE_URL = (import.meta.env.VITE_API_BASE_URL || 'http://127.0.0.1:8000').replace(/\/$/, '')

export const STORAGE_KEYS = {
  accessToken: 'recruit_access_token',
  refreshToken: 'recruit_refresh_token',
  user: 'recruit_user',
  tenant: 'recruit_tenant',
  scope: 'recruit_scope',
  city: 'recruit_city'
}

export const APP_VERSION = '1.0.0'
